export type DBType = "mariadb" | "postgres" | "sqlite" | "mssql";

export interface ConnectionProfile {
  id: string;
  name: string;
  type: DBType;
  host: string;
  port: number;
  user: string;
  password?: string;
  database: string;
  filePath?: string;
  group?: string;
  keepAlive?: boolean;
  savePassword?: boolean;
  createdAt?: string;
  updatedAt?: string;
}

export interface ColumnInfo {
  name: string;
  type: string;
  nullable: boolean;
  primaryKey: boolean;
  default?: string | null;
  autoIncrement?: boolean;
  extra?: string;
}

export interface TableRowData {
  [key: string]: unknown;
}

export interface QueryExecutionResult {
  rows?: Record<string, unknown>[];
  /** Rows the statement handed back (SELECT and friends). */
  rowsReturned?: number;
  /** Rows the statement changed (INSERT/UPDATE/DELETE); null for queries. */
  affectedRows?: number | null;
  insertId?: number | string;
  fields?: string[];
  executionTimeMs?: number;
  error?: string;
}

export type FilterOperator =
  | "equals"
  | "contains"
  | "startsWith"
  | "endsWith"
  | "gt"
  | "gte"
  | "lt"
  | "lte"
  | "neq"
  | "isNull"
  | "isNotNull";

export interface ColumnFilter {
  id: string;
  column: string;
  operator: FilterOperator;
  value: string;
}

/** One foreign key, columns paired by position with refColumns. */
export interface ForeignKeyInfo {
  name: string;
  columns: string[];
  refTable: string;
  refColumns: string[];
}

export type PlanWarning = "full_scan" | "row_estimate" | "disk_spill" | "costliest";

/** One step of a query plan. Numbers the engine does not report are null. */
export interface PlanNode {
  label: string;
  detail: string[];
  estRows: number | null;
  actualRows: number | null;
  loops: number | null;
  cost: number | null;
  selfTimeMs: number | null;
  /** This step's part of the plan, 0 to 1: of the time if it ran, else of the cost. */
  share: number | null;
  warnings: PlanWarning[];
  children: PlanNode[];
}

export interface ExplainResult {
  root: PlanNode;
  totalCost: number | null;
  executionMs: number | null;
  analyzed: boolean;
  raw: string;
}

export interface AuditLogEntry {
  id: string;
  timestamp: string;
  profileId?: string;
  profileName?: string;
  dbType?: string;
  database?: string;
  actionType: "QUERY" | "SELECT" | "INSERT" | "UPDATE" | "DELETE" | "DDL" | "IMPORT" | "CONNECT" | "TEST" | "COMMIT" | string;
  sql?: string;
  status: "SUCCESS" | "ERROR";
  errorMessage?: string;
  executionTimeMs?: number;
  affectedRows?: number;
}

export interface AuditLogFilter {
  search?: string;
  profileId?: string;
  actionType?: string;
  status?: string;
  startDate?: string;
  endDate?: string;
}

export type JoinType = "INNER" | "LEFT" | "RIGHT" | "FULL";

export interface VisualJoinInfo {
  id: string;
  joinType: JoinType;
  fromTable: string;
  fromColumn: string;
  toTable: string;
  toColumn: string;
}

export type VisualFilterOperator =
  | "="
  | "!="
  | ">"
  | "<"
  | ">="
  | "<="
  | "LIKE"
  | "NOT LIKE"
  | "IN"
  | "IS NULL"
  | "IS NOT NULL";

export interface VisualFilterCondition {
  id: string;
  table: string;
  column: string;
  operator: VisualFilterOperator;
  value: string;
  logic: "AND" | "OR";
}

export interface VisualSortCondition {
  id: string;
  table: string;
  column: string;
  direction: "ASC" | "DESC";
}

export type AggregateFunction =
  | "NONE"
  | "COUNT"
  | "SUM"
  | "AVG"
  | "MIN"
  | "MAX"
  | "COUNT_DISTINCT";

export interface VisualGroupByCondition {
  id: string;
  table: string;
  column: string;
}

export interface VisualAggregateItem {
  id: string;
  table: string;
  column: string;
  func: AggregateFunction;
  alias?: string;
}

export interface VisualHavingCondition {
  id: string;
  table: string;
  column: string;
  func: AggregateFunction;
  operator: VisualFilterOperator;
  value: string;
  logic: "AND" | "OR";
}

