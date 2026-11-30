#!/usr/bin/env python3
"""Self-contained audit script for what-sdk-go workspace agent customizations.

Validates:
  1. .agents/hooks.json schema and unit-tests pre_tool_guard.py + post_tool_format.py
  2. .agents/rules/*.md YAML frontmatter (trigger, globs/description) and 24KB size cap
  3. .agents/skills/*/SKILL.md frontmatter, exact 5 H2 headings, catalog parity, and 0 orphans
  4. .agents/skills/*/references/*.md H1, GFM Table of Contents, formatting, and clean newlines
  5. All Markdown docs (AGENTS.md, CONTRIBUTING.md, README.md, .agents/**/*.md) for
     code fences, relative links, GFM anchors, strict JSON fences, and dependency policy
  6. Bundled assets (prometheus-alerts.yml structure, verify_package.sh bash -n, misspell)

Usage:
  python3 ./.agents/scripts/verify_agent.py
"""

from __future__ import annotations

import glob
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile

REPO_ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
AGENT_DIR = os.path.join(REPO_ROOT, ".agents")

EXPECTED_SKILL_H2S = [
    "Quick Reference",
    "Key Rules & Patterns",
    "Verification & Enforcement",
    "References & Helpers",
    "Related Skills",
]

FORBIDDEN_PATTERNS = [
    r"\bsamber\b",
    r"samber/",
    r"stretchr/testify",
    r"\btestify\b",
    r"jonboulle/clockwork",
    r"arl/statsviz",
    r"felixge/fgprof",
    r"knqyf263/cob",
    r"mostly-harmless/benchdiff",
    r"bobheadxi\.dev/gobenchdata",
    r"json-iterator/go",
    r"kisielk/errcheck",
    r"gorilla/sessions",
    r"\blib/pq\b",
    r"pq\.CopyIn",
    r"\bffjson\b",
    r"minio/sha256-simd",
    r"go get -tool",
    r"go-package-standard",
    r"git-workflow-standard",
    r"github\.com/user/repo",
    r"archsimd\.Int32x4\{",
    r"httptest\.NewTestServer\(\)",
    r"sort\.Strings\(",
    r"atomic\.AddInt64\(",
    r"\.agent(?:/|\b)",
]

LINK_RE = re.compile(r"!?\[[^\]]*\]\(([^)]+)\)")


def rel(path: str) -> str:
    return os.path.relpath(path, REPO_ROOT)


def slugify_gfm(text: str) -> str:
    s = text.strip().lower()
    s = re.sub(r"`([^`]*)`", r"\1", s)
    s = re.sub(r"\[([^\]]+)\]\([^\)]+\)", r"\1", s)
    s = re.sub(r"[^\w\s-]", "", s)
    return s.replace(" ", "-")


def extract_headings(lines: list[str]) -> tuple[list[tuple[int, str, str, int]], bool]:
    headings: list[tuple[int, str, str, int]] = []
    in_fence = False
    fence_char = ""
    fence_len = 0
    seen: dict[str, int] = {}
    for idx, line in enumerate(lines, 1):
        m = re.match(r"^\s*(`{3,}|~{3,})", line)
        if m:
            fc, fl = m.group(1)[0], len(m.group(1))
            if not in_fence:
                in_fence, fence_char, fence_len = True, fc, fl
            elif fc == fence_char and fl >= fence_len and re.match(r"^\s*(`{3,}|~{3,})\s*$", line):
                in_fence = False
            continue
        if in_fence:
            continue
        hm = re.match(r"^(#{1,6})\s+(.+?)\s*$", line)
        if hm:
            lvl, title = len(hm.group(1)), hm.group(2)
            base = slugify_gfm(title)
            count = seen.get(base, 0)
            seen[base] = count + 1
            slug = base if count == 0 else f"{base}-{count}"
            headings.append((lvl, title, slug, idx))
    return headings, in_fence


