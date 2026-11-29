---
name: git-workflow-standard
description: >-
  Engineering standard for Git branch naming, Conventional Commit messages, and
  Pull Requests in what-sdk-go. Use this skill whenever creating or renaming a
  branch, drafting or amending commit messages, preparing a branch for merge,
  or authoring and creating Pull Requests via gh CLI.
---

# Git Workflow Standard (`what-sdk-go`)

Standards for branch names, commit messages, and Pull Requests across `what-sdk-go`.
See [references/templates.md](./references/templates.md) for copy-paste commit and PR templates with real examples.

## Core Principle: Diff-Driven & Human-Readable

**Always inspect the real diff before naming a branch, drafting a commit message, or writing a PR:**

```bash
git status --short
git diff --cached --stat        # for staged commit changes
git diff --cached               # verify exact behavior changed
git diff --stat master...HEAD   # for PR summary against master
```

- Every branch name, commit message, and PR description MUST be **meaningful, easy to understand at a glance, and strictly faithful to the actual diff**.
- Never write vague filler (`update files`, `improve code`, `fix issues`), never mention changes absent from the diff, and never hide major API/behavior/dependency changes present in the diff.

---

## 1. Branch Naming

Format: `<type>/<short-kebab-topic>`

| Prefix | Use When | Good Examples |
| :--- | :--- | :--- |
| `feat/` | Adding a new package or feature | `feat/logger`, `feat/jsonx-token-stream` |
| `fix/` | Fixing a bug or regression | `fix/jsonx-syntax-offset`, `fix/logger-race` |
| `refactor/` | Restructuring code with no API/behavior change | `refactor/logger-encoder` |
| `perf/` | Performance or allocation optimization | `perf/jsonx-decoder-pool` |
| `test/` | Tests, fuzzing, benchmarks, or coverage | `test/jsonx-full-coverage` |
| `docs/` | Documentation or examples only | `docs/jsonx-readme` |
| `chore/` | Tooling, CI, dependencies, repo config | `chore/golangci-lint-v2`, `chore/git-skills` |

### Rules
- Use **lowercase kebab-case** only (`a-z`, `0-9`, `-`); keep `<= 40` characters (1–4 clear words after `/`).
- Make the topic **immediately understandable and faithful to the branch's diff** (focus on the primary package or concern — do not bundle secondary helper folders like `feat/logger-utils`, and do not use cryptic abbreviations).
- Avoid vague or personal names (`wip`, `temp`, `test1`, `my-fix`, `update`).
- Branch from an up-to-date `master` and keep history linear (`git rebase origin/master` before opening a PR when practical).

---

## 2. Commit Messages (Conventional Commits 1.0.0)

Format:

```text
<type>(<scope>): <imperative subject>

[optional body wrapped at 72 characters]

[optional footer: BREAKING CHANGE:, Fixes #<id>, Refs #<id>]
```

### Allowed Types & Scopes
- **Types**: `feat`, `fix`, `refactor`, `perf`, `test`, `docs`, `build`, `ci`, `chore`, `revert`.
- **Scopes**: Primary package or area (`jsonx`, `logger`, `utils`, `ci`, `deps`, `agent`, `repo`). Omit scope only for repo-wide changes.

### Commit Rules
1. **Inspect staged diff first**: Run `git diff --cached --stat` / `git diff --cached` so the `<type>`, `<scope>`, subject, and body match the exact staged changes — nothing omitted, nothing fabricated.
2. **Subject line**: Clear, meaningful, imperative present tense (`add`, `fix`, `remove`, not `added`/`fixes`), lowercase after `: `, no trailing period, `<= 72` chars (aim for `<= 65`). A reviewer reading `git log --oneline` must immediately understand the change.
3. **Body**: Separate from subject with a blank line; wrap lines at **72 characters**. Explain **what** changed and **why** with concise `- <area>: ...` bullets grounded in the diff; avoid generic filler or raw file-by-file dumps.
4. **Breaking changes**: Add `!` after type/scope (e.g., `feat(jsonx)!: ...`) **and** include a `BREAKING CHANGE: <migration guide>` footer.
5. **Atomic & CI-green**: Every commit on `master` or a ready PR must pass `go mod tidy -diff`, build, lint, and tests — update `README.md`, `AGENTS.md`, and `go.mod` to match only the packages actually present in that commit.
6. **No `wip` commits in final history**: Squash or amend temporary `wip:` commits into clean Conventional Commits before pushing for review.
7. **Review before commit**: Present the drafted commit message to the user for review **before** running `git commit` or `git commit --amend`, unless the user explicitly approves committing directly.

---

## 3. Pull Requests

### Pre-PR Gate
Before creating a PR, verify:
1. Branch is synced with `master` and history has no `wip` noise.
2. `README.md` and `AGENTS.md` accurately reflect the packages on the branch (zero broken links).
3. `go mod tidy -diff`, `golangci-lint`, tests, coverage, and examples pass cleanly.
4. Working tree is clean (`git status` empty, no `code_report/`).

### PR Title & Description
- **Inspect branch diff first**: Review `git log master..HEAD` and `git diff --stat master...HEAD` so the PR title and body accurately reflect the full branch delta.
- **Title**: Exact Conventional Commit format matching the PR's primary diff (`<type>(<scope>): <clear imperative summary>`, `<= 72` chars).
- **Body**: Keep concise, clear, and reviewer-friendly using the sections in [references/templates.md](./references/templates.md):
  - `## Summary` (concise purpose + grouped bullets faithful to the diff)
  - `## Verification` (exact commands run + measured results like coverage/benchmarks)
  - `## Breaking Changes` (include only when applicable)

### Creating a PR with `gh`
```bash
# 1. Confirm authentication
gh auth status

# 2. Push branch (only when explicitly requested)
git push -u origin <branch>

# 3. Create PR using a heredoc body
gh pr create --base master --head <branch> \
  --title "<type>(<scope>): <summary>" \
  --body-file - <<'EOF'
...
EOF
```

- Always present the draft PR title and description for review if not yet approved, and never push or create a PR without explicit user intent.
