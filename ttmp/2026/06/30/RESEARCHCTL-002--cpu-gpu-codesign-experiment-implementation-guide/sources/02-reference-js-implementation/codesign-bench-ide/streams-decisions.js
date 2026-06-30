display(
  lastResult.events
    .filter(function (e) { return e.eventType === 'scheduler_decision'; })
    .slice(0, 20)
    .map(function (e) {
      return {
        taskId: e.taskId,
        tsNs: e.tsNs,
        chosenDevice: e.metadata.chosenDevice,
        reason: e.metadata.reason
      };
    })
);
