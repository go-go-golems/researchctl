-- List user turns in session 019f4805 to capture the task prompts driving the lab work.
SELECT
  turn_index,
  timestamp,
  substr(coalesce(content, ''), 1, 220) AS snippet
FROM turns
WHERE session_id = '019f4805-c991-70b3-ae0d-855c389d79d7'
  AND role = 'user'
ORDER BY turn_index
LIMIT 60;