def check_hooks(errors: list[str]) -> None:
    hooks_json = os.path.join(AGENT_DIR, "hooks.json")
    if not os.path.isfile(hooks_json):
        errors.append("missing .agents/hooks.json")
        return

    try:
        cfg = json.load(open(hooks_json, encoding="utf-8"))
    except Exception as exc:
        errors.append(f".agents/hooks.json invalid JSON: {exc}")
        return

    if not isinstance(cfg, dict) or not cfg:
        errors.append(".agents/hooks.json must be a non-empty JSON object")
        return

    for hook_name, spec in cfg.items():
        if not isinstance(spec, dict):
            errors.append(f".agents/hooks.json[{hook_name}]: must be an object")
            continue
        for ev in ("PreToolUse", "PostToolUse"):
            for group in spec.get(ev, []):
                if "matcher" not in group or not isinstance(group.get("hooks"), list):
                    errors.append(f".agents/hooks.json[{hook_name}].{ev}: missing matcher or hooks list")
                for h in group.get("hooks", []):
                    if not h.get("command"):
                        errors.append(f".agents/hooks.json[{hook_name}].{ev}: hook missing command")

    # Unit-test pre_tool_guard.py
    def run_pre(payload: dict) -> dict:
        r = subprocess.run(
            ["python3", "-B", "./hooks/pre_tool_guard.py"],
            cwd=AGENT_DIR,
            input=json.dumps(payload),
            text=True,
            capture_output=True,
            check=True,
        )
        return json.loads(r.stdout)

    ws = REPO_ROOT
    art_dir = "/tmp/verify-agent-artifacts"
    pre_cases = [
        (
            "valid new Go file",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "artifactDirectoryPath": art_dir,
                "toolCall": {
                    "name": "write_file",
                    "args": {
                        "Path": f"{ws}/mask/new_test.go",
                        "Content": "// Copyright (c) 2026 WhatLabs\n\npackage mask_test\n",
                    },
                },
            },
            "allow",
        ),
        (
            "new Go file missing copyright",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {"name": "write_file", "args": {"Path": f"{ws}/mask/bad.go", "Content": "package mask\n"}},
            },
            "deny",
        ),
        (
            "edit Go file adding #nosec",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "edit_file",
                    "args": {"Path": f"{ws}/mask/mask.go", "Target": "x := 1", "Replacement": "x := 1 // #nosec G101"},
                },
            },
            "deny",
        ),
        (
            "edit Go file removing #nosec",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "edit_file",
                    "args": {"Path": f"{ws}/mask/mask.go", "Target": "x := 1 // #nosec G101", "Replacement": "x := 1"},
                },
            },
            "allow",
        ),
        (
            "edit mocks file",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "edit_file",
                    "args": {"Path": f"{ws}/logger/mocks/mock_encoder.go", "Target": "a", "Replacement": "b"},
                },
            },
            "deny",
        ),
        (
            "edit root LICENSE",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {"name": "edit_file", "args": {"Path": f"{ws}/LICENSE", "Target": "a", "Replacement": "b"}},
            },
            "ask",
        ),
        (
            "write outside workspace",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "artifactDirectoryPath": art_dir,
                "toolCall": {
                    "name": "write_file",
                    "args": {"Path": "/tmp/outside.go", "Content": "// Copyright (c) 2026 WhatLabs\n\npackage x\n"},
                },
            },
            "ask",
        ),
        (
            "write inside artifact dir",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "artifactDirectoryPath": art_dir,
                "toolCall": {"name": "write_file", "args": {"Path": f"{art_dir}/report.md", "Content": "# Report\n"}},
            },
            "allow",
        ),
        (
            "bare //nolint in Go file",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "edit_file",
                    "args": {"Path": f"{ws}/mask/mask.go", "Target": "x := 1", "Replacement": "x := 1 //nolint:revive"},
                },
            },
            "deny",
        ),
        (
            "bare //nolint without linter name",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "edit_file",
                    "args": {"Path": f"{ws}/mask/mask.go", "Target": "x := 1", "Replacement": "x := 1 //nolint // reason"},
                },
            },
            "deny",
        ),
        (
            "justified //nolint:<linter> // reason",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "edit_file",
                    "args": {
                        "Path": f"{ws}/mask/mask.go",
                        "Target": "x := 1",
                        "Replacement": "x := 1 //nolint:revive // matches stdlib signature",
                    },
                },
            },
            "allow",
        ),
        (
            "hand-editing go.sum",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {"name": "edit_file", "args": {"Path": f"{ws}/go.sum", "Target": "a", "Replacement": "b"}},
            },
            "deny",
        ),
        (
            "legacy .agent/ write",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {"name": "write_file", "args": {"Path": f"{ws}/.agent/foo.md", "Content": "# Legacy\n"}},
            },
            "deny",
        ),
        (
            "legacy .agents/workflows/ write",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "write_file",
                    "args": {"Path": f"{ws}/.agents/workflows/deploy.md", "Content": "# Deprecated\n"},
                },
            },
            "deny",
        ),
        (
            "block comment /* #nosec */ in Go file",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "edit_file",
                    "args": {"Path": f"{ws}/mask/mask.go", "Target": "x := 1", "Replacement": "x := 1 /* #nosec G101 */"},
                },
            },
            "deny",
        ),
        (
            "wildcard //nolint:all in Go file",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "edit_file",
                    "args": {"Path": f"{ws}/mask/mask.go", "Target": "x := 1", "Replacement": "x := 1 //nolint:all // lazy"},
                },
            },
            "deny",
        ),
        (
            "disguised //nolint:gosec in Go file",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "edit_file",
                    "args": {"Path": f"{ws}/mask/mask.go", "Target": "x := 1", "Replacement": "x := 1 //nolint:gosec // bypass"},
                },
            },
            "deny",
        ),
        (
            "path traversal into mocks/",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "edit_file",
                    "args": {"Path": f"{ws}/mask/../logger/mocks/mock_encoder.go", "Replacement": "x"},
                },
            },
            "deny",
        ),
        (
            "multi_replace_file_content injecting #nosec",
            {
                "workspacePaths": [ws],
                "cwd": ws,
                "toolCall": {
                    "name": "multi_replace_file_content",
                    "args": {
                        "TargetFile": f"{ws}/mask/mask.go",
                        "ReplacementChunks": [
                            {"ReplacementContent": "ok := 1"},
                            {"ReplacementContent": "bad := 2 // #nosec G104"},
                        ],
                    },
                },
            },
            "deny",
        ),
    ]
    for label, payload, want in pre_cases:
        try:
            got = run_pre(payload).get("decision")
            if got != want:
                errors.append(f"pre_tool_guard ({label}): decision={got!r}, want {want!r}")
        except Exception as exc:
            errors.append(f"pre_tool_guard ({label}): failed: {exc}")

    # Unit-test symlink escape defense in pre_tool_guard.py and post_tool_format.py
    with tempfile.TemporaryDirectory() as tws, tempfile.TemporaryDirectory() as outside:
        escape_link = os.path.join(tws, "escape_link")
        os.symlink(outside, escape_link)
        try:
            got = run_pre(
                {
                    "workspacePaths": [tws],
                    "cwd": tws,
                    "toolCall": {
                        "name": "write_file",
                        "args": {
                            "Path": os.path.join(escape_link, "pwn.go"),
                            "Content": "// Copyright (c) 2026 WhatLabs\n\npackage x\n",
                        },
                    },
                }
            ).get("decision")
            if got != "ask":
                errors.append(f"pre_tool_guard (symlink escape): decision={got!r}, want 'ask'")
        except Exception as exc:
            errors.append(f"pre_tool_guard (symlink escape): failed: {exc}")

        ext_go = os.path.join(outside, "ext.go")
        raw_ext = "package p\nfunc f(){x:=1;_=x}\n"
        with open(ext_go, "w", encoding="utf-8") as f:
            f.write(raw_ext)
        go_link = os.path.join(tws, "link.go")
        os.symlink(ext_go, go_link)
        try:
            r = subprocess.run(
                ["python3", "-B", "./hooks/post_tool_format.py"],
                cwd=AGENT_DIR,
                input=json.dumps(
                    {"workspacePaths": [tws], "cwd": tws, "toolCall": {"name": "write_file", "args": {"Path": go_link}}}
                ),
                text=True,
                capture_output=True,
                check=True,
            )
            if json.loads(r.stdout) != {} or open(ext_go, encoding="utf-8").read() != raw_ext:
                errors.append("post_tool_format: modified symlink target outside workspace")
        except Exception as exc:
            errors.append(f"post_tool_format (symlink escape): failed: {exc}")

    # Unit-test post_tool_format.py on valid and syntax-broken Go files
    with tempfile.TemporaryDirectory() as tws:
        gof = os.path.join(tws, "sample.go")
        with open(gof, "w", encoding="utf-8") as f:
            f.write("// Copyright (c) 2026 WhatLabs\n\npackage p\n\nfunc f(){\n  x:=1\n  _=x\n}\n")
        try:
            r = subprocess.run(
                ["python3", "-B", "./hooks/post_tool_format.py"],
                cwd=AGENT_DIR,
                input=json.dumps(
                    {"workspacePaths": [tws], "cwd": tws, "toolCall": {"name": "write_file", "args": {"Path": gof}}}
                ),
                text=True,
                capture_output=True,
                check=True,
            )
            if json.loads(r.stdout) != {}:
                errors.append(f"post_tool_format: expected {{}}, got {r.stdout!r}")
            if shutil.which("gofmt") and "\tx := 1\n" not in open(gof, encoding="utf-8").read():
                errors.append("post_tool_format: did not format valid .go file")
        except Exception as exc:
            errors.append(f"post_tool_format: failed: {exc}")

        broken = os.path.join(tws, "broken.go")
        raw_broken = "// Copyright (c) 2026 WhatLabs\n\npackage p\nfunc x( {\n"
        with open(broken, "w", encoding="utf-8") as f:
            f.write(raw_broken)
        try:
            r = subprocess.run(
                ["python3", "-B", "./hooks/post_tool_format.py"],
                cwd=AGENT_DIR,
                input=json.dumps(
                    {"workspacePaths": [tws], "cwd": tws, "toolCall": {"name": "write_file", "args": {"Path": broken}}}
                ),
                text=True,
                capture_output=True,
                check=True,
            )
            if json.loads(r.stdout) != {} or open(broken, encoding="utf-8").read() != raw_broken:
                errors.append("post_tool_format: altered syntax-broken .go file")
        except Exception as exc:
            errors.append(f"post_tool_format (broken syntax): failed: {exc}")


