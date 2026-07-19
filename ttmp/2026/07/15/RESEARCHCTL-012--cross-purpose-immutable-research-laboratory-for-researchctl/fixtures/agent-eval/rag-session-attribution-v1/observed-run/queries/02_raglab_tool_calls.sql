-- Find tool calls in session 019f4805 that touch pkg/raglab / experimentspec / experimentrun / immutableretrieval.
-- Codex tool calls classify as exec/OTHER, so we search raw arguments_json and command.
SELECT
  tc.emitting_turn_index AS turn,
  tc.tool_name,
  tc.operation_type,
  substr(coalesce(tc.command, ''), 1, 90)  AS command,
  substr(coalesce(tc.file_path, ''), 1, 90) AS file_path,
  substr(coalesce(tc.arguments_json, ''), 1, 120) AS args_snip,
  tc.success,
  t.timestamp
FROM tool_calls tc
JOIN turns t ON t.session_id = tc.session_id AND t.turn_index = tc.emitting_turn_index
WHERE tc.session_id = '019f4805-c991-70b3-ae0d-855c389d79d7'
  AND (
    tc.arguments_json LIKE '%raglab%'
    OR tc.arguments_json LIKE '%experimentspec%'
    OR tc.arguments_json LIKE '%experimentrun%'
    OR tc.arguments_json LIKE '%immutableretrieval%'
    OR tc.command LIKE '%raglab%'
    OR tc.command LIKE '%experimentspec%'
    OR tc.command LIKE '%experimentrun%'
    OR tc.command LIKE '%immutableretrieval%'
  )
ORDER BY tc.emitting_turn_index
LIMIT 200;
