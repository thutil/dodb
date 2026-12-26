package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/thutil/dodb/internal/dbcore"
	"github.com/thutil/dodb/internal/importer"
	"github.com/thutil/dodb/internal/model"
	"github.com/thutil/dodb/internal/orderedjson"
)

// explainTimeout bounds an ANALYZE, which really runs the query.
const explainTimeout = 60 * time.Second

// Warning codes on a plan node; the frontend owns their wording.
const (
	warnFullScan    = "full_scan"
	warnRowEstimate = "row_estimate"
	warnDiskSpill   = "disk_spill"
	warnCostliest   = "costliest"
)

const (
	// fullScanRows and fullScanCost are how big a scan must look before it is
	// worth flagging: reading a tiny table in full is the right plan. The cost
	// catches a big scan whose filter leaves few rows in the estimate.
	fullScanRows = 1000
	fullScanCost = 1000
	// misestimateRatio is how far off the planner's row count must be, and
	// misestimateRows how many rows must be involved for it to matter.
	misestimateRatio = 10
	misestimateRows  = 100
	// costliestShare is the least share of the total that can be called a hot spot.
	costliestShare = 0.2
)

// PlanNode is one step of a query plan, in the same shape for every engine.
// Numbers the engine does not report are nil.
type PlanNode struct {
	Label      string   `json:"label"`
	Detail     []string `json:"detail"`
	EstRows    *float64 `json:"estRows"`
	ActualRows *float64 `json:"actualRows"`
	Loops      *float64 `json:"loops"`
	Cost       *float64 `json:"cost"`
	// SelfTimeMs is this step's own time, without its children's.
	SelfTimeMs *float64 `json:"selfTimeMs"`
	// Share is this step's part of the whole plan, 0 to 1: of the time when the
	// query ran, otherwise of the estimated cost.
	Share    *float64    `json:"share"`
	Warnings []string    `json:"warnings"`
	Children []*PlanNode `json:"children"`

	// own is what Share is computed from.
	own float64
}

// ExplainResult is the explain_query payload.
type ExplainResult struct {
	Root        *PlanNode `json:"root"`
	TotalCost   *float64  `json:"totalCost"`
	ExecutionMs *float64  `json:"executionMs"`
	Analyzed    bool      `json:"analyzed"`
	Raw         string    `json:"raw"`
}

// ExplainQuery reports the plan of one statement.
//
// Without analyze the statement is only planned. With it the statement really
// runs, so that is limited to reads, on Postgres, in a read-only transaction.
func (s *Service) ExplainQuery(id, database, sql string, analyze bool) (ExplainResult, error) {
	profile, err := s.DB.ResolveProfile(id)
	if err != nil {
		return ExplainResult{}, err
	}
	if profile.Type == model.Mssql {
		return ExplainResult{}, fmt.Errorf("Query plans are not available for SQL Server yet.")
	}
	statement, err := explainableStatement(profile.Type, sql, analyze)
	if err != nil {
		return ExplainResult{}, err
	}
	pool, err := s.DB.GetPool(ctx(), profile, database)
	if err != nil {
		return ExplainResult{}, err
	}
	return explain(pool, profile.Type, statement, analyze)
}

func explain(pool *dbcore.Pool, db model.SupportedDB, statement string, analyze bool) (ExplainResult, error) {
	prefix := "EXPLAIN FORMAT=JSON "
	switch {
	case db == model.Sqlite:
		prefix = "EXPLAIN QUERY PLAN "
	case db == model.Postgres && analyze:
		prefix = "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "
	case db == model.Postgres:
		prefix = "EXPLAIN (FORMAT JSON) "
	}

	rows, err := pool.QueryReadOnly(ctx(), prefix+statement, explainTimeout)
	if err != nil {
		return ExplainResult{}, err
	}
	if db == model.Sqlite {
		return parseSqlitePlan(rows), nil
	}
	if len(rows) == 0 || rows[0].Len() == 0 {
		return ExplainResult{}, fmt.Errorf("The server returned no query plan.")
	}

	raw, err := planText(mustGet(rows[0], rows[0].Keys()[0]))
	if err != nil {
		return ExplainResult{}, err
	}
	if db == model.Postgres {
		return parsePostgresPlan(raw)
	}
	return parseMySQLPlan(raw)
}

