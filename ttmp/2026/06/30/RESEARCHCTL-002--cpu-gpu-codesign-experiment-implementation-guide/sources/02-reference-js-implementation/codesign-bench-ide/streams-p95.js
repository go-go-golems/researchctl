display(
  new EventStream(lastResult.events)
    .ofType('request_completed')
    .percentile(function (e) { return Number(e.metadata && e.metadata.latencyNs || 0); }, 95)
);
