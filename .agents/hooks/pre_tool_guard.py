#!/usr/bin/env python3
"""Antigravity PreToolUse safety guard for what-sdk-go.

Enforces hard AGENTS.md boundaries deterministically on file write/edit calls:
  1. Never auto-allow writes outside the active workspace or artifact directory.
  2. Deny hand-editing generated files (*/mocks/* or '// Code generated ... DO NOT EDIT.').
  3. Deny introducing '// #nosec' suppressions in Go files.
  4. Require '// Copyright (c) 2026 WhatLabs' + blank line on new non-generated Go files.
  5. Prompt before modifying the root LICENSE file.
"""

from __future__ import annotations

import json
import os
import re
import sys

COPYRIGHT_PREFIX = "// Copyright (c) 2026 WhatLabs\n\n"
GENERATED_RE = re.compile(r"^// Code generated .*DO NOT EDIT\.")
NOSEC_RE = re.compile(r"(?://|/\*)\s*#nosec\b", re.IGNORECASE)
FORBIDDEN_NOLINT_RE = re.compile(
    r"//\s*nolint(?:"
    r"(?![a-zA-Z0-9_:-])"
    r"|:[a-zA-Z0-9_,-]*\b(?:all|gosec)\b"
    r"|:[a-zA-Z0-9_,-]+\s*(?://\s*)?$"
    r")",
    re.MULTILINE,
)
FULL_WRITE_TOOLS = {"write_file", "write_to_file"}


def emit(decision: str, reason: str = "") -> None:
    out = {"decision": decision}
    if reason:
        out["reason"] = reason
    sys.stdout.write(json.dumps(out) + "\n")


def resolve_path(raw_path: str, cwd: str) -> str:
    expanded = os.path.expanduser(raw_path)
    if not os.path.isabs(expanded) and cwd:
        expanded = os.path.join(cwd, expanded)
    # Resolve existing ancestor symlinks while preserving non-existent tail components.
    tail = []
    cur = os.path.normpath(expanded)
    while not os.path.exists(cur):
        parent, name = os.path.split(cur)
        if parent == cur:
            break
        tail.append(name)
        cur = parent
    resolved = os.path.realpath(cur)
    for part in reversed(tail):
        resolved = os.path.join(resolved, part)
    return os.path.normpath(resolved)


def is_within(path: str, roots: list[str]) -> bool:
    for root in roots:
        if not root:
            continue
        real_root = os.path.realpath(root)
        try:
            if os.path.commonpath([path, real_root]) == real_root:
                return True
        except ValueError:
            continue
    return False


def collect_written_texts(args: dict) -> list[str]:
    texts = []
    for key in ("Content", "CodeContent", "Replacement", "ReplacementContent"):
        val = args.get(key)
        if isinstance(val, str):
            texts.append(val)
    chunks = args.get("ReplacementChunks")
    if isinstance(chunks, list):
        for chunk in chunks:
            if isinstance(chunk, dict) and isinstance(chunk.get("ReplacementContent"), str):
                texts.append(chunk["ReplacementContent"])
    return texts


def is_generated_file(path: str, workspaces: list[str]) -> bool:
    # Check relative path segments for a mocks/ directory.
    for ws in workspaces:
        if not ws:
            continue
        real_ws = os.path.realpath(ws)
        try:
            if os.path.commonpath([path, real_ws]) == real_ws:
                rel_parts = os.path.relpath(path, real_ws).split(os.sep)
                if "mocks" in rel_parts[:-1]:
                    return True
        except ValueError:
            continue

    if os.path.isfile(path):
        try:
            with open(path, encoding="utf-8", errors="ignore") as f:
                first_line = f.readline().strip()
            if GENERATED_RE.match(first_line):
                return True
        except OSError:
            pass
    return False


def main() -> None:
    try:
        payload = json.load(sys.stdin)
    except Exception:
        emit("ask", "Hook could not parse PreToolUse payload.")
        return

    tool_call = payload.get("toolCall") or {}
    tool_name = tool_call.get("name", "")
    args = tool_call.get("args") or {}
    raw_path = args.get("Path") or args.get("TargetFile") or ""
    if not raw_path:
        emit("ask", "Target file path is missing from tool arguments.")
        return

    cwd = payload.get("cwd") or ""
    workspaces = payload.get("workspacePaths") or ([cwd] if cwd else [])
    artifact_dir = payload.get("artifactDirectoryPath") or ""
    abs_path = resolve_path(raw_path, cwd)

    allowed_roots = list(workspaces) + ([artifact_dir] if artifact_dir else [])
    if allowed_roots and not is_within(abs_path, allowed_roots):
        emit("ask", f"Target path '{raw_path}' is outside the active workspace.")
        return

    # Always require confirmation before modifying root LICENSE, and deny hand-editing go.sum
    # or writing into legacy .agent/ or .agents/workflows/ paths.
    for ws in workspaces:
        if not ws:
            continue
        real_ws = os.path.realpath(ws)
        if abs_path == os.path.normpath(os.path.join(real_ws, "LICENSE")):
            emit("ask", "Modifying LICENSE requires explicit confirmation to preserve upstream attribution.")
            return
        if abs_path == os.path.normpath(os.path.join(real_ws, "go.sum")):
            emit("deny", "Never hand-edit go.sum — update checksums only via 'go mod tidy' or 'go get'.")
            return
        try:
            if os.path.commonpath([abs_path, real_ws]) == real_ws:
                rel_parts = os.path.relpath(abs_path, real_ws).split(os.sep)
                if rel_parts and rel_parts[0] == ".agent":
                    emit("deny", "Use '.agents/' (plural), not legacy '.agent/'.")
                    return
                if len(rel_parts) >= 2 and rel_parts[0] == ".agents" and rel_parts[1] == "workflows":
                    emit(
                        "deny",
                        "Legacy '.agents/workflows/*.md' files are deprecated — author skills under '.agents/skills/<name>/SKILL.md' instead.",
                    )
                    return
        except ValueError:
            continue

    # Block hand-editing generated files (e.g., */mocks/* or // Code generated ... DO NOT EDIT.).
    if is_generated_file(abs_path, workspaces):
        emit(
            "deny",
            "Never hand-edit generated files (*/mocks/* or '// Code generated ... DO NOT EDIT.'). "
            "Regenerate via 'go generate ./...' or 'make generate'.",
        )
        return

    # Enforce Go-specific rules on .go files inside workspace.
    if abs_path.endswith(".go") and is_within(abs_path, workspaces):
        texts = collect_written_texts(args)
        for text in texts:
            if NOSEC_RE.search(text):
                emit(
                    "deny",
                    "Per AGENTS.md, '// #nosec' suppressions are forbidden in what-sdk-go. "
                    "Fix the underlying security, casting, or unsafe issue cleanly instead.",
                )
                return
            if FORBIDDEN_NOLINT_RE.search(text):
                emit(
                    "deny",
                    "Per AGENTS.md, '//nolint' must name a specific non-gosec linter (never 'all' or 'gosec') "
                    "with an inline justification (e.g., '//nolint:<linter> // <reason>').",
                )
                return

        is_full_write = tool_name in FULL_WRITE_TOOLS and not args.get("Append", False)
        if is_full_write:
            content = args.get("Content") or args.get("CodeContent") or ""
            normalized = content.replace("\r\n", "\n")
            if normalized and not normalized.startswith(COPYRIGHT_PREFIX):
                emit(
                    "deny",
                    "Per AGENTS.md, every non-generated .go file must start with "
                    "'// Copyright (c) 2026 WhatLabs' followed by a blank line.",
                )
                return

    emit("allow")


if __name__ == "__main__":
    main()
