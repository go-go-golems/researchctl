import { useMemo, useState } from "react";
import {
  comparisonBars,
  comparisonRows,
  eventFilterOptions,
  eventRows,
  extractMetricComparison,
  extractRunResult,
  extractSweepResult,
  filterEvents,
  metricCards,
  schedulerDecisionRows,
  sweepRows,
  timelineRowsFromEvents,
  type EventFilter,
  type MetricComparison,
} from "../codesign";
import { Card, DataTable, MetricRow, Timeline } from "./WorkbenchWidgets";

export function CodesignResultVisualizers({ value }: { value: unknown }) {
  const run = useMemo(() => extractRunResult(value), [value]);
  const sweep = useMemo(() => extractSweepResult(value), [value]);
  const comparison = useMemo(() => extractMetricComparison(value), [value]);

  if (!run && !sweep && !comparison) {
    return null;
  }

  return (
    <div className="codesign-visualizers">
      {run ? <RunResultPanel value={run} /> : null}
      {sweep ? <SweepPanel sweep={sweep} comparison={comparison} /> : comparison ? <ComparisonPanel comparison={comparison} /> : null}
    </div>
  );
}

function RunResultPanel({ value }: { value: NonNullable<ReturnType<typeof extractRunResult>> }) {
  const [filter, setFilter] = useState<EventFilter>({});
  const filteredEvents = useMemo(() => filterEvents(value.events, filter), [filter, value.events]);
  const timelineRows = useMemo(() => timelineRowsFromEvents(filteredEvents), [filteredEvents]);
  const schedulerRows = useMemo(() => schedulerDecisionRows(filteredEvents), [filteredEvents]);

  return (
    <>
      <Card title="Codesign metrics" meta={`${value.runId} · ${value.events.length} events`}>
        <MetricRow metrics={metricCards(value.metrics)} />
      </Card>
      <Card title="Device timeline" meta={`${timelineRows.length} completed tasks`}>
        {timelineRows.length > 0 ? <Timeline rows={timelineRows.slice(0, 80)} /> : <div className="empty-note">No task_started/task_completed events match the current filters.</div>}
      </Card>
      <Card title="Event stream" meta={`${filteredEvents.length}/${value.events.length} visible`}>
        <EventFilters events={value.events} filter={filter} onChange={setFilter} />
        <DataTable rows={eventRows(filteredEvents, 80)} />
      </Card>
      <Card title="Scheduler decisions" meta={`${schedulerRows.length} rows`}>
        <DataTable rows={schedulerRows.slice(0, 80).map((row) => ({ ...row }))} />
      </Card>
    </>
  );
}

function EventFilters({ events, filter, onChange }: { events: NonNullable<ReturnType<typeof extractRunResult>>["events"]; filter: EventFilter; onChange: (next: EventFilter) => void }) {
  const fields: Array<{ key: keyof EventFilter; label: string }> = [
    { key: "eventType", label: "type" },
    { key: "requestId", label: "request" },
    { key: "taskId", label: "task" },
    { key: "deviceId", label: "device" },
  ];
  return (
    <div className="filter-row">
      {fields.map((field) => (
        <label className="filter-control" key={field.key}>
          <span>{field.label}</span>
          <select
            value={filter[field.key] ?? ""}
            onChange={(event) => onChange({ ...filter, [field.key]: event.target.value || undefined })}
          >
            <option value="">all</option>
            {eventFilterOptions(events, field.key).map((option) => <option key={option} value={option}>{option}</option>)}
          </select>
        </label>
      ))}
      <button className="tiny-btn" type="button" onClick={() => onChange({})}>Clear</button>
    </div>
  );
}

function SweepPanel({ sweep, comparison }: { sweep: NonNullable<ReturnType<typeof extractSweepResult>>; comparison?: MetricComparison }) {
  return (
    <>
      <Card title="Sweep cases" meta={sweep.sweepId}>
        <DataTable rows={sweepRows(sweep)} />
      </Card>
      {comparison ? <ComparisonPanel comparison={comparison} /> : null}
    </>
  );
}

function ComparisonPanel({ comparison }: { comparison: MetricComparison }) {
  return (
    <Card title="Metric comparison" meta={`${comparison.metricId} · baseline ${comparison.baselineCase}`}>
      <BarComparison rows={comparisonBars(comparison)} />
      <DataTable rows={comparisonRows(comparison)} />
    </Card>
  );
}

function BarComparison({ rows }: { rows: Array<{ label: string; value: number; tone?: "accent" | "warn" | "blue" }> }) {
  const max = Math.max(1, ...rows.map((row) => row.value));
  return (
    <div className="bar-chart" aria-label="Metric comparison chart">
      {rows.map((row) => (
        <div className="bar-row" key={row.label}>
          <span className="bar-label">{row.label}</span>
          <span className="bar-track">
            <span className={`bar-fill bar-${row.tone ?? "accent"}`} style={{ width: `${Math.max(2, (row.value / max) * 100)}%` }} />
          </span>
          <span className="bar-value">{Number(row.value.toFixed(3))}</span>
        </div>
      ))}
    </div>
  );
}
