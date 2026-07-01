import { useMemo, useState } from "react";
import type { EvaluateResponse, SessionRecord } from "replapi-types";
import { createSession, evaluateSource, listSessions } from "./api/replapi";
import { getHealth, getProjectStatus, validateProject, type HealthResponse, type StatusSummary } from "./api/workbench";
import { parseJsonResult, statusTone, type StatusTone } from "./resultGuards";
import { Card, DataTable, GraphPreview, MetricRow, StatusPill, Timeline } from "./components/WorkbenchWidgets";
import "./styles/workbench.css";

const defaultProjectSource = `const researchctl = require("researchctl");

const project = researchctl.project({
  name: "CPU/GPU Inference Bench",
  goals: [
    { id: "G-1", title: "Map CPU/GPU scheduling tradeoffs" }
  ],
  experiments: [
    {
      id: "EXP-1",
      title: "Batch-size sweep",
      status: "planned",
      method: "codesign run with synthetic event stream"
    }
  ],
  reports: [
    { id: "R-1", title: "Scheduling report", format: "markdown" }
  ]
});

project;`;

const defaultReplSource = `const researchctl = require("researchctl");
const codesign = require("codesign");

({
  message: "Workbench runtime ready",
  modules: ["researchctl", "codesign"],
  next: "scaffold-run → execute → import-manifest-plan"
});`;

type LogLine = { level: "log" | "warn" | "error"; message: string };

function resultRows(response: EvaluateResponse | undefined): Array<Record<string, string | number>> {
  if (!response?.cell?.execution) {
    return [];
  }
  const parsed = parseJsonResult(response.cell.execution.resultJson);
  if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) {
    return Object.entries(parsed as Record<string, unknown>).map(([key, value]) => ({
      key,
      value: typeof value === "string" || typeof value === "number" ? value : JSON.stringify(value),
    }));
  }
  return [{ key: "result", value: String(parsed ?? response.cell.execution.result ?? "") }];
}

