import assert from "node:assert/strict";
import { formatMetric, parseJsonResult, statusTone } from "./resultGuards";

assert.equal(statusTone("valid"), "ok");
assert.equal(statusTone("pending"), "running");
assert.equal(statusTone("invalid"), "error");
assert.equal(statusTone(undefined), "idle");

assert.equal(formatMetric(undefined), "—");
assert.equal(formatMetric("42ms"), "42ms");
assert.equal(formatMetric(1234.567), "1,234.57");

assert.deepEqual(parseJsonResult('{"speedup":1.5}'), { speedup: 1.5 });
assert.equal(parseJsonResult("plain"), "plain");

console.log("resultGuards tests passed");
