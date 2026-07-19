SELECT tool_name, operation_type, success, COUNT(*) AS calls
FROM tool_calls
GROUP BY tool_name, operation_type, success
ORDER BY calls DESC, tool_name;