export default function App() {
  const [activeTab, setActiveTab] = useState<"project" | "repl" | "manifest" | "streams">("project");
  const [projectSource, setProjectSource] = useState(defaultProjectSource);
  const [replSource, setReplSource] = useState(defaultReplSource);
  const [health, setHealth] = useState<HealthResponse | undefined>();
  const [status, setStatus] = useState<StatusSummary | undefined>();
  const [lastEval, setLastEval] = useState<EvaluateResponse | undefined>();
  const [sessionId, setSessionId] = useState<string | undefined>();
  const [sessions, setSessions] = useState<SessionRecord[]>([]);
  const [busy, setBusy] = useState(false);
  const [tone, setTone] = useState<StatusTone>("idle");
  const [logs, setLogs] = useState<LogLine[]>([
    { level: "log", message: "Workbench shell loaded with legacy bench styling." },
  ]);

  const metrics = useMemo(() => [
    { label: "Goals", value: status?.counts?.goals },
    { label: "Experiments", value: status?.counts?.experiments },
    { label: "Reports", value: status?.counts?.reports },
    { label: "REPL cells", value: lastEval?.session?.cellCount },
  ], [lastEval, status]);

  function pushLog(level: LogLine["level"], message: string) {
    setLogs((current) => [...current.slice(-80), { level, message }]);
  }

  async function refreshHealth() {
    setBusy(true);
    setTone("running");
    try {
      const next = await getHealth();
      setHealth(next);
      setTone("ok");
      pushLog("log", `health ok · workspace=${next.workspace}`);
    } catch (error) {
      setTone("error");
      pushLog("error", error instanceof Error ? error.message : String(error));
    } finally {
      setBusy(false);
    }
  }

  async function runProjectValidation() {
    setBusy(true);
    setTone("running");
    try {
      const validation = await validateProject({ source: projectSource, sourceKind: "inline" });
      const nextStatus = await getProjectStatus({ source: projectSource, sourceKind: "inline" });
      setStatus(nextStatus);
      setTone(statusTone(validation.valid ? "valid" : "invalid"));
      pushLog(validation.valid ? "log" : "warn", validation.valid ? "project valid" : JSON.stringify(validation.errors ?? validation.diagnostics ?? []));
    } catch (error) {
      setTone("error");
      pushLog("error", error instanceof Error ? error.message : String(error));
    } finally {
      setBusy(false);
    }
  }

  async function refreshSessions() {
    setBusy(true);
    setTone("running");
    try {
      const response = await listSessions();
      setSessions(response.sessions);
      setTone("ok");
      pushLog("log", `loaded ${response.sessions.length} sessions`);
    } catch (error) {
      setTone("error");
      pushLog("error", error instanceof Error ? error.message : String(error));
    } finally {
      setBusy(false);
    }
  }

  async function runRepl() {
    setBusy(true);
    setTone("running");
    try {
      const session = sessionId ? { session: { id: sessionId } } : await createSession();
      const id = session.session?.id;
      if (!id) {
        throw new Error("REPL session response did not include an id");
      }
      setSessionId(id);
      if (!sessions.some((record) => record.sessionId === id)) {
        setSessions((current) => [...current, { sessionId: id } as SessionRecord]);
      }
      const evaluated = await evaluateSource(id, replSource);
      setLastEval(evaluated);
      const executionStatus = evaluated.cell?.execution?.status ?? "ok";
      setTone(statusTone(executionStatus));
      pushLog("log", `eval ${executionStatus} · session=${id}`);
      for (const event of evaluated.cell?.execution?.console ?? []) {
        pushLog(event.kind === "error" ? "error" : event.kind === "warn" ? "warn" : "log", event.message);
      }
    } catch (error) {
      setTone("error");
      pushLog("error", error instanceof Error ? error.message : String(error));
    } finally {
      setBusy(false);
    }
  }

  const tabSource = activeTab === "project" ? projectSource : activeTab === "repl" ? replSource : "// Phase 5 will bind manifest/import and artifact streams here.";

  return (
    <div className="app">
      <header className="topbar">
        <div className="brand">
          <span className="dot" />
          <span className="name">researchctl Workbench</span>
          <span className="ver">v0 · replapi graph + codesign sandbox</span>
        </div>
        <div className="topbar-right">
          <StatusPill tone={tone}>{busy ? "RUNNING" : tone.toUpperCase()}</StatusPill>
          <button className="ghost-btn" type="button" onClick={refreshHealth}>Health</button>
          <button id="run-btn" type="button" onClick={activeTab === "repl" ? runRepl : runProjectValidation}>
            ▶ {activeTab === "repl" ? "Run REPL" : "Validate Graph"}
          </button>
        </div>
      </header>

      <main className="workspace">
        <section className="editor-pane">
          <div className="tabs">
            {(["project", "repl", "manifest", "streams"] as const).map((tab) => (
              <button className={`tab-btn ${activeTab === tab ? "active" : ""}`} key={tab} type="button" onClick={() => setActiveTab(tab)}>{tab}</button>
            ))}
          </div>
          <div id="preset-row">
            <span className="preset-tag">Preset</span>
            <select aria-label="Preset" value="cpu-gpu" onChange={() => undefined}>
              <option value="cpu-gpu">CPU/GPU inference benchmark</option>
            </select>
          </div>
          <div className="session-row">
            <span className="preset-tag">Session</span>
            <select aria-label="Session" value={sessionId ?? ""} onChange={(event) => setSessionId(event.target.value || undefined)}>
              <option value="">New session on run</option>
              {sessions.map((session) => <option key={session.sessionId} value={session.sessionId}>{session.sessionId}</option>)}
            </select>
            <button className="tiny-btn" type="button" onClick={refreshSessions}>Refresh</button>
          </div>
          <div className="editor-wells">
            <div className="editor-well active">
              {activeTab === "manifest" || activeTab === "streams" ? <span className="readonly-flag">PHASE 5 PLACEHOLDER</span> : null}
              <textarea
                spellCheck={false}
                value={tabSource}
                readOnly={activeTab === "manifest" || activeTab === "streams"}
                onChange={(event) => activeTab === "project" ? setProjectSource(event.target.value) : setReplSource(event.target.value)}
              />
            </div>
          </div>
          <div className="console">
            <div className="console-head">Console</div>
            <div className="console-body">
              {logs.map((line, index) => <div className={`log-line log-${line.level}`} key={index}>{line.message}</div>)}
            </div>
          </div>
        </section>

        <section className="viz-pane">
          <Card title="Workbench overview" meta={health?.workspace ?? "backend not checked"}>
            <MetricRow metrics={metrics} />
            <GraphPreview nodes={[
              { id: "G-1", lane: "goal", status: "active" },
              { id: "EXP-1", lane: "experiment", status: status ? "planned" : "draft" },
              { id: "R-1", lane: "report", status: "draft" },
            ]} />
          </Card>

          <Card title="Artifact preview" meta="legacy timeline widget retained">
            <Timeline rows={[
              { label: "CPU preprocess", start: 0, duration: 18, tone: "accent" },
              { label: "GPU infer", start: 14, duration: 42, tone: "blue" },
              { label: "CPU reduce", start: 58, duration: 16, tone: "warn" },
            ]} />
          </Card>

          <Card title="Runtime result" meta={sessionId ? `session ${sessionId}` : "no session"}>
            {lastEval ? <DataTable rows={resultRows(lastEval)} /> : <div className="empty-state">Run the REPL tab to render protobuf-decoded evaluation results here.</div>}
          </Card>
        </section>
      </main>
    </div>
  );
}
