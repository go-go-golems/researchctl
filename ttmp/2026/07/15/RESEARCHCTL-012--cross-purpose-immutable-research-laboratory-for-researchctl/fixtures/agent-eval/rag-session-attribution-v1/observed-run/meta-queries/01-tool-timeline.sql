SELECT position_in_session, emitting_turn_index AS turn, timestamp, tool_name,
       success, substr(coalesce(command,''),1,180) AS command,
       substr(coalesce(file_path,''),1,120) AS file_path,
       substr(coalesce(error,''),1,160) AS error
FROM tool_calls
ORDER BY position_in_session;
