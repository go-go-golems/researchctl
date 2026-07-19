import { useMemo, useState } from "react";

export function JsonInspector({ value, label = "JSON", defaultMode = "tree" }: { value: unknown; label?: string; defaultMode?: "tree" | "raw" }) {
  const [mode, setMode] = useState<"tree" | "raw">(defaultMode);
  const [copied, setCopied] = useState(false);
  const raw = useMemo(() => stringifyJSON(value), [value]);

  async function copy() {
    await copyText(raw);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1200);
  }

  return (
    <div className="json-inspector">
      <div className="json-toolbar">
        <div className="json-toolbar-left">
          <span className="json-label">{label}</span>
          <button className={`json-mode ${mode === "tree" ? "active" : ""}`} type="button" onClick={() => setMode("tree")}>Parsed tree</button>
          <button className={`json-mode ${mode === "raw" ? "active" : ""}`} type="button" onClick={() => setMode("raw")}>Raw JSON</button>
        </div>
        <button className="copy-icon-btn" type="button" onClick={copy} aria-label={`Copy ${label} JSON to clipboard`} title="Copy JSON">
          <span aria-hidden="true">⧉</span>
          <span className="copy-status">{copied ? "copied" : "copy"}</span>
        </button>
      </div>
      {mode === "raw" ? (
        <pre className="json-raw">{raw}</pre>
      ) : (
        <div className="json-tree" role="tree" aria-label={`${label} parsed JSON tree`}>
          <JsonTreeNode name="root" value={value} depth={0} root />
        </div>
      )}
    </div>
  );
}

function JsonTreeNode({ name, value, depth, root = false }: { name: string; value: unknown; depth: number; root?: boolean }) {
  if (Array.isArray(value)) {
    const visible = value.slice(0, 100);
    return (
      <details className="json-node" open={depth < 2 || root}>
        <summary>
          {!root ? <span className="json-key">{name}</span> : null}
          {!root ? <span className="json-punct">: </span> : null}
          <span className="json-kind">Array</span><span className="json-dim">({value.length})</span>
        </summary>
        <div className="json-children">
          {visible.map((item, index) => <JsonTreeNode key={index} name={String(index)} value={item} depth={depth + 1} />)}
          {value.length > visible.length ? <div className="json-leaf json-dim">… {value.length - visible.length} more items</div> : null}
        </div>
      </details>
    );
  }

  if (isRecord(value)) {
    const entries = Object.entries(value);
    const visible = entries.slice(0, 160);
    return (
      <details className="json-node" open={depth < 2 || root}>
        <summary>
          {!root ? <span className="json-key">{name}</span> : null}
          {!root ? <span className="json-punct">: </span> : null}
          <span className="json-kind">Object</span><span className="json-dim">({entries.length})</span>
        </summary>
        <div className="json-children">
          {visible.map(([key, nested]) => <JsonTreeNode key={key} name={key} value={nested} depth={depth + 1} />)}
          {entries.length > visible.length ? <div className="json-leaf json-dim">… {entries.length - visible.length} more properties</div> : null}
        </div>
      </details>
    );
  }

  return (
    <div className="json-leaf" role="treeitem">
      <span className="json-key">{name}</span><span className="json-punct">: </span><JsonPrimitive value={value} />
    </div>
  );
}

function JsonPrimitive({ value }: { value: unknown }) {
  if (value === null) return <span className="json-null">null</span>;
  if (typeof value === "string") return <span className="json-string">{JSON.stringify(value)}</span>;
  if (typeof value === "number") return <span className="json-number">{String(value)}</span>;
  if (typeof value === "boolean") return <span className="json-boolean">{String(value)}</span>;
  if (typeof value === "undefined") return <span className="json-null">undefined</span>;
  if (typeof value === "bigint") return <span className="json-number">{String(value)}</span>;
  return <span className="json-string">{JSON.stringify(String(value))}</span>;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function stringifyJSON(value: unknown): string {
  try {
    return JSON.stringify(value, (_key, nested) => typeof nested === "bigint" ? nested.toString() : nested, 2) ?? "undefined";
  } catch {
    return String(value);
  }
}

async function copyText(text: string): Promise<void> {
  if (navigator.clipboard?.writeText) {
    await navigator.clipboard.writeText(text);
    return;
  }
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.style.position = "fixed";
  textarea.style.left = "-9999px";
  document.body.appendChild(textarea);
  textarea.focus();
  textarea.select();
  try {
    document.execCommand("copy");
  } finally {
    document.body.removeChild(textarea);
  }
}
