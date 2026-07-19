import { useMemo } from "react";
import CodeMirror from "@uiw/react-codemirror";
import { javascript } from "@codemirror/lang-javascript";
import { oneDark } from "@codemirror/theme-one-dark";
import { EditorView } from "@codemirror/view";

const workbenchTheme = EditorView.theme({
  "&": {
    height: "100%",
    backgroundColor: "var(--bg-well)",
    color: "var(--text)",
    fontFamily: "var(--mono)",
    fontSize: "13px",
  },
  ".cm-scroller": {
    fontFamily: "var(--mono)",
    lineHeight: "1.5",
  },
  ".cm-content": {
    padding: "10px 0",
    minHeight: "100%",
  },
  ".cm-line": {
    padding: "0 10px",
  },
  ".cm-gutters": {
    backgroundColor: "var(--bg-well)",
    color: "var(--text-dim)",
    borderRight: "1px solid var(--border)",
  },
  ".cm-activeLine": {
    backgroundColor: "rgba(79,227,161,0.06)",
  },
  ".cm-activeLineGutter": {
    backgroundColor: "rgba(79,227,161,0.08)",
    color: "var(--accent)",
  },
  ".cm-cursor": {
    borderLeftColor: "var(--accent)",
  },
  ".cm-selectionBackground, &.cm-focused .cm-selectionBackground": {
    backgroundColor: "rgba(79,227,161,0.24)",
  },
  ".cm-matchingBracket": {
    backgroundColor: "rgba(79,227,161,0.16)",
    outline: "1px solid var(--accent)",
  },
  ".cm-tooltip": {
    backgroundColor: "var(--bg-panel)",
    color: "var(--text)",
    border: "1px solid var(--border)",
    fontFamily: "var(--mono)",
  },
}, { dark: true });

export function WorkbenchCodeEditor({
  value,
  readOnly = false,
  onChange,
}: {
  value: string;
  readOnly?: boolean;
  onChange: (value: string) => void;
}) {
  const extensions = useMemo(() => [javascript({ jsx: true, typescript: false }), oneDark, workbenchTheme], []);

  return (
    <CodeMirror
      value={value}
      height="100%"
      basicSetup={{
        autocompletion: true,
        bracketMatching: true,
        closeBrackets: true,
        foldGutter: true,
        highlightActiveLine: true,
        highlightActiveLineGutter: true,
        lineNumbers: true,
      }}
      extensions={extensions}
      readOnly={readOnly}
      editable={!readOnly}
      onChange={onChange}
    />
  );
}