// planText renders the plan cell, which arrives as text or as decoded JSON.
func planText(cell any) ([]byte, error) {
	compact := []byte(asString(cell))
	if _, isText := cell.(string); !isText {
		var err error
		if compact, err = orderedjson.Marshal(cell); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	if err := json.Indent(&out, compact, "", "  "); err != nil {
		return nil, fmt.Errorf("Could not read the query plan: %w", err)
	}
	return out.Bytes(), nil
}

// explainableStatement returns the single statement to explain.
//
// Several statements are refused rather than trimmed to the first: the SQLite
// driver runs whatever follows the first semicolon, so the rest of a script
// would execute for real behind an "explain".
func explainableStatement(db model.SupportedDB, sql string, analyze bool) (string, error) {
	statements := importer.SplitSQL(sql, db == model.Mariadb)
	if len(statements) == 0 {
		return "", fmt.Errorf("There is no statement to explain.")
	}
	if len(statements) > 1 {
		return "", fmt.Errorf("Only one statement can be explained at a time.")
	}

	statement := strings.TrimRight(strings.TrimSpace(statements[0].SQL), "; \t\r\n")
	switch word := leadingKeyword(statement); word {
	case "select", "with", "values", "table":
	case "insert", "update", "delete", "replace", "merge":
		if analyze {
			return "", fmt.Errorf("Explain Analyze runs the statement, so it only accepts SELECT queries.")
		}
	case "explain", "analyze":
		return "", fmt.Errorf("This statement is already an EXPLAIN. Remove that keyword or run it directly.")
	default:
		return "", fmt.Errorf("%s statements have no query plan.", strings.ToUpper(word))
	}
	if analyze && db != model.Postgres {
		return "", fmt.Errorf("Explain Analyze is only available for PostgreSQL.")
	}
	return statement, nil
}

// leadingKeyword is the first word of a statement in lower case, past comments
// and opening parentheses.
func leadingKeyword(sql string) string {
	for {
		sql = strings.TrimLeft(sql, " \t\r\n(")
		var end string
		switch {
		case strings.HasPrefix(sql, "--"), strings.HasPrefix(sql, "#"):
			end = "\n"
		case strings.HasPrefix(sql, "/*"):
			end = "*/"
		default:
			stop := strings.IndexFunc(sql, func(r rune) bool {
				return !(r == '_' || (r|0x20 >= 'a' && r|0x20 <= 'z'))
			})
			if stop >= 0 {
				sql = sql[:stop]
			}
			return strings.ToLower(sql)
		}
		i := strings.Index(sql, end)
		if i < 0 {
			return ""
		}
		sql = sql[i+len(end):]
	}
}

// ---- Postgres ----

type pgPlan struct {
	NodeType     string   `json:"Node Type"`
	Operation    string   `json:"Operation"`
	JoinType     string   `json:"Join Type"`
	Strategy     string   `json:"Strategy"`
	Parent       string   `json:"Parent Relationship"`
	SubplanName  string   `json:"Subplan Name"`
	Relation     string   `json:"Relation Name"`
	Alias        string   `json:"Alias"`
	CTEName      string   `json:"CTE Name"`
	FunctionName string   `json:"Function Name"`
	Index        string   `json:"Index Name"`
	IndexCond    string   `json:"Index Cond"`
	RecheckCond  string   `json:"Recheck Cond"`
	HashCond     string   `json:"Hash Cond"`
	MergeCond    string   `json:"Merge Cond"`
	JoinFilter   string   `json:"Join Filter"`
	Filter       string   `json:"Filter"`
	SortKey      []string `json:"Sort Key"`
	GroupKey     []string `json:"Group Key"`
	SortSpace    string   `json:"Sort Space Type"`
	SortUsed     float64  `json:"Sort Space Used"`
	HashBatches  float64  `json:"Hash Batches"`
	Removed      float64  `json:"Rows Removed by Filter"`
	HitBlocks    float64  `json:"Shared Hit Blocks"`
	ReadBlocks   float64  `json:"Shared Read Blocks"`
	Workers      float64  `json:"Workers Launched"`
	TotalCost    float64  `json:"Total Cost"`
	PlanRows     float64  `json:"Plan Rows"`
	ActualTime   *float64 `json:"Actual Total Time"`
	ActualRows   *float64 `json:"Actual Rows"`
	ActualLoops  *float64 `json:"Actual Loops"`
	Plans        []pgPlan `json:"Plans"`
}

func parsePostgresPlan(raw []byte) (ExplainResult, error) {
	var docs []struct {
		Plan          pgPlan   `json:"Plan"`
		ExecutionTime *float64 `json:"Execution Time"`
	}
	if err := json.Unmarshal(raw, &docs); err != nil {
		return ExplainResult{}, fmt.Errorf("Could not read the query plan: %w", err)
	}
	if len(docs) == 0 {
		return ExplainResult{}, fmt.Errorf("The server returned no query plan.")
	}
	doc := docs[0]
	root, _ := pgNode(doc.Plan, 1, false)
	rateNodes(root)
	return ExplainResult{
		Root: root, TotalCost: &doc.Plan.TotalCost, ExecutionMs: doc.ExecutionTime,
		Analyzed: doc.Plan.ActualLoops != nil, Raw: string(raw),
	}, nil
}

// pgNode converts a node and returns its total with its children included: time
// when the plan was analyzed, cost otherwise.
//
// Postgres reports time per loop, and below a Gather the loops of every worker
// are added up, so processes converts those back to elapsed time. underLimit
// marks steps a LIMIT may stop early, whose row counts are expected to fall short.
func pgNode(p pgPlan, processes float64, underLimit bool) (*PlanNode, float64) {
	n := &PlanNode{
		Label: pgLabel(p), Detail: pgDetail(p), Warnings: []string{}, Children: []*PlanNode{},
		EstRows: &p.PlanRows, ActualRows: p.ActualRows, Loops: p.ActualLoops, Cost: &p.TotalCost,
	}

	total := p.TotalCost
	analyzed := p.ActualLoops != nil
	if analyzed {
		total = 0
		if p.ActualTime != nil {
			total = *p.ActualTime * math.Max(1, *p.ActualLoops/processes)
			if *p.ActualLoops == 0 {
				total = 0
			}
		}
	}

	childProcesses := processes
	if p.Workers > 0 {
		childProcesses = p.Workers + 1
	}
	childrenTotal := 0.0
	for _, c := range p.Plans {
		child, childTotal := pgNode(c, childProcesses, underLimit || p.NodeType == "Limit")
		n.Children = append(n.Children, child)
		childrenTotal += childTotal
	}
	n.own = math.Max(0, total-childrenTotal)
	if analyzed {
		own := n.own
		n.SelfTimeMs = &own
	}

	if p.NodeType == "Seq Scan" {
		scanned := p.PlanRows
		if analyzed && p.ActualRows != nil {
			scanned = (*p.ActualRows + p.Removed) * *p.ActualLoops
		}
		if scanned >= fullScanRows || (!analyzed && p.TotalCost >= fullScanCost) {
			n.Warnings = append(n.Warnings, warnFullScan)
		}
	}
	if analyzed && *p.ActualLoops > 0 && p.ActualRows != nil && !underLimit {
		low := math.Max(1, math.Min(p.PlanRows, *p.ActualRows))
		high := math.Max(p.PlanRows, *p.ActualRows)
		if high >= misestimateRows && high/low > misestimateRatio {
			n.Warnings = append(n.Warnings, warnRowEstimate)
		}
	}
	if p.SortSpace == "Disk" || p.HashBatches > 1 {
		n.Warnings = append(n.Warnings, warnDiskSpill)
	}
	return n, total
}

func pgLabel(p pgPlan) string {
	label := p.NodeType
	switch {
	case p.NodeType == "ModifyTable" && p.Operation != "":
		label = p.Operation
	case p.NodeType == "Aggregate" && p.Strategy == "Hashed":
		label = "Hash Aggregate"
	case p.NodeType == "Aggregate" && p.Strategy == "Sorted":
		label = "Group Aggregate"
	case p.JoinType != "" && p.JoinType != "Inner":
		label += " (" + p.JoinType + ")"
	}

	target := p.Relation
	if target == "" {
		target = p.CTEName + p.FunctionName
	}
	if target != "" {
		label += " on " + target
	}
	if p.Alias != "" && p.Alias != p.Relation && target != "" {
		label += " " + p.Alias
	}
	return label
}

func pgDetail(p pgPlan) []string {
	out := []string{}
	add := func(name, value string) {
		if value != "" {
			out = append(out, name+": "+value)
		}
	}
	add("Subplan", p.SubplanName)
	add("Index", p.Index)
	add("Index condition", p.IndexCond)
	add("Recheck", p.RecheckCond)
	add("Hash condition", p.HashCond)
	add("Merge condition", p.MergeCond)
	add("Join filter", p.JoinFilter)
	add("Filter", p.Filter)
	if p.Removed > 0 {
		add("Rows removed by filter", formatCount(p.Removed))
	}
	add("Sort key", strings.Join(p.SortKey, ", "))
	add("Group key", strings.Join(p.GroupKey, ", "))
	if p.SortSpace != "" {
		add("Sort space", formatCount(p.SortUsed)+" kB ("+strings.ToLower(p.SortSpace)+")")
	}
	if p.HashBatches > 1 {
		add("Hash batches", formatCount(p.HashBatches))
	}
	if p.HitBlocks+p.ReadBlocks > 0 {
		add("Buffers", formatCount(p.HitBlocks)+" cached, "+formatCount(p.ReadBlocks)+" read")
	}
	return out
}

func formatCount(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

// ---- MySQL and MariaDB ----

// planObject is a JSON object as a list. MariaDB before 10.9 repeats a key, such
// as "table", for every joined table; a map would keep only the last one.
type planObject []planField

type planField struct {
	key   string
	value any // planObject, []any, or a scalar
}

func (o planObject) get(key string) any {
	for _, f := range o {
		if f.key == key {
			return f.value
		}
	}
	return nil
}

func (o planObject) text(key string) string { return asString(o.get(key)) }

// number reads a number, which MySQL writes as a string inside cost_info.
func (o planObject) number(key string) *float64 {
	n, err := strconv.ParseFloat(o.text(key), 64)
	if err != nil {
		return nil
	}
	return &n
}

func decodePlanValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('{'):
		obj := planObject{}
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			value, err := decodePlanValue(dec)
			if err != nil {
				return nil, err
			}
			obj = append(obj, planField{asString(key), value})
		}
		_, err = dec.Token()
		return obj, err
	case json.Delim('['):
		list := []any{}
		for dec.More() {
			value, err := decodePlanValue(dec)
			if err != nil {
				return nil, err
			}
			list = append(list, value)
		}
		_, err = dec.Token()
		return list, err
	}
	return tok, nil
}

