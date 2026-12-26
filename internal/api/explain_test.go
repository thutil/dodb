package api

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/thutil/dodb/internal/model"
)

// fixtureService returns a service connected to a fixture database, skipping the
// test when that database is not running.
func fixtureService(t *testing.T, target string) (svc *Service, id, database string) {
	t.Helper()
	t.Setenv("DODB_DATA_DIR", t.TempDir())
	t.Setenv("DODB_KEY_BACKEND", "file")

	p := model.NewConnectionProfile()
	p.ID, p.Name = "session-"+target, target
	p.Host, p.Password, p.Database = "127.0.0.1", "dodb", "dodb_fixture"
	switch target {
	case "postgres":
		p.Type, p.Port, p.User = model.Postgres, 55432, "dodb"
	case "mysql":
		p.Type, p.Port, p.User = model.Mariadb, 53306, "root"
	case "mariadb":
		p.Type, p.Port, p.User = model.Mariadb, 53307, "root"
	case "sqlite":
		path, err := filepath.Abs("../../testdata/fixtures/fixture.sqlite")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); err != nil {
			t.Skip("sqlite fixture not built - run `make fixtures-up`")
		}
		p.Type, p.FilePath, p.Database = model.Sqlite, &path, ""
	}

	svc = New("test")
	t.Cleanup(svc.Shutdown)
	svc.DB.RegisterSession(p)
	if _, err := svc.PingDatabase(p.ID, p.Database); err != nil {
		t.Skipf("%s fixture unavailable - run `make fixtures-up`: %v", target, err)
	}
	return svc, p.ID, p.Database
}

var fixtureTargets = []string{"postgres", "mysql", "mariadb", "sqlite"}

func TestGetForeignKeys_Composite(t *testing.T) {
	for _, target := range fixtureTargets {
		t.Run(target, func(t *testing.T) {
			svc, id, database := fixtureService(t, target)
			fks, err := svc.GetForeignKeys(id, database, "child")
			if err != nil {
				t.Fatal(err)
			}
			if len(fks) != 1 {
				t.Fatalf("got %d foreign keys, want 1: %+v", len(fks), fks)
			}
			fk := fks[0]
			if fk.RefTable != "parent" || !reflect.DeepEqual(fk.Columns, []string{"pa", "pb"}) ||
				!reflect.DeepEqual(fk.RefColumns, []string{"a", "b"}) {
				t.Errorf("wrong key: %+v", fk)
			}

			none, err := svc.GetForeignKeys(id, database, "parent")
			if err != nil || none == nil || len(none) != 0 {
				t.Errorf("parent has no keys: got %v, %v", none, err)
			}
		})
	}
}

// The dump turns these into ALTER TABLE ADD CONSTRAINT, which SQLite rejects.
func TestGetTableConstraints_SqliteStaysEmpty(t *testing.T) {
	svc, id, database := fixtureService(t, "sqlite")
	got, err := svc.GetTableConstraints(id, database, "child")
	if err != nil || len(got.ForeignKeys) != 0 {
		t.Errorf("got %+v, %v", got, err)
	}
}