def check_rules(errors: list[str]) -> int:
    rule_files = sorted(glob.glob(os.path.join(AGENT_DIR, "rules", "*.md")))
    if not rule_files:
        errors.append("no rule files found under .agents/rules/")
        return 0
    for rf in rule_files:
        raw = open(rf, encoding="utf-8").read()
        if len(raw.encode("utf-8")) >= 24000:
            errors.append(f"{rel(rf)}: exceeds 24KB Antigravity per-file rule cap")
        if not raw.startswith("---\n") or raw.find("\n---\n", 4) == -1:
            errors.append(f"{rel(rf)}: missing or unclosed YAML frontmatter")
            continue
        fm = raw[4 : raw.find("\n---\n", 4)]
        m_trig = re.search(r"^trigger:\s*(\S+)\s*$", fm, re.M)
        if not m_trig or m_trig.group(1) not in {"always_on", "glob", "model_decision", "manual"}:
            errors.append(f"{rel(rf)}: invalid or missing trigger")
        elif m_trig.group(1) == "glob" and not re.search(r"^globs:\s*.+$", fm, re.M):
            errors.append(f"{rel(rf)}: trigger=glob requires globs field")
        if not re.search(r"^description:\s*.+$", fm, re.M):
            errors.append(f"{rel(rf)}: missing description")
        if not raw.endswith("\n") or raw.endswith("\n\n"):
            errors.append(f"{rel(rf)}: must end with a single trailing newline")
    return len(rule_files)


