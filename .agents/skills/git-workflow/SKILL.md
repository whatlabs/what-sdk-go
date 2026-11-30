---
name: git-workflow
description: >-
  Engineering standard for Git branch naming, Conventional Commit messages, and
  Pull Requests in what-sdk-go. Use this skill whenever creating or renaming a
  branch, drafting or amending commit messages, preparing a branch for merge,
  or authoring and creating Pull Requests via gh CLI.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: workflow
---

# Git Workflow Standard (`what-sdk-go`)

Standards for branch names, Conventional Commits, and Pull Requests across `what-sdk-go`.

> **Core Principle:** Always inspect the real diff (`git status --short`, `git diff --cached`, `git diff --stat master...HEAD`) before naming a branch, drafting a commit message, or writing a PR. Every title and bullet MUST be concise, readable at a glance, and strictly faithful to the actual diff.

---

## Quick Reference

| Area | Standard | Example |
| :--- | :--- | :--- |
| Branch name | `<type>/<short-kebab-topic>` (`<= 40` chars) | `feat/mask`, `fix/jsonx-syntax-offset`, `chore/agent-skills` |
| Commit subject | `<type>(<scope>): <imperative subject>` (`<= 72` chars, no trailing period) | `feat(mask): add zero-dependency PII masking package` |
| Allowed types | `feat`, `fix`, `refactor`, `perf`, `test`, `docs`, `build`, `ci`, `chore`, `revert` | — |
| Allowed scopes | `jsonx`, `mask`, `logger`, `utils`, `ci`, `deps`, `agent`, `repo` (omit only if repo-wide) | — |
| Commit body | Blank line after subject, wrapped at **72 chars**, concise `- <area>: ...` bullets | See [templates.md](./references/templates.md) |
| Breaking change | `!` after type/scope + `BREAKING CHANGE:` footer | `refactor(logger)!: ...` |
| PR title & body | Conventional Commit title + `## Summary` & `## Verification` | See [templates.md](./references/templates.md) |

---

## Key Rules & Patterns

### 1. Branch Naming
- Use lowercase kebab-case only (`a-z`, `0-9`, `-`), 1–4 clear words after `/`, focused on the primary package or concern.
- Avoid vague names (`wip`, `temp`, `test1`, `update`) and avoid bundling secondary helper directories into the branch name.
- Branch from an up-to-date `master` and keep history linear (`git rebase origin/master` before opening a PR when practical).

### 2. Commit Messages (Conventional Commits 1.0.0)
1. **Inspect staged diff first** (`git diff --cached --stat` and `git diff --cached`) so type, scope, subject, and body match the exact staged changes.
2. **Subject line**: Imperative present tense (`add`, `fix`, `remove`), lowercase after `: `, no trailing period, `<= 72` chars (aim for `<= 65`).
3. **Body**: Explain **what** changed and **why** with `- <area>: ...` bullets wrapped at 72 chars. For `perf(<scope>):` commits, include statistically significant `benchstat` output (see [go-benchmark](../go-benchmark/SKILL.md)).
4. **Atomic & CI-green**: Every commit on `master` or a ready PR must pass `go mod tidy -diff`, build, lint, and tests; update `README.md`, `AGENTS.md`, and `go.mod` to match only the packages present in that commit.
5. **No `wip` commits in final history**: Squash or amend temporary `wip:` commits before pushing.
6. **Review before commit**: Present the drafted commit message to the user before running `git commit` or `git commit --amend`, unless the user explicitly approves committing directly.

### 3. Pull Requests (`gh` CLI)
- Inspect `git log master..HEAD` and `git diff --stat master...HEAD` before drafting the PR.
- Keep PR descriptions structured with `## Summary`, `## Verification` (exact commands & measured results), and `## Breaking Changes` (only when applicable).
- Never push or create a PR without explicit user intent.
- **Opt-in auto-merge**: Add `--label auto-merge` (or `gh pr edit <n> --add-label auto-merge`) **only when explicitly requested by the user**; `.github/workflows/auto-merge.yml` enables native GitHub squash-merge + branch deletion once `Lint, Test & Security` passes.

```bash
gh auth status
git push -u origin <branch>
gh pr create --base master --head <branch> \
  --title "<type>(<scope>): <summary>" \
  --body-file - <<'EOF'
...
EOF
# Optional (only when user explicitly requests auto-merge):
# gh pr edit <pr-number> --add-label auto-merge
```

---

## Verification & Enforcement

Before committing or opening a PR, verify:

```bash
git status --short
git diff --cached --stat
go mod tidy -diff && go mod verify
golangci-lint run ./...
go test -count=1 ./...
```

Ensure `README.md` and `AGENTS.md` accurately reflect the branch with zero broken links and zero leftover `code_report/` files.

---

## References & Helpers

- [Commit & Pull Request Templates](./references/templates.md)

---

## Related Skills

- [go-package](../go-package/SKILL.md) — package verification gates required before PR creation
- [go-benchmark](../go-benchmark/SKILL.md) — documenting `benchstat` results in `perf(<scope>):` commits
