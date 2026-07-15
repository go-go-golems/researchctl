-- Extract git commit / add operations and their surrounding turn timestamps from session 019f4805.
-- Goal: tie specific commit hashes / messages to this session's activity window.
SELECT
  tc.emitting_turn_index AS turn,
  t.timestamp,
  substr(tc.arguments_json, 1, 300) AS args_snip
FROM tool_calls tc
JOIN turns t ON t.session_id = tc.session_id AND t.turn_index = tc.emitting_turn_index
WHERE tc.session_id = '019f4805-c991-70b3-ae0d-855c389d79d7'
  AND (tc.arguments_json LIKE '%git commit%'
       OR tc.arguments_json LIKE '%git add%'
       OR tc.arguments_json LIKE '%git diff%')
ORDER BY tc.emitting_turn_index
LIMIT 100;