func parseMySQLPlan(raw []byte) (ExplainResult, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	value, err := decodePlanValue(dec)
	if err != nil {
		return ExplainResult{}, fmt.Errorf("Could not read the query plan: %w", err)
	}
	doc, ok := value.(planObject)
	if !ok {
		return ExplainResult{}, fmt.Errorf("The server returned no query plan.")
	}

	var root *PlanNode
	// explain_json_format_version 2 is a different document altogether.
	if plan, ok := doc.get("query_plan").(planObject); ok {
		root, _ = mysqlV2Node(plan)
	} else if doc.get("operation") != nil {
		root, _ = mysqlV2Node(doc)
	} else {
		nodes := mysqlChildren(doc)
		if len(nodes) == 0 {
			return ExplainResult{}, fmt.Errorf("The server returned no query plan.")
		}
		root = nodes[0]
	}
	rateNodes(root)
	return ExplainResult{Root: root, TotalCost: root.Cost, Raw: string(raw)}, nil
}

// mysqlV2Node converts a node whose cost, like Postgres's, includes its children.
func mysqlV2Node(o planObject) (*PlanNode, float64) {
	n := newNode(o.text("operation"))
	n.EstRows = o.number("estimated_rows")
	n.Cost = o.number("estimated_total_cost")
	if cond := o.text("condition"); cond != "" && !strings.Contains(n.Label, cond) {
		n.Detail = append(n.Detail, "Condition: "+cond)
	}

	total, childrenTotal := 0.0, 0.0
	if n.Cost != nil {
		total = *n.Cost
	}
	inputs, _ := o.get("inputs").([]any)
	for _, in := range inputs {
		if child, ok := in.(planObject); ok {
			c, childTotal := mysqlV2Node(child)
			n.Children = append(n.Children, c)
			childrenTotal += childTotal
		}
	}
	n.own = math.Max(0, total-childrenTotal)
	if o.text("access_type") == "table" && n.EstRows != nil && *n.EstRows >= fullScanRows {
		n.Warnings = append(n.Warnings, warnFullScan)
	}
	return n, total
}

