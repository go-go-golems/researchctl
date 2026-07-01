import { useMemo, useState } from "react";
import type { EvaluateResponse, SessionRecord, SessionSummary } from "replapi-types";
import { createSession, evaluateSource, listSessions } from "./api/replapi";
import { getHealth, getProjectStatus, validateProject, type HealthResponse, type StatusSummary } from "./api/workbench";
import { parseJsonResult, statusTone, type StatusTone } from "./resultGuards";
import { Card, GraphPreview, MetricRow, StatusPill } from "./components/WorkbenchWidgets";
import { CodesignResultVisualizers } from "./components/CodesignVisualizers";
import { JsonInspector } from "./components/JsonInspector";
import { ReplNotebookPanel } from "./components/ReplNotebookPanel";
import { WorkbenchCodeEditor } from "./components/WorkbenchCodeEditor";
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

const defaultReplSource = `(() => {
  const codesign = require("codesign");
  const run = codesign.runSpec("two-device break-even")
    .experiment("EXP-001")
    .backend("cpu-sim")
    .topology(t => t.cpu("cpu0", { speed: 1 }).accelerator("accel0", { speed: 10, setupNs: 500 }))
    .workload(w => w.fixed({ count: 20, interarrivalNs: 100 }).stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }))
    .policy("min_finish_time")
    .metrics(m => m.latencyP95().tasksByDevice().taskTimeByDevice().deviceUtilization());

  const plainMetric = m => ({ id: m.id, value: m.value, unit: m.unit });
  const plainEvent = e => ({
    runId: e.runId, eventId: e.eventId, eventType: e.eventType, tsNs: e.tsNs,
    requestId: e.requestId, taskId: e.taskId, deviceId: e.deviceId, metadata: e.metadata
  });
  const plainRun = result => ({
    runId: result.runId,
    events: result.events.map(plainEvent),
    metrics: result.metrics.map(plainMetric)
  });

  const rawRunResult = run.run({ runId: "workbench-demo" });
  const runResult = plainRun(rawRunResult);

  const sweepResult = {
    sweepId: "speed-sweep-preview",
    cases: [5, 10, 20].map((speed, index) => ({
      caseId: "case-" + String(index + 1).padStart(3, "0"),
      runId: "preview-speed-" + speed,
      values: { accelSpeed: speed },
      metrics: [{ id: "latency_p95", value: Math.round(runResult.metrics[0].value * (10 / speed)), unit: "ns" }]
    }))
  };
  const baseline = sweepResult.cases[0].metrics[0].value;
  const comparison = {
    metricId: "latency_p95",
    baselineCase: "case-001",
    rows: sweepResult.cases.map(c => {
      const metricValue = c.metrics[0].value;
      return { caseId: c.caseId, runId: c.runId, values: c.values, metricValue, delta: metricValue - baseline, ratio: metricValue / baseline, improvement: (baseline - metricValue) / baseline };
    })
  };

  return { runResult, sweepResult, comparison };
})();`;

type LogLine = { level: "log" | "warn" | "error"; message: string };

function parsedEvaluationResult(response: EvaluateResponse | undefined): unknown {
  if (!response?.cell?.execution) {
    return undefined;
  }
  return parseJsonResult(response.cell.execution.resultJson);
}

function displayEvaluationValue(response: EvaluateResponse | undefined): unknown {
  if (!response?.cell?.execution) {
    return undefined;
  }
  const parsed = parsedEvaluationResult(response);
  if (parsed && typeof parsed === "object" && !Array.isArray(parsed) && "result" in parsed) {
    return (parsed as Record<string, unknown>).result;
  }
  return parsed ?? response.cell.execution.error ?? response.cell.execution.result ?? null;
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
  const parsedResult = useMemo(() => parsedEvaluationResult(lastEval), [lastEval]);

  function pushLog(level: LogLine["level"], message: string) {
    setLogs((current) => [...current.slice(-80), { level, message }]);
  }

  function applySessionSummary(summary: SessionSummary | undefined) {
    if (!summary) return;
    setSessionId(summary.id);
    setSessions((current) => {
      if (current.some((record) => record.sessionId === summary.id)) {
        return current.map((record) => record.sessionId === summary.id ? { ...record, sessionId: summary.id } as SessionRecord : record);
      }
      return [...current, { sessionId: summary.id } as SessionRecord];
    });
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
              <WorkbenchCodeEditor
                value={tabSource}
                readOnly={activeTab === "manifest" || activeTab === "streams"}
                onChange={(value) => activeTab === "project" ? setProjectSource(value) : setReplSource(value)}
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

          {parsedResult ? <CodesignResultVisualizers value={parsedResult} /> : null}

          <ReplNotebookPanel
            sessionId={sessionId}
            onUseSource={(source) => {
              setActiveTab("repl");
              setReplSource(source);
              pushLog("log", "loaded history source into REPL editor");
            }}
            onSessionUpdate={applySessionSummary}
            onLog={pushLog}
          />

          <Card title="Runtime result" meta={sessionId ? `session ${sessionId}` : "no session"}>
            {lastEval ? <JsonInspector label="runResult" value={displayEvaluationValue(lastEval)} /> : <div className="empty-state">Run the REPL tab to render protobuf-decoded evaluation results here.</div>}
          </Card>
        </section>
      </main>
    </div>
  );
}
