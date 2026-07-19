#!/usr/bin/env python3
"""devctl plugin for the researchctl workbench.

Stdout is reserved for devctl NDJSON protocol frames. Human/debug output must go
through stderr only.
"""
from __future__ import annotations

import json
import os
import shutil
import socket
import sys
from pathlib import Path
from typing import Any


PLUGIN_NAME = "researchctl-workbench"
BACKEND_ADDR = os.environ.get("RESEARCHCTL_BACKEND_ADDR", "127.0.0.1:8080")
FRONTEND_HOST = os.environ.get("RESEARCHCTL_FRONTEND_HOST", "127.0.0.1")
FRONTEND_PORT = int(os.environ.get("RESEARCHCTL_FRONTEND_PORT", "5173"))
WORKSPACE = os.environ.get("RESEARCHCTL_WORKSPACE", "var/devctl/workbench")
ARTIFACTS = os.environ.get("RESEARCHCTL_ARTIFACTS", "")
SESSION_DB = os.environ.get("RESEARCHCTL_SESSION_DB", "")


def emit(obj: dict[str, Any]) -> None:
    sys.stdout.write(json.dumps(obj, separators=(",", ":")) + "\n")
    sys.stdout.flush()


def log(message: str) -> None:
    print(message, file=sys.stderr, flush=True)


def response(request_id: str, output: dict[str, Any]) -> dict[str, Any]:
    return {"type": "response", "request_id": request_id, "ok": True, "output": output}


def error_response(request_id: str, code: str, message: str) -> dict[str, Any]:
    return {
        "type": "response",
        "request_id": request_id,
        "ok": False,
        "error": {"code": code, "message": message},
    }


def repo_root(ctx: dict[str, Any]) -> Path:
    return Path(ctx.get("repo_root") or os.getcwd()).resolve()


def backend_url() -> str:
    return f"http://{BACKEND_ADDR}"


def frontend_url() -> str:
    return f"http://{FRONTEND_HOST}:{FRONTEND_PORT}"


def split_host_port(address: str) -> tuple[str, int] | None:
    try:
        host, port_s = address.rsplit(":", 1)
        return host, int(port_s)
    except ValueError:
        return None


def port_is_open(host: str, port: int) -> bool:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.settimeout(0.15)
        return sock.connect_ex((host, port)) == 0


def config_mutate(request_id: str) -> dict[str, Any]:
    backend_host_port = split_host_port(BACKEND_ADDR)
    backend_port = backend_host_port[1] if backend_host_port else 8080
    return response(
        request_id,
        {
            "config_patch": {
                "set": {
                    "env.RESEARCHCTL_BACKEND_ADDR": BACKEND_ADDR,
                    "env.RESEARCHCTL_FRONTEND_HOST": FRONTEND_HOST,
                    "env.RESEARCHCTL_FRONTEND_PORT": str(FRONTEND_PORT),
                    "env.RESEARCHCTL_WORKSPACE": WORKSPACE,
                    "services.backend.addr": BACKEND_ADDR,
                    "services.backend.port": backend_port,
                    "services.backend.url": backend_url(),
                    "services.backend.health": f"{backend_url()}/api/workbench/health",
                    "services.frontend.host": FRONTEND_HOST,
                    "services.frontend.port": FRONTEND_PORT,
                    "services.frontend.url": frontend_url(),
                    "paths.workspace": WORKSPACE,
                    "paths.gowork": "var/devctl/gowork/go.work",
                },
                "unset": [],
            }
        },
    )


def validate_run(request_id: str, ctx: dict[str, Any]) -> dict[str, Any]:
    root = repo_root(ctx)
    errors: list[dict[str, str]] = []
    warnings: list[dict[str, str]] = []

    required_files = [
        "go.mod",
        "cmd/researchctl/main.go",
        "cmd/researchctl/cmds/serve.go",
        "web/workbench/package.json",
        "web/workbench/vite.config.ts",
        "pnpm-lock.yaml",
    ]
    for rel in required_files:
        if not (root / rel).exists():
            errors.append({"code": "E_MISSING_FILE", "message": f"missing required file: {rel}"})

    for tool in ["go", "pnpm", "python3"]:
        if shutil.which(tool) is None:
            errors.append({"code": "E_MISSING_TOOL", "message": f"missing required tool: {tool}"})

    if not (root / "web/workbench/node_modules").exists():
        errors.append({
            "code": "E_FRONTEND_DEPS",
            "message": "web/workbench/node_modules is missing; run `pnpm install` before `devctl up`.",
        })

    local_goja = (root.parent / "go-go-goja" / "go.mod").exists()
    if local_goja:
        warnings.append({
            "code": "W_LOCAL_GOJA",
            "message": "using sibling ../go-go-goja through an isolated var/devctl/gowork/go.work file.",
        })
    else:
        warnings.append({
            "code": "W_MODULE_GOJA",
            "message": "sibling ../go-go-goja not found; backend will run with GOWORK=off and go.mod dependencies.",
        })

    backend_host_port = split_host_port(BACKEND_ADDR)
    if backend_host_port is None:
        errors.append({"code": "E_BAD_BACKEND_ADDR", "message": f"invalid RESEARCHCTL_BACKEND_ADDR: {BACKEND_ADDR}"})
    elif port_is_open(*backend_host_port):
        warnings.append({
            "code": "W_PORT_IN_USE",
            "message": f"backend port {BACKEND_ADDR} is already accepting TCP connections; use `devctl up --force` only for devctl-managed state or stop the external process first.",
        })

    if port_is_open(FRONTEND_HOST, FRONTEND_PORT):
        warnings.append({
            "code": "W_PORT_IN_USE",
            "message": f"frontend port {FRONTEND_HOST}:{FRONTEND_PORT} is already accepting TCP connections; stop the external Vite process first if `devctl up` fails.",
        })

    return response(request_id, {"valid": len(errors) == 0, "errors": errors, "warnings": warnings})