func newNode(label string) *PlanNode {
	return &PlanNode{Label: label, Detail: []string{}, Warnings: []string{}, Children: []*PlanNode{}}
}

// mysqlChildren finds the plan steps nested directly inside a value.
func mysqlChildren(value any) []*PlanNode {
	out := []*PlanNode{}
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			out = append(out, mysqlChildren(item)...)
		}
	case planObject:
		for _, f := range v {
			out = append(out, mysqlStep(f.key, f.value)...)
		}
	}
	return out
}

// mysqlStep converts one named entry. Servers nest steps under many keys and
// add new ones between versions, so an unknown object still becomes a step as
// long as it contains one, instead of hiding what is below it.
func mysqlStep(key string, value any) []*PlanNode {
	obj, isObject := value.(planObject)
	if key == "table" && isObject {
		return []*PlanNode{mysqlTable(obj)}
	}
	children := mysqlChildren(value)

	if key == "nested_loop" {
		if len(children) < 2 {
			return children
		}
		n := newNode("Nested Loop")
		n.Children = children
		return []*PlanNode{n}
	}
	if !isObject {
		return children
	}
	if len(children) == 0 && key != "query_block" && key != "union_result" {
		return nil
	}

	n := newNode(mysqlStepLabel(key, obj))
	n.Children = children
	n.Cost = obj.number("cost") // MariaDB 11
	if info, ok := obj.get("cost_info").(planObject); ok {
		n.Cost = info.number("query_cost")
	}
	for _, d := range []struct{ key, name string }{
		{"message", "Note"}, {"sort_key", "Sort key"}, {"join_type", "Join"}, {"attached_condition", "Condition"},
	} {
		if text := obj.text(d.key); text != "" {
			n.Detail = append(n.Detail, d.name+": "+text)
		}
	}
	if asBoolish(obj.get("using_filesort")) {
		n.Detail = append(n.Detail, "Uses a separate sort")
	}
	if asBoolish(obj.get("using_temporary_table")) {
		n.Detail = append(n.Detail, "Uses a temporary table")
	}
	return []*PlanNode{n}
}

