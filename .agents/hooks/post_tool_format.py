#!/usr/bin/env python3
"""Antigravity PostToolUse formatter for what-sdk-go.

Runs `gofmt -s -w` on modified non-generated Go files inside the workspace so
formatting stays clean immediately after edits without stripping in-progress
imports. Always outputs `{}` and exits 0 so it never disrupts the agent loop.
"""

from __future__ import annotations

import json
import os
import re
import shutil
import subprocess
import sys

GENERATED_RE = re.compile(r"^// Code generated .*DO NOT EDIT\.")


def resolve_path(raw_path: str, cwd: str) -> str:
    expanded = os.path.expanduser(raw_path)
    if not os.path.isabs(expanded) and cwd:
        expanded = os.path.join(cwd, expanded)
    return os.path.realpath(expanded)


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


def is_generated_or_mock(path: str, workspaces: list[str]) -> bool:
    for ws in workspaces:
        if not ws:
            continue
        real_ws = os.path.realpath(ws)
        try:
            if os.path.commonpath([path, real_ws]) == real_ws:
                if "mocks" in os.path.relpath(path, real_ws).split(os.sep)[:-1]:
                    return True
        except ValueError:
            continue
    try:
        with open(path, encoding="utf-8", errors="ignore") as f:
            if GENERATED_RE.match(f.readline().strip()):
                return True
    except OSError:
        return True
    return False


def main() -> None:
    try:
        payload = json.load(sys.stdin)
    except Exception:
        sys.stdout.write("{}\n")
        return

    if payload.get("error"):
        sys.stdout.write("{}\n")
        return

    args = (payload.get("toolCall") or {}).get("args") or {}
    raw_path = args.get("Path") or args.get("TargetFile") or ""
    cwd = payload.get("cwd") or ""
    workspaces = payload.get("workspacePaths") or ([cwd] if cwd else [])

    if raw_path and raw_path.endswith(".go") and os.path.isfile(resolve_path(raw_path, cwd)):
        abs_path = resolve_path(raw_path, cwd)
        gofmt = shutil.which("gofmt")
        if gofmt and is_within(abs_path, workspaces) and not is_generated_or_mock(abs_path, workspaces):
            subprocess.run([gofmt, "-s", "-w", abs_path], check=False, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

    sys.stdout.write("{}\n")


if __name__ == "__main__":
    main()
