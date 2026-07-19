SELECT turn_index, timestamp, role, source,
       substr(coalesce(content,''),1,400) AS content
FROM turns
WHERE role IN ('user','assistant')
ORDER BY turn_index;
