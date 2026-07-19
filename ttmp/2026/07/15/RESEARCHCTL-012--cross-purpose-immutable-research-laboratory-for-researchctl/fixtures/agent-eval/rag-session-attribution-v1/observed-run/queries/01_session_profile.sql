-- Per-session activity profile for the 2 distinct Codex sessions.
-- Goal: distinguish implementer (many create/modify/execute) from reviewer/discusser.
SELECT
  session_id,
  substr(title, 1, 55)        AS title,
  model,
  working_directory,
  git_branch,
  started_at,
  ended_at,
  turn_count,
  tool_call_count,
  read_count,
  modify_count,
  create_count,
  execute_count
FROM sessions
ORDER BY started_at;
