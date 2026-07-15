#!/usr/bin/env node
import crypto from "node:crypto";
import fs from "node:fs";

function assertNFC(value, path = "$") {
  if (typeof value === "string") {
    for (const character of value) {
      const codePoint = character.codePointAt(0);
      if (codePoint >= 0xD800 && codePoint <= 0xDFFF) throw new Error(`${path}: string contains an unpaired surrogate`);
    }
    if (value.normalize("NFC") !== value) throw new Error(`${path}: string is not NFC-normalized`);
    return;
  }
  if (Array.isArray(value)) {
    value.forEach((entry, index) => assertNFC(entry, `${path}[${index}]`));
    return;
  }
  if (value && typeof value === "object") {
    for (const [key, entry] of Object.entries(value)) {
      if (key.normalize("NFC") !== key) throw new Error(`${path}: key ${JSON.stringify(key)} is not NFC-normalized`);
      assertNFC(entry, `${path}.${key}`);
    }
  }
}

export function canonicalize(value) {
  assertNFC(value);
  if (value === null || typeof value === "boolean" || typeof value === "string") return JSON.stringify(value);
  if (typeof value === "number") {
    if (!Number.isFinite(value)) throw new Error("non-finite JSON number");
    if (Number.isInteger(value) && !Number.isSafeInteger(value)) throw new Error("integer outside interoperable IEEE-754 range; encode it as a decimal string");
    return JSON.stringify(value);
  }
  if (Array.isArray(value)) return `[${value.map(canonicalize).join(",")}]`;
  if (value && typeof value === "object") {
    return `{${Object.keys(value).sort().map(key => `${JSON.stringify(key)}:${canonicalize(value[key])}`).join(",")}}`;
  }
  throw new Error(`unsupported JSON value type ${typeof value}`);
}

export function executionIdentity(value) {
  const canonical = canonicalize(value);
  const digest = crypto.createHash("sha256")
    .update("researchctl-execution-identity/v1", "utf8")
    .update(Buffer.from([0]))
    .update(canonical, "utf8")
    .digest("hex");
  return {canonical, id: `sha256:${digest}`};
}

export function contentDigest(value) {
  return `sha256:${crypto.createHash("sha256").update(canonicalize(value), "utf8").digest("hex")}`;
}

if (import.meta.url === `file://${process.argv[1]}`) {
  const [command, path] = process.argv.slice(2);
  if (!command || !path) {
    console.error("usage: 01-jcs.mjs <canonical|identity|digest> <json-file>");
    process.exit(2);
  }
  const value = JSON.parse(fs.readFileSync(path, "utf8"));
  if (command === "canonical") process.stdout.write(canonicalize(value) + "\n");
  else if (command === "identity") process.stdout.write(JSON.stringify(executionIdentity(value)) + "\n");
  else if (command === "digest") process.stdout.write(contentDigest(value) + "\n");
  else throw new Error(`unknown command ${command}`);
}
