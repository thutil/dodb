import React, { useMemo, useState } from "react";
import { AlertTriangle, ChevronDown, ChevronRight } from "lucide-react";
import { ExplainResult, PlanNode, PlanWarning } from "../types";
import { Language, t, TranslationKey } from "../utils/i18n";

interface ExplainPlanViewProps {
  plan: ExplainResult;
  language?: Language;
}

const WARNING_TEXT: Record<PlanWarning, { label: TranslationKey; hint: TranslationKey }> = {
  full_scan: { label: "planWarnFullScan", hint: "planWarnFullScanHint" },
  row_estimate: { label: "planWarnRowEstimate", hint: "planWarnRowEstimateHint" },
  disk_spill: { label: "planWarnDiskSpill", hint: "planWarnDiskSpillHint" },
  costliest: { label: "planWarnCostliest", hint: "planWarnCostliestHint" },
};

const INDENT_PX = 18;

function formatNumber(value: number): string {
  return value.toLocaleString("en-US", { maximumFractionDigits: Math.abs(value) < 10 ? 2 : 0 });
}

/** The visible rows of the tree, in reading order. Paths like "0.1.2" identify nodes. */
function visibleSteps(root: PlanNode, collapsed: Set<string>) {
  const out: { node: PlanNode; path: string; depth: number }[] = [];
  const walk = (node: PlanNode, path: string, depth: number) => {
    out.push({ node, path, depth });
    if (!collapsed.has(path)) node.children.forEach((child, i) => walk(child, `${path}.${i}`, depth + 1));
  };
  walk(root, "0", 0);
  return out;
}

