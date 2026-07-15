#!/usr/bin/env python3
from __future__ import annotations

import hashlib
import json
import pathlib
import subprocess
import sys
import tempfile
from typing import Any

from jsonschema import Draft202012Validator, FormatChecker
from referencing import Registry, Resource

SCRIPT_DIR = pathlib.Path(__file__).resolve().parent
TICKET_DIR = SCRIPT_DIR.parent
FIXTURE_DIR = TICKET_DIR / "fixtures" / "lab-contracts" / "v1"
JCS = SCRIPT_DIR / "01-jcs.mjs"


def load(name: str) -> Any:
    return json.loads((FIXTURE_DIR / name).read_text())


def sha256_file(path: pathlib.Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return "sha256:" + digest.hexdigest()


def node(command: str, path: pathlib.Path) -> str:
    return subprocess.check_output(["node", str(JCS), command, str(path)], text=True).strip()


def validate_schema(instance: Any, schema: Any, registry: Registry | None = None) -> None:
    validator = Draft202012Validator(schema, registry=registry or Registry(), format_checker=FormatChecker())
    errors = sorted(validator.iter_errors(instance), key=lambda error: list(error.absolute_path))
    if errors:
        rendered = "\n".join(f"{list(error.absolute_path)}: {error.message}" for error in errors)
        raise AssertionError(rendered)


def assert_metric_kind(metric: dict[str, Any]) -> None:
    value = metric["value"]
    actual = (
        "null" if value is None else
        "boolean" if isinstance(value, bool) else
        "number" if isinstance(value, (int, float)) else
        "string" if isinstance(value, str) else
        "array" if isinstance(value, list) else
        "object" if isinstance(value, dict) else
        "unknown"
    )
    assert actual == metric["valueKind"], (metric["name"], metric["valueKind"], actual)


def main() -> None:
    execution_schema = load("execution-spec.schema.json")
    run_schema = load("run-export.schema.json")
    execution = load("execution-spec.codesign.json")
    run_export = load("run-export.codesign.json")
    expected = load("expected-identities.json")

    registry = Registry().with_resource(execution_schema["$id"], Resource.from_contents(execution_schema))
    validate_schema(execution, execution_schema)
    validate_schema(run_export, run_schema, registry)

    identity = json.loads(node("identity", FIXTURE_DIR / expected["executionSpecification"]["file"]))
    assert identity["id"] == expected["executionSpecification"]["id"]
    assert run_export["specification"]["id"] == identity["id"]
    assert run_export["specification"]["canonicalIdentity"] == execution
    assert node("digest", FIXTURE_DIR / expected["runExport"]["file"]) == expected["runExport"]["digest"]
    assert node("digest", FIXTURE_DIR / expected["directoryTree"]["file"]) == expected["directoryTree"]["digest"]

    vector_doc = load("canonicalization-vectors.json")
    vectors = vector_doc["vectors"]
    for vector in vectors:
        with tempfile.NamedTemporaryFile("w", suffix=".json") as handle:
            json.dump(vector["input"], handle, ensure_ascii=False, separators=(",", ":"))
            handle.flush()
            actual = node("canonical", pathlib.Path(handle.name))
        assert actual == vector["canonical"], (vector["name"], actual, vector["canonical"])
    for vector in vector_doc["rejectionVectors"]:
        with tempfile.NamedTemporaryFile("w", suffix=".json") as handle:
            handle.write(vector["rawJson"])
            handle.flush()
            result = subprocess.run(["node", str(JCS), "canonical", handle.name], text=True, capture_output=True)
        assert result.returncode != 0, vector["name"]
        assert vector["errorContains"] in result.stderr, (vector["name"], result.stderr)

    attempts = run_export["attempts"]
    assert [attempt["index"] for attempt in attempts] == list(range(1, len(attempts) + 1))
    attempt_ids = {attempt["id"] for attempt in attempts}
    assert len(attempt_ids) == len(attempts)
    for attempt in attempts:
        assert [event["sequence"] for event in attempt["events"]] == list(range(1, len(attempt["events"]) + 1))
        for metric in attempt["metrics"]:
            assert_metric_kind(metric)
        if attempt["terminalSummary"]["status"] == "succeeded":
            assert all(artifact["verification"]["status"] == "verified" for artifact in attempt["artifacts"])
        for artifact in attempt["artifacts"]:
            path = FIXTURE_DIR / artifact["uri"]
            assert path.is_file(), path
            assert path.stat().st_size == artifact["sizeBytes"], path
            assert sha256_file(path) == artifact["digest"], path
    selected = run_export["runSummary"]["selectedAttemptId"]
    assert selected in attempt_ids
    selected_attempt = next(attempt for attempt in attempts if attempt["id"] == selected)
    assert selected_attempt["terminalSummary"]["status"] == run_export["runSummary"]["status"]

    tree = load("tree-manifest.example.json")
    assert tree["schemaVersion"] == "researchctl-artifact-tree/v1"
    assert [entry["path"] for entry in tree["entries"]] == sorted(entry["path"] for entry in tree["entries"])
    for entry in tree["entries"]:
        assert entry["kind"] == "file"
        path = FIXTURE_DIR / "artifacts" / "report" / entry["path"]
        assert path.is_file() and not path.is_symlink(), path
        assert path.stat().st_size == entry["sizeBytes"]
        assert sha256_file(path) == entry["digest"]

    for name in ["codesign-characterization.json", "rag-characterization.json"]:
        characterization = load(name)
        assert characterization["compatibilityRequired"] is False
        assert characterization["retainAsTargetRequirements"]
        assert characterization["discardAsPrototypeDetails"]

    runner_policy = load("runner-policy.example.json")
    policy = runner_policy["runners"]["agent-eval"]
    assert pathlib.PurePosixPath(policy["artifactRoot"]).is_absolute() is False
    assert not set(policy["secretEnvironment"]) & set(policy["allowedEnvironment"])
    assert policy["maxFrameBytes"] == 8 * 1024 * 1024
    assert policy["maxStderrBytes"] == 10 * 1024 * 1024

    sqlite_policy = load("sqlite-policy.json")
    assert sqlite_policy["readWritePragmas"]["foreign_keys"] == "ON"
    assert sqlite_policy["readOnly"]["openMode"] == "ro"
    assert all(sqlite_policy["readOnly"][key] is False for key in [
        "mayCreateDatabase", "mayCreateParentDirectory", "mayRunMigrations", "mayCreateWalOrJournal"
    ])

    frames = [json.loads(line) for line in (FIXTURE_DIR / "protocol-frames.ndjson").read_text().splitlines() if line]
    assert frames[0]["type"] == "handshake" and frames[0]["protocol_version"] == "v2"
    assert "lab.run.v1" in frames[0]["capabilities"]["ops"]
    assert frames[1]["type"] == "request" and frames[1]["op"] == "lab.run.v1"
    assert frames[2]["type"] == "response" and frames[2]["ok"] is True
    stream_id = frames[2]["output"]["stream_id"]
    assert all(frame["stream_id"] == stream_id for frame in frames[3:])
    assert frames[-1]["event"] == "end" and frames[-1]["ok"] is True

    print("OK: Phase 0 contracts validated")
    print(f"OK: execution identity {identity['id']}")
    print(f"OK: run export digest {expected['runExport']['digest']}")
    print(f"OK: {len(attempts)} attempts, {sum(len(a['metrics']) for a in attempts)} metrics, {len(vectors)} canonicalization vectors, {len(vector_doc['rejectionVectors'])} rejection vectors")


if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        print(f"FAIL: {error}", file=sys.stderr)
        raise