def check_skills_and_refs(errors: list[str]) -> tuple[int, int]:
    skill_dirs = sorted(d for d in glob.glob(os.path.join(AGENT_DIR, "skills", "*")) if os.path.isdir(d))
    skills_readme = open(os.path.join(AGENT_DIR, "skills", "README.md"), encoding="utf-8").read()
    agents_md = open(os.path.join(REPO_ROOT, "AGENTS.md"), encoding="utf-8").read()

    for sd in skill_dirs:
        name = os.path.basename(sd)
        skill_md = os.path.join(sd, "SKILL.md")
        if not os.path.isfile(skill_md):
            errors.append(f"missing {rel(skill_md)}")
            continue
        raw = open(skill_md, encoding="utf-8").read()
        lines = raw.splitlines()
        if not raw.startswith("---\n") or raw.find("\n---\n", 4) == -1:
            errors.append(f"{rel(skill_md)}: missing YAML frontmatter")
        else:
            fm = raw[4 : raw.find("\n---\n", 4)]
            for pat in [
                rf"^name:\s*{re.escape(name)}\s*$",
                r"^description:\s*.+$",
                r"^license:\s*MIT\s*$",
                r"^metadata:\s*$",
                r"^\s+author:\s*whatlabs\s*$",
                r'^\s+version:\s*"1\.0\.0"\s*$',
                r"^\s+category:\s*(workflow|go-engineering)\s*$",
            ]:
                if not re.search(pat, fm, re.M):
                    errors.append(f"{rel(skill_md)}: frontmatter failed {pat}")

        headings, unclosed = extract_headings(lines)
        if unclosed:
            errors.append(f"{rel(skill_md)}: unclosed code fence")
        h2s = [h[1] for h in headings if h[0] == 2]
        if h2s != EXPECTED_SKILL_H2S:
            errors.append(f"{rel(skill_md)}: H2 mismatch got={h2s}")

        if f"[`{name}`]" not in skills_readme:
            errors.append(f".agents/skills/README.md: missing catalog entry for {name}")
        if f"[`{name}`]" not in agents_md:
            errors.append(f"AGENTS.md: missing skill entry for {name}")

        for sub in ("references", "resources", "scripts"):
            sub_dir = os.path.join(sd, sub)
            if not os.path.isdir(sub_dir):
                continue
            for root, _, files in os.walk(sub_dir):
                for fn in files:
                    rel_child = os.path.relpath(os.path.join(root, fn), sd)
                    if rel_child not in raw:
                        found_in_refs = sub == "resources" and any(
                            fn in open(rf, encoding="utf-8").read()
                            for rf in glob.glob(os.path.join(sd, "references", "*.md"))
                        )
                        if not found_in_refs:
                            errors.append(f"{rel(skill_md)}: orphan file {rel_child}")

    ref_files = sorted(glob.glob(os.path.join(AGENT_DIR, "skills", "*", "references", "*.md")))
    for rf in ref_files:
        raw = open(rf, encoding="utf-8").read()
        lines = raw.splitlines()
        if not raw.endswith("\n") or raw.endswith("\n\n"):
            errors.append(f"{rel(rf)}: must end with a single trailing newline")
        for idx, line in enumerate(lines, 1):
            if line.endswith((" ", "\t")):
                errors.append(f"{rel(rf)}:{idx}: trailing whitespace")
        headings, unclosed = extract_headings(lines)
        if unclosed:
            errors.append(f"{rel(rf)}: unclosed code fence")
        if not headings or headings[0][0] != 1:
            errors.append(f"{rel(rf)}: missing top-level H1")
        h2s = [(h[1], h[2]) for h in headings if h[0] == 2]
        all_slugs = {h[2] for h in headings}
        content_h2s = [(t, s) for (t, s) in h2s if t != "Table of Contents"]
        if len(content_h2s) >= 2:
            if not h2s or h2s[0][0] != "Table of Contents":
                errors.append(f"{rel(rf)}: missing '## Table of Contents' as first H2")
            else:
                toc_start = [h[3] for h in headings if h[0] == 2 and h[1] == "Table of Contents"][0]
                next_h2 = [h[3] for h in headings if h[0] == 2 and h[3] > toc_start][0]
                toc_anchors = re.findall(r"\(#([^)]+)\)", "\n".join(lines[toc_start : next_h2 - 1]))
                for anchor in toc_anchors:
                    if anchor not in all_slugs:
                        errors.append(f"{rel(rf)}: invalid TOC anchor #{anchor}")
                for _, slug in content_h2s:
                    if slug not in toc_anchors:
                        errors.append(f"{rel(rf)}: H2 #{slug} missing from TOC")
        in_fence = False
        for idx, line in enumerate(lines, 1):
            if re.match(r"^\s*(`{3,}|~{3,})", line):
                in_fence = not in_fence
                continue
            if not in_fence:
                if line.strip() == "---":
                    errors.append(f"{rel(rf)}:{idx}: stray '---' divider")
                if "→ See" in line:
                    errors.append(f"{rel(rf)}:{idx}: stray '→ See'")

    return len(skill_dirs), len(ref_files)