func sqliteScratch(t *testing.T, statements ...string) (*Service, string) {
	t.Helper()
	t.Setenv("DODB_DATA_DIR", t.TempDir())
	t.Setenv("DODB_KEY_BACKEND", "file")
	path := filepath.Join(t.TempDir(), "scratch.sqlite")
	p := model.NewConnectionProfile()
	p.ID, p.Type, p.FilePath = "session-scratch", model.Sqlite, &path
	svc := New("test")
	t.Cleanup(svc.Shutdown)
	svc.DB.RegisterSession(p)
	for _, s := range statements {
		if _, err := svc.ExecuteCommand(p.ID, "", s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	return svc, p.ID
}

func TestGetForeignKeys_SqliteImplicitPrimaryKey(t *testing.T) {
	svc, id := sqliteScratch(t,
		"CREATE TABLE owner (x INT, k2 INT, k1 INT, PRIMARY KEY (k1, k2))",
		"CREATE TABLE pet (a INT, b INT, mother INT REFERENCES pet(rowid), FOREIGN KEY (a, b) REFERENCES owner)",
	)
	fks, err := svc.GetForeignKeys(id, "", "pet")
	if err != nil {
		t.Fatal(err)
	}
	for _, fk := range fks {
		if fk.RefTable == "owner" {
			if !reflect.DeepEqual(fk.RefColumns, []string{"k1", "k2"}) {
				t.Errorf("implicit key resolved to %v, want [k1 k2]", fk.RefColumns)
			}
			return
		}
	}
	t.Fatalf("no key to owner: %+v", fks)
}

func TestExplainQuery_Fixtures(t *testing.T) {
	const query = `SELECT p.label, count(*) FROM child c
		JOIN parent p ON p.a = c.pa AND p.b = c.pb
		WHERE c.id IN (SELECT id FROM hazards)
		GROUP BY p.label ORDER BY 2 DESC; -- trailing comment`

	for _, target := range fixtureTargets {
		t.Run(target, func(t *testing.T) {
			svc, id, database := fixtureService(t, target)
			got, err := svc.ExplainQuery(id, database, query, false)
			if err != nil {
				t.Fatal(err)
			}
			text := outline(got.Root)
			t.Logf("\n%s", text)
			if got.Analyzed || got.Raw == "" {
				t.Errorf("analyzed=%v raw=%q", got.Analyzed, got.Raw)
			}
			if !strings.Contains(text, "hazards") {
				t.Error("plan lost the subquery's table")
			}
			if countNodes(got.Root) < 4 {
				t.Errorf("plan has only %d steps", countNodes(got.Root))
			}

			if _, err := svc.ExplainQuery(id, database, "SELECT * FROM no_such_table", false); err == nil {
				t.Error("a bad query must report the server's error")
			}
		})
	}
}

func TestExplainQuery_UnionKeepsBothBranches(t *testing.T) {
	for _, target := range []string{"mysql", "mariadb"} {
		t.Run(target, func(t *testing.T) {
			svc, id, database := fixtureService(t, target)
			got, err := svc.ExplainQuery(id, database, "SELECT pa FROM child UNION SELECT a FROM parent", false)
			if err != nil {
				t.Fatal(err)
			}
			text := outline(got.Root)
			t.Logf("\n%s", text)
			if !strings.Contains(text, "on child") || !strings.Contains(text, "on parent") {
				t.Error("plan lost a branch")
			}
		})
	}
}

func TestExplainQuery_PostgresAnalyze(t *testing.T) {
	svc, id, database := fixtureService(t, "postgres")

	got, err := svc.ExplainQuery(id, database, "SELECT count(*) FROM generate_series(1, 5000) g WHERE g % 2 = 0", true)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("\n%s", outline(got.Root))
	if !got.Analyzed || got.ExecutionMs == nil || got.Root.ActualRows == nil || *got.Root.ActualRows != 1 {
		t.Errorf("missing measurements: %+v", got)
	}

	count := func() string {
		res, err := svc.ExecuteCommand(id, database, "SELECT count(*)::text AS n FROM child")
		if err != nil {
			t.Fatal(err)
		}
		return asString(mustGet(res.Rows[0], "n"))
	}
	before := count()
	_, err = svc.ExplainQuery(id, database,
		"WITH gone AS (DELETE FROM child RETURNING *) SELECT * FROM gone", true)
	if err == nil || !strings.Contains(err.Error(), "read-only") {
		t.Errorf("a writing CTE must be refused, got %v", err)
	}
	if after := count(); after != before {
		t.Errorf("rows changed from %s to %s", before, after)
	}
}

// Explaining a write only plans it.
func TestExplainQuery_WriteIsNotRun(t *testing.T) {
	svc, id := sqliteScratch(t, "CREATE TABLE t (v INT)", "INSERT INTO t VALUES (1)")
	if _, err := svc.ExplainQuery(id, "", "DELETE FROM t", false); err != nil {
		t.Fatal(err)
	}
	// SQLite reads $a$ as a parameter, not as a quote, so what looks like one
	// statement to the splitter is three to the driver. query_only must hold.
	_, _ = svc.ExplainQuery(id, "", "SELECT $a$; DELETE FROM t; SELECT $a$", false)

	res, err := svc.ExecuteCommand(id, "", "SELECT count(*) AS n FROM t")
	if err != nil {
		t.Fatal(err)
	}
	if n := asString(mustGet(res.Rows[0], "n")); n != "1" {
		t.Errorf("%s rows left, want 1", n)
	}
	// The connection goes back to the pool and must accept writes again.
	if _, err := svc.ExecuteCommand(id, "", "INSERT INTO t VALUES (2)"); err != nil {
		t.Errorf("connection stayed read-only: %v", err)
	}
}

func TestExplainableStatement(t *testing.T) {
	cases := []struct {
		name    string
		db      model.SupportedDB
		sql     string
		analyze bool
		want    string
		wantErr string
	}{
		{"plain", model.Postgres, " SELECT 1 ; ", false, "SELECT 1", ""},
		{"semicolon in a string", model.Postgres, "SELECT ';'", false, "SELECT ';'", ""},
		{"parentheses", model.Postgres, "(SELECT 1) UNION (SELECT 2)", true, "(SELECT 1) UNION (SELECT 2)", ""},
		{"planned write", model.Sqlite, "DELETE FROM t", false, "DELETE FROM t", ""},
		{"empty", model.Postgres, " ; ", false, "", "no statement"},
		{"two statements", model.Sqlite, "SELECT 1; DELETE FROM t", false, "", "Only one"},
		{"analyzed write", model.Postgres, "/* x */ DELETE FROM t", true, "", "only accepts SELECT"},
		{"analyze elsewhere", model.Mariadb, "SELECT 1", true, "", "only available for PostgreSQL"},
		{"already explained", model.Postgres, "EXPLAIN SELECT 1", false, "", "already"},
		{"DDL", model.Postgres, "DROP TABLE t", false, "", "DROP statements"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := explainableStatement(c.db, c.sql, c.analyze)
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("error %v, want one containing %q", err, c.wantErr)
				}
				return
			}
			if err != nil || got != c.want {
				t.Fatalf("got %q, %v; want %q", got, err, c.want)
			}
		})
	}
}