export const ExplainPlanView: React.FC<ExplainPlanViewProps> = ({ plan, language = "en" }) => {
  const [view, setView] = useState<"tree" | "raw">("tree");
  // Collapsed paths only mean something for the plan they were collapsed in.
  const [collapse, setCollapse] = useState<{ plan: ExplainResult; paths: Set<string> }>({ plan, paths: new Set() });
  const collapsed = useMemo(() => (collapse.plan === plan ? collapse.paths : new Set<string>()), [collapse, plan]);
  const steps = useMemo(() => visibleSteps(plan.root, collapsed), [plan, collapsed]);
  const hasRows = steps.some(({ node }) => node.estRows !== null);
  const hasShare = plan.root.share !== null;

  const toggle = (path: string) => {
    const paths = new Set(collapsed);
    if (!paths.delete(path)) paths.add(path);
    setCollapse({ plan, paths });
  };

  const rowsCell = (node: PlanNode) => {
    if (node.estRows === null) return null;
    const est = formatNumber(node.estRows);
    if (node.actualRows === null) return est;
    if (node.loops === 0) return t("planNeverRan", language);
    const actual = formatNumber(node.actualRows);
    return (
      <span title={t("planRowsTitle", language, { est, actual, loops: formatNumber(node.loops ?? 1) })}>
        {actual} <span className="plan-muted">/ {est}</span>
      </span>
    );
  };

  return (
    <div className="plan-view">
      <div className="plan-bar">
        <div className="plan-toggle" role="group">
          {(["tree", "raw"] as const).map((v) => (
            <button key={v} type="button" className={view === v ? "active" : ""} aria-pressed={view === v} onClick={() => setView(v)}>
              {t(v === "tree" ? "planTree" : "planRaw", language)}
            </button>
          ))}
        </div>
        {plan.executionMs !== null && (
          <span>{t("planExecutionTime", language, { ms: formatNumber(plan.executionMs) })}</span>
        )}
        {plan.totalCost !== null && (
          <span>{t("planTotalCost", language, { cost: formatNumber(plan.totalCost) })}</span>
        )}
        {!plan.analyzed && <span className="plan-muted">{t("planEstimateOnly", language)}</span>}
      </div>

      {view === "raw" ? (
        <pre className="plan-raw font-mono">{plan.raw}</pre>
      ) : (
        <div className="plan-scroll">
          <table className="plan-table">
            <thead>
              <tr>
                <th>{t("planStep", language)}</th>
                {hasRows && <th className="plan-num">{t(plan.analyzed ? "planRowsActual" : "planRows", language)}</th>}
                {hasShare && <th className="plan-share-col">{t(plan.analyzed ? "planShareTime" : "planShareCost", language)}</th>}
              </tr>
            </thead>
            <tbody>
              {steps.map(({ node, path, depth }) => {
                const isCollapsed = collapsed.has(path);
                const isHot = node.warnings.includes("costliest");
                return (
                  <tr key={path} className={node.loops === 0 ? "plan-unused" : ""}>
                    <td>
                      <div className="plan-step" style={{ paddingLeft: depth * INDENT_PX }}>
                        {node.children.length > 0 ? (
                          <button
                            type="button"
                            className="plan-caret"
                            onClick={() => toggle(path)}
                            aria-expanded={!isCollapsed}
                            aria-label={t(isCollapsed ? "planExpand" : "planCollapse", language)}
                          >
                            {isCollapsed ? <ChevronRight size={13} /> : <ChevronDown size={13} />}
                          </button>
                        ) : (
                          <span className="plan-caret" />
                        )}
                        <div className="plan-text">
                          <div className="plan-title">
                            <span className="plan-label">{node.label}</span>
                            {node.warnings.map((w) => (
                              <span key={w} className={`plan-warning ${w === "costliest" ? "is-hot" : ""}`} title={t(WARNING_TEXT[w].hint, language)}>
                                <AlertTriangle size={10} />
                                {t(WARNING_TEXT[w].label, language)}
                              </span>
                            ))}
                          </div>
                          {node.detail.map((line, i) => (
                            <div key={i} className="plan-detail font-mono">{line}</div>
                          ))}
                        </div>
                      </div>
                    </td>
                    {hasRows && <td className="plan-num font-mono">{rowsCell(node)}</td>}
                    {hasShare && (
                      <td className="plan-share-col">
                        <div className="plan-share">
                          <div className="plan-track">
                            <div className={`plan-fill ${isHot ? "is-hot" : ""}`} style={{ width: `${(node.share ?? 0) * 100}%` }} />
                          </div>
                          <span className="plan-pct font-mono">
                            {node.selfTimeMs !== null ? `${formatNumber(node.selfTimeMs)} ms` : `${Math.round((node.share ?? 0) * 100)}%`}
                          </span>
                        </div>
                      </td>
                    )}
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      <style jsx>{`
        .plan-view {
          display: flex;
          flex-direction: column;
          flex: 1;
          min-height: 0;
          font-size: 12px;
          color: var(--text-main);
        }
        .plan-bar {
          display: flex;
          flex-wrap: wrap;
          align-items: center;
          gap: 6px 14px;
          padding: 8px 12px;
          border-bottom: 1px solid var(--border-light);
          color: var(--text-sub);
        }
        .plan-toggle {
          display: inline-flex;
          gap: 2px;
          padding: 2px;
          background: var(--bg-tertiary);
          border: 1px solid var(--border-light);
          border-radius: var(--radius-sm);
        }
        .plan-toggle button {
          padding: 2px 10px;
          border: none;
          border-radius: var(--radius-xs);
          background: transparent;
          color: var(--text-sub);
          font: inherit;
          cursor: pointer;
        }
        .plan-toggle button.active {
          background: var(--bg-card);
          color: var(--text-main);
          box-shadow: var(--shadow-sm);
        }
        .plan-muted {
          color: var(--text-sub);
          opacity: 0.8;
        }
        .plan-raw {
          flex: 1;
          min-height: 0;
          margin: 0;
          padding: 12px;
          overflow: auto;
          font-size: 11px;
          line-height: 1.5;
          user-select: text;
        }
        .plan-scroll {
          flex: 1;
          min-height: 0;
          overflow: auto;
        }
        .plan-table {
          width: 100%;
          border-collapse: collapse;
        }
        .plan-table th {
          position: sticky;
          top: 0;
          z-index: 1;
          padding: 6px 12px;
          background: var(--bg-card);
          border-bottom: 1px solid var(--border-light);
          color: var(--text-sub);
          font-size: 11px;
          font-weight: 500;
          text-align: left;
          white-space: nowrap;
        }
        .plan-table td {
          padding: 6px 12px;
          border-bottom: 1px solid var(--border-light);
          vertical-align: top;
        }
        .plan-table tr:hover td {
          background: var(--bg-hover);
        }
        .plan-table .plan-num {
          text-align: right;
          white-space: nowrap;
        }
        .plan-unused {
          opacity: 0.6;
        }
        .plan-step {
          display: flex;
          align-items: flex-start;
          gap: 4px;
        }
        .plan-caret {
          display: inline-flex;
          align-items: center;
          justify-content: center;
          flex: 0 0 18px;
          height: 18px;
          padding: 0;
          border: none;
          border-radius: var(--radius-xs);
          background: transparent;
          color: var(--text-sub);
        }
        button.plan-caret {
          cursor: pointer;
        }
        button.plan-caret:hover {
          background: var(--bg-active);
        }
        .plan-text {
          min-width: 0;
          user-select: text;
        }
        .plan-title {
          display: flex;
          flex-wrap: wrap;
          align-items: center;
          gap: 4px 8px;
          line-height: 18px;
        }
        .plan-label {
          font-weight: 600;
        }
        .plan-detail {
          color: var(--text-sub);
          font-size: 11px;
          line-height: 1.5;
          overflow-wrap: anywhere;
        }
        .plan-warning {
          display: inline-flex;
          align-items: center;
          gap: 4px;
          padding: 0 6px;
          border: 1px solid var(--accent-amber);
          border-radius: var(--radius-xs);
          color: var(--accent-amber);
          font-size: 10px;
          white-space: nowrap;
        }
        .plan-warning.is-hot {
          border-color: var(--accent-red);
          color: var(--accent-red);
        }
        .plan-share-col {
          width: 190px;
        }
        .plan-share {
          display: flex;
          align-items: center;
          gap: 8px;
          height: 18px;
        }
        .plan-track {
          flex: 1;
          height: 6px;
          overflow: hidden;
          border-radius: 3px;
          background: var(--bg-tertiary);
        }
        .plan-fill {
          height: 100%;
          border-radius: 3px;
          background: var(--accent-blue);
        }
        .plan-fill.is-hot {
          background: var(--accent-red);
        }
        .plan-pct {
          flex: 0 0 64px;
          text-align: right;
          font-size: 11px;
          white-space: nowrap;
        }
      `}</style>
    </div>
  );
};