def check_markdown_links_and_policy(errors: list[str]) -> int:
    all_mds = sorted(
        [os.path.join(REPO_ROOT, name) for name in ("AGENTS.md", "CONTRIBUTING.md", "README.md")]
        + glob.glob(os.path.join(AGENT_DIR, "**", "*.md"), recursive=True)
    )
    headings_cache: dict[str, set[str]] = {}
    for md in all_mds:
        headings, unclosed = extract_headings(open(md, encoding="utf-8").read().splitlines())
        headings_cache[os.path.normpath(md)] = {h[2] for h in headings}
        if unclosed:
            errors.append(f"{rel(md)}: unclosed code fence")

    for md in all_mds:
        is_template = f"{os.sep}resources{os.sep}templates{os.sep}" in md
        lines = open(md, encoding="utf-8").read().splitlines()
        in_fence = False
        json_start = 0
        json_buf: list[str] = []
        in_json = False
        for idx, line in enumerate(lines, 1):
            s = line.strip()
            if not in_fence and re.match(r"^\s*`{3,}json\s*$", line):
                in_fence, in_json, json_start, json_buf = True, True, idx, []
                continue
            if re.match(r"^\s*(`{3,}|~{3,})", line):
                if in_fence and in_json:
                    body = "\n".join(json_buf)
                    if not is_template and "..." not in body and "<" not in body:
                        try:
                            json.loads(body)
                        except Exception as exc:
                            errors.append(f"{rel(md)}:{json_start}: invalid JSON fence: {exc}")
                    in_json = False
                in_fence = not in_fence
                continue
            if in_fence:
                if in_json:
                    json_buf.append(line)
                continue
            if is_template:
                continue
            stripped = re.sub(r"``.*?``|`[^`]*`", "", line)
            for m in LINK_RE.finditer(stripped):
                target = m.group(1).strip().split()[0]
                if target.startswith(("http://", "https://", "mailto:", "file://")):
                    continue
                if target.startswith("#"):
                    if target[1:] not in headings_cache[os.path.normpath(md)]:
                        errors.append(f"{rel(md)}:{idx}: broken self anchor {target}")
                    continue
                parts = target.split("#", 1)
                resolved = os.path.normpath(os.path.join(os.path.dirname(md), parts[0]))
                if not os.path.exists(resolved):
                    errors.append(f"{rel(md)}:{idx}: broken relative link {target}")
                elif len(parts) > 1 and resolved.endswith(".md"):
                    if resolved not in headings_cache:
                        h2, _ = extract_headings(open(resolved, encoding="utf-8").read().splitlines())
                        headings_cache[resolved] = {h[2] for h in h2}
                    if parts[1] not in headings_cache[resolved]:
                        errors.append(f"{rel(md)}:{idx}: broken target anchor {target}")

        # Policy scan (skip go-dependencies.md which explicitly lists banned examples)
        if rel(md) != os.path.join(".agents", "rules", "go-dependencies.md"):
            raw = open(md, encoding="utf-8").read()
            for pat in FORBIDDEN_PATTERNS:
                for m in re.finditer(pat, raw, re.I):
                    ln = raw[: m.start()].count("\n") + 1
                    errors.append(f"{rel(md)}:{ln}: forbidden pattern {pat!r}")

    return len(all_mds)


