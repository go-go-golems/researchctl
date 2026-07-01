import { useEffect, useState, type ReactNode } from "react";
import type { BindingDocRecord, BindingView, EvaluationRecord, ExportSessionResponse, SessionSummary } from "replapi-types";
import { exportSession, getBindings, getDocs, getHistory, getSession, restoreSession } from "../api/replapi";
import { JsonInspector } from "./JsonInspector";
import { Card } from "./WorkbenchWidgets";

export function ReplNotebookPanel({
  sessionId,
  onUseSource,
  onSessionUpdate,
  onLog,
}: {
  sessionId?: string;
  onUseSource: (source: string) => void;
  onSessionUpdate: (summary: SessionSummary | undefined) => void;
  onLog: (level: "log" | "warn" | "error", message: string) => void;
}) {
  const [history, setHistory] = useState<EvaluationRecord[]>([]);
  const [bindings, setBindings] = useState<BindingView[]>([]);
  const [docs, setDocs] = useState<BindingDocRecord[]>([]);
  const [exported, setExported] = useState<ExportSessionResponse | undefined>();
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("No session selected.");

  async function refreshAll() {
    if (!sessionId) return;
    setBusy(true);
    try {
      const [snapshot, nextHistory, nextBindings, nextDocs] = await Promise.all([
        getSession(sessionId),
        getHistory(sessionId),
        getBindings(sessionId),
        getDocs(sessionId),
      ]);
      setHistory(nextHistory.history);
      setBindings(nextBindings.bindings);
      setDocs(nextDocs.docs);
      onSessionUpdate(snapshot.session);
      setMessage(`Loaded ${nextHistory.history.length} history rows, ${nextBindings.bindings.length} bindings, ${nextDocs.docs.length} docs.`);
    } catch (error) {
      const msg = error instanceof Error ? error.message : String(error);
      setMessage(msg);
      onLog("error", msg);
    } finally {
      setBusy(false);
    }
  }

  async function handleExport() {
    if (!sessionId) return;
    setBusy(true);
    try {
      const response = await exportSession(sessionId);
      setExported(response);
      setMessage(`Exported ${response.sessionExport?.evaluations.length ?? 0} evaluations.`);
    } catch (error) {
      const msg = error instanceof Error ? error.message : String(error);
      setMessage(msg);
      onLog("error", msg);
    } finally {
      setBusy(false);
    }
  }

  async function handleRestore() {
    if (!sessionId) return;
    setBusy(true);
    try {
      const response = await restoreSession(sessionId);
      onSessionUpdate(response.session);
      setMessage(`Restored session ${response.session?.id ?? sessionId}.`);
      await refreshAll();
    } catch (error) {
      const msg = error instanceof Error ? error.message : String(error);
      setMessage(msg);
      onLog("error", msg);
    } finally {
      setBusy(false);
    }
  }

  useEffect(() => {
    setExported(undefined);
    if (sessionId) {
      void refreshAll();
    } else {
      setHistory([]);
      setBindings([]);
      setDocs([]);
      setMessage("No session selected.");
    }
    // refreshAll intentionally closes over callbacks; this effect should run for session changes only.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sessionId]);

  return (
    <Card title="REPL notebook" meta={sessionId ? `${history.length} evals · ${bindings.length} bindings` : "no session"}>
      <div className="repl-panel-toolbar">
        <button className="tiny-btn" type="button" disabled={!sessionId || busy} onClick={refreshAll}>Refresh</button>
        <button className="tiny-btn" type="button" disabled={!sessionId || busy} onClick={handleExport}>Export</button>
        <button className="tiny-btn" type="button" disabled={!sessionId || busy} onClick={handleRestore}>Restore</button>
        <span className="repl-panel-message">{busy ? "loading…" : message}</span>
      </div>
      <div className="repl-panel-grid">
        <PanelColumn title="History" empty="No evaluations yet.">
          {history.slice().reverse().slice(0, 12).map((entry) => (
            <button className="history-row" key={String(entry.evaluationId)} type="button" onClick={() => onUseSource(entry.rawSource)}>
              <span className={entry.ok ? "history-status ok" : "history-status error"}>{entry.ok ? "ok" : "err"}</span>
              <span className="history-cell">#{entry.cellId}</span>
              <span className="history-source">{entry.rawSource.split("\n")[0] || "(empty)"}</span>
            </button>
          ))}
        </PanelColumn>
        <PanelColumn title="Bindings" empty="No bindings captured.">
          {bindings.slice(0, 16).map((binding) => (
            <div className="binding-row" key={binding.name}>
              <div><span className="binding-name">{binding.name}</span> <span className="binding-kind">{binding.kind || binding.runtime?.valueKind || "value"}</span></div>
              <div className="binding-preview">{binding.runtime?.preview || binding.declaredSnippet || "—"}</div>
              <div className="binding-meta">cell #{binding.lastUpdatedCell || binding.declaredInCell || 0}</div>
            </div>
          ))}
        </PanelColumn>
        <PanelColumn title="Docs" empty="No binding docs yet.">
          {docs.slice(0, 10).map((doc) => (
            <div className="doc-row" key={`${doc.symbolName}-${doc.cellId}`}>
              <div><span className="binding-name">{doc.symbolName}</span> <span className="binding-kind">{doc.sourceKind || "doc"}</span></div>
              <pre>{doc.rawDoc || "(empty doc)"}</pre>
            </div>
          ))}
        </PanelColumn>
      </div>
      {exported ? <div className="repl-export"><JsonInspector label="sessionExport" value={exported.sessionExport ?? exported} defaultMode="raw" /></div> : null}
    </Card>
  );
}

function PanelColumn({ title, empty, children }: { title: string; empty: string; children: ReactNode }) {
  const hasChildren = Array.isArray(children) ? children.length > 0 : Boolean(children);
  return (
    <section className="repl-panel-column">
      <div className="repl-panel-title">{title}</div>
      <div className="repl-panel-list">
        {hasChildren ? children : <div className="empty-note">{empty}</div>}
      </div>
    </section>
  );
}
