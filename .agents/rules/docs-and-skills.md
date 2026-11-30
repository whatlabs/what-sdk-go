---
trigger: glob
globs: "**/*.md, .agents/**"
description: Documentation, package README, and workspace skill formatting standards for what-sdk-go.
---

# Documentation & Agent Skill Rules (`what-sdk-go`)

Apply these rules whenever creating or editing Markdown documentation or files under `.agents/`:

## Package & Repository Docs
- Follow the 10-section `<pkg>/docs/README.md` template documented in `.agents/skills/go-package/references/docs-and-examples.md` and `CONTRIBUTING.md`.
- Every Go snippet in `docs/README.md` MUST check returned errors (no `_ = ...` on fallible calls, no unchecked type assertions).
- Never invent benchmark numbers — report measured `ns/op`, `B/op`, `allocs/op`, hardware/OS/Go version, and the exact reproducible `go test -bench=...` command.
- Keep `README.md` and `AGENTS.md` synchronized with the actual packages present on the current branch.
- Verify zero broken relative links, zero broken GFM `#anchor` links, and clean `misspell -error`.

## Workspace Skills (`.agents/skills/`)
- Follow the unified standard in `.agents/skills/README.md`: flat `.agents/skills/<domain>-<topic>/SKILL.md` layout, standard YAML frontmatter (`name`, `description`, `license: MIT`, `metadata.{author, version, category}`), and exact 5 H2 headings (`Quick Reference`, `Key Rules & Patterns`, `Verification & Enforcement`, `References & Helpers`, `Related Skills`).
- Every `references/*.md` file with 2+ H2 sections MUST include an exact GFM `## Table of Contents`, zero stray `---` dividers, zero trailing whitespace, and a single trailing newline.
- Link every file under `references/`, `resources/`, and `scripts/` from its parent `SKILL.md` (zero orphans).
- Never create legacy `.agents/workflows/*.md` files — express reusable procedures as skills under `.agents/skills/`.
- Run `make agents-check` (or `python3 ./.agents/scripts/verify_agent.py`) after any change under `.agents/` to verify rules, hooks, skills, links, anchors, and spelling.
