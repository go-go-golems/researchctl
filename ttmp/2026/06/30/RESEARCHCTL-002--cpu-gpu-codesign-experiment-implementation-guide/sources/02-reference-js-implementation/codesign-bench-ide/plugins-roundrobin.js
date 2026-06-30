function roundRobinPolicyPlugin() {
  return {
    name: 'round-robin-policy',
    register: function (registry) {
      registry.policy('round_robin', function (spec) {
        var cursor = 0; // closure state, persists across choose() calls for this run

        return {
          id: spec.id,
          choose: function (task, candidates) {
            if (candidates.length === 0) throw new Error('round_robin: no candidates for ' + task.id);
            var chosen = candidates[cursor % candidates.length];
            cursor += 1;
            var scores = {};
            candidates.forEach(function (d) { scores[d.id] = d.id === chosen.id ? 0 : 1; });
            return {
              taskId: task.id,
              chosenDeviceId: chosen.id,
              candidateScores: scores,
              reason: 'round robin, cursor=' + (cursor - 1)
            };
          }
        };
      });
    }
  };
}