def launch_plan(request_id: str, ctx: dict[str, Any]) -> dict[str, Any]:
    root = repo_root(ctx)
    workspace = WORKSPACE
    artifacts = ARTIFACTS or f"{workspace}/artifacts"
    session_db = SESSION_DB or f"{workspace}/.researchctl/workbench.sqlite"

    backend_shell = " ".join(
        [
            "set -euo pipefail;",
            "REPO=\"$(pwd)\";",
            "mkdir -p var/devctl/workbench var/devctl/gowork;",
            "WORKFILE=\"$REPO/var/devctl/gowork/go.work\";",
            "rm -f \"$WORKFILE\";",
            "if [ -f \"$REPO/../go-go-goja/go.mod\" ]; then",
            "GOJA=\"$(cd \"$REPO/../go-go-goja\" && pwd)\";",
            "(cd \"$REPO/var/devctl/gowork\" && GOWORK=off go work init \"$REPO\" \"$GOJA\");",
            "export GOWORK=\"$WORKFILE\";",
            "else export GOWORK=off; fi;",
            "exec go run ./cmd/researchctl serve",
            "--addr \"$RESEARCHCTL_BACKEND_ADDR\"",
            "--workspace \"$RESEARCHCTL_WORKSPACE\"",
            "--artifacts \"$RESEARCHCTL_ARTIFACTS\"",
            "--session-db \"$RESEARCHCTL_SESSION_DB\"",
        ]
    )

    frontend_shell = " ".join(
        [
            "set -euo pipefail;",
            "exec pnpm --dir web/workbench exec vite",
            "--host \"$RESEARCHCTL_FRONTEND_HOST\"",
            "--port \"$RESEARCHCTL_FRONTEND_PORT\"",
            "--strictPort",
        ]
    )

    return response(
        request_id,
        {
            "services": [
                {
                    "name": "backend",
                    "cwd": str(root),
                    "command": ["bash", "--noprofile", "--norc", "-lc", backend_shell],
                    "env": {
                        "RESEARCHCTL_BACKEND_ADDR": BACKEND_ADDR,
                        "RESEARCHCTL_WORKSPACE": workspace,
                        "RESEARCHCTL_ARTIFACTS": artifacts,
                        "RESEARCHCTL_SESSION_DB": session_db,
                    },
                    "health": {
                        "type": "http",
                        "url": f"{backend_url()}/api/workbench/health",
                        "timeout_ms": 60000,
                    },
                },
                {
                    "name": "frontend",
                    "cwd": str(root),
                    "command": ["bash", "--noprofile", "--norc", "-lc", frontend_shell],
                    "env": {
                        "RESEARCHCTL_FRONTEND_HOST": FRONTEND_HOST,
                        "RESEARCHCTL_FRONTEND_PORT": str(FRONTEND_PORT),
                    },
                    "health": {
                        "type": "http",
                        "url": frontend_url(),
                        "timeout_ms": 30000,
                    },
                },
            ]
        },
    )


def handle_request(req: dict[str, Any]) -> dict[str, Any]:
    request_id = str(req.get("request_id", ""))
    op = str(req.get("op", ""))
    ctx = req.get("ctx") if isinstance(req.get("ctx"), dict) else {}

    if op == "config.mutate":
        return config_mutate(request_id)
    if op == "validate.run":
        return validate_run(request_id, ctx)
    if op == "launch.plan":
        return launch_plan(request_id, ctx)
    return error_response(request_id, "E_UNSUPPORTED", f"unsupported op: {op}")


def main() -> int:
    emit(
        {
            "type": "handshake",
            "protocol_version": "v2",
            "plugin_name": PLUGIN_NAME,
            "capabilities": {"ops": ["config.mutate", "validate.run", "launch.plan"]},
            "declares": {"side_effects": "process", "idempotent": True},
        }
    )

    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        try:
            req = json.loads(line)
            emit(handle_request(req))
        except Exception as exc:  # noqa: BLE001 - protocol boundary must not crash.
            log(f"plugin error: {exc}")
            request_id = ""
            try:
                if isinstance(req, dict):  # type: ignore[name-defined]
                    request_id = str(req.get("request_id", ""))  # type: ignore[name-defined]
            except Exception:
                request_id = ""
            emit(error_response(request_id, "E_PLUGIN", str(exc)))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