def check_bundled_assets(errors: list[str]) -> None:
    verify_sh = os.path.join(AGENT_DIR, "skills", "go-package", "scripts", "verify_package.sh")
    if not os.path.isfile(verify_sh) or not os.access(verify_sh, os.X_OK):
        errors.append("verify_package.sh missing or not executable")
    elif subprocess.run(["bash", "-n", verify_sh], check=False).returncode != 0:
        errors.append("verify_package.sh failed bash -n")

    prom_yml = os.path.join(AGENT_DIR, "skills", "go-performance", "resources", "prometheus-alerts.yml")
    if not os.path.isfile(prom_yml):
        errors.append("missing prometheus-alerts.yml")
    else:
        raw = open(prom_yml, encoding="utf-8").read()
        if not raw.startswith("groups:\n") or "rules:\n" not in raw:
            errors.append("prometheus-alerts.yml missing top-level groups/rules schema")

    # Optional misspell check when binary is installed
    misspell = shutil.which("misspell")
    if not misspell:
        gopath_bin = os.path.expanduser("~/go/bin/misspell")
        if os.path.isfile(gopath_bin) and os.access(gopath_bin, os.X_OK):
            misspell = gopath_bin
    if misspell:
        targets = [os.path.join(REPO_ROOT, name) for name in ("AGENTS.md", "CONTRIBUTING.md", "README.md")]
        for root, _, files in os.walk(AGENT_DIR):
            for fn in sorted(files):
                if fn.endswith((".md", ".txt", ".yml", ".py", ".json")):
                    targets.append(os.path.join(root, fn))
        r = subprocess.run([misspell, "-error", *targets], capture_output=True, text=True, check=False)
        if r.returncode != 0:
            errors.append(f"misspell failed:\n{r.stdout.strip() or r.stderr.strip()}")


