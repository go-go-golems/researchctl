display(
  new EventStream(lastResult.events)
    .ofType('task_completed')
    .groupBy(function (e) { return e.deviceId || 'unknown'; })
    .count()
);
