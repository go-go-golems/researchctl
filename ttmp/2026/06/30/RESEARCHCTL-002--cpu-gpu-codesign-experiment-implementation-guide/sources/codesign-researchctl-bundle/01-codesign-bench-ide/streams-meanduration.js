// Runs against `lastResult` -- the most recent RunResult produced by the Script tab.
display(
  new EventStream(lastResult.events)
    .ofType('task_completed')
    .groupBy(function (e) { return e.deviceId || 'unknown'; })
    .mean(function (e) { return Number(e.metadata && e.metadata.durationNs || 0); })
);