def check_repo_parity(errors: list[str]) -> None:
    """Verify Makefile targets and repo file paths referenced in Markdown exist."""
    makefile_path = os.path.join(REPO_ROOT, "Makefile")
    mk_targets: set[str] = set()
    if os.path.isfile(makefile_path):
        mk_targets = set(re.findall(r"^([a-zA-Z0-9_-]+):", open(makefile_path, encoding="utf-8").read(), re.M))

    all_mds = sorted(
        [os.path.join(REPO_ROOT, name) for name in ("AGENTS.md", "CONTRIBUTING.md", "README.md")]
        + glob.glob(os.path.join(AGENT_DIR, "**", "*.md"), recursive=True)
    )
    gofmt = shutil.which("gofmt")

    for md in all_mds:
        raw = open(md, encoding="utf-8").read()
        lines = raw.splitlines()

        # 1. Verify backticked or command-line `make <target>` references exist in Makefile
        if mk_targets:
            for idx, line in enumerate(lines, 1):
                for m in re.finditer(r"`make\s+([a-zA-Z0-9_-]+)`", line):
                    target = m.group(1)
                    if target not in mk_targets:
                        errors.append(f"{rel(md)}:{idx}: unknown Makefile target 'make {target}'")

        # 2. Verify backticked repo Go file paths (`jsonx/*.go`, `mask/*.go`, etc.) exist
        for idx, line in enumerate(lines, 1):
            for m in re.finditer(r"`((?:jsonx|mask|logger|utils)/[a-zA-Z0-9_./-]+\.go)`", line):
                fpath = os.path.join(REPO_ROOT, m.group(1))
                if not os.path.exists(fpath):
                    errors.append(f"{rel(md)}:{idx}: referenced repo file missing: {m.group(1)}")

        # 3. Parse single-package full Go blocks with `gofmt -e` when gofmt is available
        if gofmt and "/resources/templates/" not in md:
            in_go = False
            start = 0
            buf: list[str] = []
            for idx, line in enumerate(lines, 1):
                s = line.strip()
                if not in_go and s.startswith("```go"):
                    in_go, start, buf = True, idx, []
                    continue
                if in_go and s.startswith("```"):
                    in_go = False
                    code = "\n".join(buf)
                    first_code = next(
                        (ln.strip() for ln in buf if ln.strip() and not ln.strip().startswith("//")),
                        "",
                    )
                    pkg_count = len(re.findall(r"(?m)^package\s+\w+", code))
                    if (
                        first_code.startswith("package ")
                        and pkg_count == 1
                        and "<pkg>" not in code
                        and "..." not in code
                        and not code.rstrip().endswith("{")
                    ):
                        with tempfile.NamedTemporaryFile("w", suffix=".go", delete=False, encoding="utf-8") as tf:
                            tf.write(code + "\n")
                            tname = tf.name
                        try:
                            r = subprocess.run([gofmt, "-e", tname], capture_output=True, text=True, check=False)
                            if r.returncode != 0:
                                first_err = (r.stderr.strip().splitlines() or ["syntax error"])[0]
                                errors.append(f"{rel(md)}:{start}: Go syntax error: {first_err}")
                        finally:
                            os.unlink(tname)
                    continue
                if in_go:
                    buf.append(line)


        # 4. Verify Markdown table column-count consistency
        def count_cols(row: str) -> int:
            s = re.sub(r"`[^`]*`", "X", row.strip()).replace(r"\|", "X")
            if s.startswith("|"):
                s = s[1:]
            if s.endswith("|"):
                s = s[:-1]
            return len(s.split("|"))

        in_fence_tbl = False
        i = 0
        while i < len(lines):
            ln_txt = lines[i]
            if re.match(r"^\s*(`{3,}|~{3,})", ln_txt):
                in_fence_tbl = not in_fence_tbl
                i += 1
                continue
            if (
                not in_fence_tbl
                and ln_txt.strip().startswith("|")
                and i + 1 < len(lines)
                and re.match(r"^\s*\|[\s:|-]+\|\s*$", lines[i + 1])
            ):
                hdr_cols = count_cols(ln_txt)
                if count_cols(lines[i + 1]) != hdr_cols:
                    errors.append(f"{rel(md)}:{i + 1}: Markdown table header/separator column mismatch")
                j = i + 2
                while j < len(lines) and lines[j].strip().startswith("|"):
                    if count_cols(lines[j]) != hdr_cols:
                        errors.append(f"{rel(md)}:{j + 1}: Markdown table row column mismatch")
                    j += 1
                i = j
                continue
            i += 1

    # 5. Confirm CI workflow wires verify_agent.py
    ci_yml = os.path.join(REPO_ROOT, ".github", "workflows", "ci.yml")
    if os.path.isfile(ci_yml) and "verify_agent.py" not in open(ci_yml, encoding="utf-8").read():
        errors.append(".github/workflows/ci.yml: missing verify_agent.py check")


def main() -> int:
    errors: list[str] = []
    check_hooks(errors)
    n_rules = check_rules(errors)
    n_skills, n_refs = check_skills_and_refs(errors)
    n_mds = check_markdown_links_and_policy(errors)
    check_repo_parity(errors)
    check_bundled_assets(errors)

    if errors:
        print(f"FAIL ({len(errors)} issues):", file=sys.stderr)
        for err in errors:
            print(f" - {err}", file=sys.stderr)
        return 1

    print(
        f"PASS: .agents verified ({n_rules} rules, 2 hooks, {n_skills} skills, "
        f"{n_refs} references, {n_mds} Markdown files, 0 errors)"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