func TestParsePostgresPlan_TimesAndWarnings(t *testing.T) {
	// The inner scan runs 100 times at 0.5 ms, so it owns 50 of the 80 ms even
	// though its own line says 0.5.
	got, err := parsePostgresPlan([]byte(`[{"Execution Time": 81, "Plan": {
		"Node Type": "Sort", "Total Cost": 900, "Plan Rows": 10, "Actual Total Time": 80,
		"Actual Rows": 5000, "Actual Loops": 1, "Sort Space Type": "Disk", "Sort Space Used": 4096,
		"Plans": [{"Node Type": "Nested Loop", "Join Type": "Left", "Total Cost": 800, "Plan Rows": 10,
			"Actual Total Time": 70, "Actual Rows": 5000, "Actual Loops": 1, "Plans": [
			{"Node Type": "Seq Scan", "Relation Name": "orders", "Alias": "o",
			 "Total Cost": 5, "Plan Rows": 100, "Actual Total Time": 10, "Actual Rows": 100,
			 "Actual Loops": 1, "Rows Removed by Filter": 9900},
			{"Node Type": "Index Scan", "Relation Name": "items", "Alias": "items",
			 "Index Name": "items_pk", "Total Cost": 7, "Plan Rows": 1, "Actual Total Time": 0.5,
			 "Actual Rows": 50, "Actual Loops": 100}]}]}}]`))
	if err != nil {
		t.Fatal(err)
	}
	join := got.Root.Children[0]
	scan, index := join.Children[0], join.Children[1]

	for _, c := range []struct {
		node     *PlanNode
		label    string
		self     float64
		warnings []string
	}{
		{got.Root, "Sort", 10, []string{warnRowEstimate, warnDiskSpill}},
		{join, "Nested Loop (Left)", 10, []string{warnRowEstimate}},
		{scan, "Seq Scan on orders o", 10, []string{warnFullScan}},
		{index, "Index Scan on items", 50, []string{warnCostliest}},
	} {
		if c.node.Label != c.label || *c.node.SelfTimeMs != c.self || !slices.Equal(c.node.Warnings, c.warnings) {
			t.Errorf("got %q self=%v %v, want %q self=%v %v",
				c.node.Label, *c.node.SelfTimeMs, c.node.Warnings, c.label, c.self, c.warnings)
		}
	}
	if *index.Share != 0.625 {
		t.Errorf("share %v, want 0.625", *index.Share)
	}
}

