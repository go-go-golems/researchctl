-- Git commit operations whose workdir targets the rag-eval-ttc repo, with timestamp + commit message snippet.
-- Goal: tie this session's commits to the observed rag-eval-ttc git history.
SELECT
  tc.emitting_turn_index AS turn,
  t.timestamp,
  substr(tc.arguments_json, 1, 320) AS args
FROM tool_calls tc
JOIN turns t ON t.session_id = tc.session_id AND t.turn_index = tc.emitting_turn_index
WHERE tc.session_id = '019f4805-c991-70b3-ae0d-855c389d79d7'
  AND tc.arguments_json LIKE '%git commit%'
  AND tc.arguments_json LIKE '%rag-eval-ttc%'
ORDER BY tc.emitting_turn_index;
