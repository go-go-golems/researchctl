SELECT position_in_session, emitting_turn_index AS turn, timestamp, tool_name,
       substr(coalesce(command,''),1,240) AS command,
       substr(coalesce(error,''),1,300) AS error,
       exit_code
FROM tool_calls
WHERE success = 0
ORDER BY position_in_session;