func TestParsePostgresPlan_ParallelAndLimit(t *testing.T) {
	// Three processes each took 30 ms side by side: 30 ms elapsed, not 90.
	got, err := parsePostgresPlan([]byte(`[{"Plan": {"Node Type": "Limit", "Total Cost": 1, "Plan Rows": 1,
		"Actual Total Time": 40, "Actual Rows": 1, "Actual Loops": 1, "Plans": [
		{"Node Type": "Gather", "Workers Launched": 2, "Total Cost": 100, "Plan Rows": 5000,
		 "Actual Total Time": 40, "Actual Rows": 1, "Actual Loops": 1, "Plans": [
		{"Node Type": "Seq Scan", "Relation Name": "big", "Total Cost": 90, "Plan Rows": 2000,
		 "Actual Total Time": 30, "Actual Rows": 2000, "Actual Loops": 3}]}]}}]`))
	if err != nil {
		t.Fatal(err)
	}
	gather := got.Root.Children[0]
	if self := *gather.Children[0].SelfTimeMs; self != 30 {
		t.Errorf("parallel scan took %v ms, want 30", self)
	}
	if slices.Contains(gather.Warnings, warnRowEstimate) {
		t.Error("a step stopped early by LIMIT is not a bad estimate")
	}
}

func TestParseMySQLPlan(t *testing.T) {
	cases := []struct{ name, raw, want string }{
		{"mysql", `{"query_block": {"select_id": 1, "cost_info": {"query_cost": "130.50"},
			"ordering_operation": {"using_filesort": true, "nested_loop": [
			{"table": {"table_name": "o", "access_type": "ALL", "possible_keys": ["a"], "rows_examined_per_scan": 5000,
				"cost_info": {"read_cost": "20.00", "eval_cost": "80.00", "prefix_cost": "100.00"},
				"attached_condition": "(o.x > 1)"}},
			{"table": {"table_name": "u", "access_type": "eq_ref", "key": "PRIMARY", "rows_examined_per_scan": 1,
				"cost_info": {"read_cost": "25.00", "eval_cost": "5.50", "prefix_cost": "130.50"}}}]}}}`,
			`Query Block #1
  Sort
    Nested Loop
      Full Table Scan on o [full_scan costliest]
      Unique Index Lookup on u
`},
		// Before 10.9 MariaDB repeats "table" instead of using an array.
		{"old mariadb", `{"query_block": {"select_id": 1,
			"table": {"table_name": "a", "access_type": "ALL", "rows": 10},
			"block-nl-join": {"table": {"table_name": "b", "access_type": "ALL", "rows": 2000}, "join_type": "BNL"},
			"table": {"table_name": "c", "access_type": "ref", "key": "k", "rows": 1},
			"subqueries": [{"query_block": {"select_id": 2, "table": {"table_name": "d", "access_type": "index"}}}]}}`,
			`Query Block #1
  Full Table Scan on a
  Block Nl Join
    Full Table Scan on b [full_scan]
  Index Lookup on c
  Query Block #2
    Full Index Scan on d
`},
		{"mysql format 2", `{"query": "x", "query_plan": {"operation": "Filter: (o.x > 1)", "estimated_rows": 10,
			"estimated_total_cost": 100, "inputs": [{"operation": "Table scan on o", "access_type": "table",
			"estimated_rows": 5000, "estimated_total_cost": 90}]}}`,
			`Filter: (o.x > 1)
  Table scan on o [full_scan costliest]
`},
		{"no table", `{"query_block": {"select_id": 1, "message": "No tables used"}}`, "Query Block #1\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseMySQLPlan([]byte(c.raw))
			if err != nil {
				t.Fatal(err)
			}
			if text := outline(got.Root); text != c.want {
				t.Errorf("got\n%swant\n%s", text, c.want)
			}
		})
	}
}

func outline(root *PlanNode) string {
	var b strings.Builder
	var walk func(*PlanNode, int)
	walk = func(n *PlanNode, depth int) {
		b.WriteString(strings.Repeat("  ", depth) + n.Label)
		if len(n.Warnings) > 0 {
			fmt.Fprintf(&b, " %v", n.Warnings)
		}
		b.WriteByte('\n')
		for _, c := range n.Children {
			walk(c, depth+1)
		}
	}
	walk(root, 0)
	return b.String()
}

func countNodes(n *PlanNode) int {
	total := 1
	for _, c := range n.Children {
		total += countNodes(c)
	}
	return total
}
