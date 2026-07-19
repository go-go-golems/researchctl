import type { ReactNode } from "react";
import { formatMetric, type StatusTone } from "../resultGuards";

export function StatusPill({ tone, children }: { tone: StatusTone; children: ReactNode }) {
  return <span className={`status-pill status-${tone}`}>{children}</span>;
}

export function Card({ title, meta, children }: { title: string; meta?: ReactNode; children: ReactNode }) {
  return (
    <section className="card">
      <div className="card-head">
        <div className="card-title">{title}</div>
        {meta ? <div className="card-meta">{meta}</div> : null}
      </div>
      {children}
    </section>
  );
}

export function MetricRow({ metrics }: { metrics: Array<{ label: string; value: string | number | undefined }> }) {
  return (
    <div className="metric-row">
      {metrics.map((metric) => (
        <div className="metric-card" key={metric.label}>
          <div className="metric-label">{metric.label}</div>
          <div className="metric-value">{formatMetric(metric.value)}</div>
        </div>
      ))}
    </div>
  );
}

export function Timeline({ rows }: { rows: Array<{ label: string; start: number; duration: number; tone?: "accent" | "warn" | "blue" }> }) {
  const maxEnd = Math.max(1, ...rows.map((row) => row.start + row.duration));
  return (
    <div className="timeline">
      <div className="timeline-head">Device timeline</div>
      {rows.map((row) => {
        const left = (row.start / maxEnd) * 100;
        const width = Math.max(2, (row.duration / maxEnd) * 100);
        return (
          <div className="timeline-row" key={`${row.label}-${row.start}`}>
            <div className="timeline-label" title={row.label}>{row.label}</div>
            <div className="timeline-track">
              <span
                className={`timeline-bar timeline-${row.tone ?? "accent"}`}
                style={{ left: `${left}%`, width: `${width}%` }}
                title={`${row.start} → ${row.start + row.duration}`}
              />
            </div>
          </div>
        );
      })}
    </div>
  );
}

export function GraphPreview({ nodes }: { nodes: Array<{ id: string; lane: string; status?: string }> }) {
  return (
    <div className="graph-preview">
      <div className="graph-lane-labels">
        {[...new Set(nodes.map((node) => node.lane))].map((lane) => (
          <span key={lane}>{lane}</span>
        ))}
      </div>
      <div className="graph-canvas">
        {nodes.map((node, index) => (
          <div className="graph-node" key={node.id} style={{ left: `${8 + index * 18}%`, top: `${22 + (index % 3) * 22}%` }}>
            <span className="graph-node-id">{node.id}</span>
            <span className="graph-node-status">{node.status ?? "draft"}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

export function DataTable({ rows }: { rows: Array<Record<string, ReactNode>> }) {
  const keys = Array.from(new Set(rows.flatMap((row) => Object.keys(row))));
  if (rows.length === 0) {
    return <div className="empty-note">No rows yet.</div>;
  }
  return (
    <table className="data-table">
      <thead>
        <tr>{keys.map((key) => <th key={key}>{key}</th>)}</tr>
      </thead>
      <tbody>
        {rows.map((row, index) => (
          <tr key={index}>
            {keys.map((key) => <td key={key}>{row[key] ?? ""}</td>)}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
