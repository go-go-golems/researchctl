WITH exec_calls AS (
  SELECT
    session_id,
    emitting_turn_index AS turn_index,
    tool_call_id,
    tool_name,
    success AS transport_success,
    exit_code AS normalized_exit_code,
    coalesce(nullif(command, ''),
             json_extract(arguments_json, '$.command'),
             json_extract(arguments_json, '$.cmd'),
             json_extract(arguments_json, '$.input'),
             arguments_json) AS command_text,
    result,
    error
  FROM tool_calls
  WHERE tool_name IN ('bash', 'exec', 'exec_command', 'shell')
)
SELECT session_id, turn_index, tool_name, transport_success,
       normalized_exit_code, substr(command_text, 1, 240) AS command_text
FROM exec_calls
WHERE command_text LIKE '%git commit%'
ORDER BY session_id, turn_index
LIMIT 25;
