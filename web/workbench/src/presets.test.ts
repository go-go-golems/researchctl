import { firstPresetForTab, presetsForTab, workbenchPresets, type WorkbenchTab } from "./presets";

function assert(condition: unknown, message: string): asserts condition {
  if (!condition) {
    throw new Error(message);
  }
}

const tabs: WorkbenchTab[] = ["project", "repl", "manifest", "streams"];

const ids = new Set<string>();
for (const preset of workbenchPresets) {
  assert(!ids.has(preset.id), `duplicate preset id ${preset.id}`);
  ids.add(preset.id);
  assert(preset.label.trim().length > 0, `preset ${preset.id} is missing a label`);
  assert(preset.description.trim().length > 0, `preset ${preset.id} is missing a description`);
  assert(preset.source.trim().length > 0, `preset ${preset.id} is missing source`);
}

for (const tab of tabs) {
  const presets = presetsForTab(tab);
  assert(presets.length > 0, `tab ${tab} has no presets`);
  assert(firstPresetForTab(tab).tab === tab, `first preset for ${tab} belongs to a different tab`);
}

assert(presetsForTab("project").length >= 3, "expected multiple project presets");
assert(presetsForTab("repl").length >= 3, "expected multiple REPL presets");
assert(presetsForTab("manifest").some((preset) => preset.source.includes('"schemaVersion"')), "manifest presets should show schemaVersion");
assert(presetsForTab("streams").some((preset) => preset.source.includes('"eventType"')), "stream presets should show eventType lines");

console.log("preset catalog tests passed");