func mysqlStepLabel(key string, obj planObject) string {
	switch key {
	case "query_block":
		if id := obj.text("select_id"); id != "" {
			return "Query Block #" + id
		}
		return "Query Block"
	case "ordering_operation", "filesort", "read_sorted_file":
		return "Sort"
	case "grouping_operation":
		return "Group"
	case "duplicates_removal":
		return "Remove Duplicates"
	case "union_result":
		return "Union"
	}
	words := strings.Fields(strings.NewReplacer("_", " ", "-", " ").Replace(key))
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

func mysqlTable(o planObject) *PlanNode {
	access := o.text("access_type")
	label := map[string]string{
		"ALL": "Full Table Scan", "index": "Full Index Scan", "range": "Index Range Scan",
		"ref": "Index Lookup", "ref_or_null": "Index Lookup", "eq_ref": "Unique Index Lookup",
		"const": "Constant Row", "system": "Constant Row", "index_merge": "Index Merge",
		"fulltext": "Full-Text Search",
	}[access]
	if label == "" {
		label = strings.TrimSpace("Table Access " + access)
	}
	if name := o.text("table_name"); name != "" {
		label += " on " + name
	}
	n := newNode(label)

	for _, d := range []struct{ key, name string }{
		{"message", "Note"}, {"key", "Index"}, {"attached_condition", "Condition"},
		{"index_condition", "Index condition"}, {"filtered", "Rows kept by filter (%)"},
	} {
		if text := o.text(d.key); text != "" {
			n.Detail = append(n.Detail, d.name+": "+text)
		}
	}

	n.EstRows = o.number("rows_examined_per_scan")
	if n.EstRows == nil {
		n.EstRows = o.number("rows") // MariaDB
	}
	n.Cost = o.number("cost")
	if info, ok := o.get("cost_info").(planObject); ok {
		read, eval := info.number("read_cost"), info.number("eval_cost")
		if read != nil && eval != nil {
			sum := *read + *eval
			n.Cost = &sum
		}
	}
	// A table's cost here is its own; only the enclosing block's is a total.
	if n.Cost != nil {
		n.own = *n.Cost
	}
	if access == "ALL" && n.EstRows != nil && *n.EstRows >= fullScanRows {
		n.Warnings = append(n.Warnings, warnFullScan)
	}
	n.Children = mysqlChildren(o)
	return n
}

// ---- SQLite ----

func parseSqlitePlan(rows []*orderedjson.Object) ExplainResult {
	root := newNode("Query Plan")
	byID := map[int64]*PlanNode{0: root}
	raw := make([]string, 0, len(rows))

	for _, row := range rows {
		id, parent := asSeq(mustGet(row, "id")), asSeq(mustGet(row, "parent"))
		detail := asString(mustGet(row, "detail"))
		raw = append(raw, fmt.Sprintf("%d\t%d\t%s", id, parent, detail))

		n := newNode(detail)
		// SQLite gives no row counts, so every unindexed scan is pointed out.
		if strings.HasPrefix(detail, "SCAN ") && !strings.Contains(detail, " USING ") &&
			!strings.Contains(detail, "CONSTANT ROW") && !strings.HasPrefix(detail, "SCAN (") {
			n.Warnings = append(n.Warnings, warnFullScan)
		}
		above := byID[parent]
		if above == nil {
			above = root
		}
		above.Children = append(above.Children, n)
		byID[id] = n
	}
	return ExplainResult{Root: root, Raw: strings.Join(raw, "\n")}
}

// rateNodes fills in each node's share of the plan and flags the largest.
func rateNodes(root *PlanNode) {
	var all []*PlanNode
	total := 0.0
	var walk func(*PlanNode)
	walk = func(n *PlanNode) {
		all = append(all, n)
		total += n.own
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	if total <= 0 {
		return
	}

	top := all[0]
	for _, n := range all {
		share := n.own / total
		n.Share = &share
		if n.own > top.own {
			top = n
		}
	}
	if len(all) > 1 && *top.Share >= costliestShare {
		top.Warnings = append(top.Warnings, warnCostliest)
	}
}
