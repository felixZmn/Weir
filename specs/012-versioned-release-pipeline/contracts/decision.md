# Contract: Release Decision

The decision is a pure function in `hack/release`, wrapped by the CLI `go run ./hack/release/cmd/plan`. Everything it needs from git is read by the CLI and passed to the library, so the rules are testable without a repository.

## Library input

| Field | Type | Meaning |
|-------|------|---------|
| `Last` | string | Last release version, `0.0.0` when none |
| `Head` | string | Version carried by a release tag on the run's commit, empty if none |
| `Covered` | bool | A newer release tag contains the run's commit |
| `Force` | string | `""`, `major`, `minor`, or `patch` |
| `Commits` | list | Non-merge commits since `Last`: `SHA`, `Author`, `Message`, `Paths` |

## Library output

See the Release decision table in [data-model.md](../data-model.md): `action` (`release`, `none`, `reuse`), `version`, `bump`, `forced`, `reason`, and the counted `commits`.

## Rules, in order

1. `Head` set: `action = reuse`, `version = Head`. `Force` is ignored.
2. `Covered` set: `action = none`.
3. Drop commits whose message contains `[skip release]` (case-insensitive). They never appear in `commits`.
4. A commit is shipping when any path is not non-shipping.
5. `Force` set: `action = release`, bump = `Force`.
6. Else, if no counted commit is shipping: `action = none`. The reason names how many commits were counted and that none touched a shipping path.
7. Else bump is the highest kind among counted commits (`breaking` → major, `feature` → minor, `other` → patch).
8. `version = Last` with the bump applied. Applying `major` zeroes minor and patch. Applying `minor` zeroes patch.

Commit type is never an input to rule 6. Only paths and the skip marker can skip a release (FR-007).

## Commit kind

Header grammar: `^(?<type>[A-Za-z]+)(\((?<scope>[^)]*)\))?(?<bang>!)?: .+`. The header is the first line of the message.

| Condition | Kind |
|-----------|------|
| Bot commit (author `dependabot[bot]` or `renovate[bot]`, or scope `deps` or `deps-dev`) | `other` |
| Header matches and has `!`, or a body line starts with `BREAKING CHANGE:` or `BREAKING-CHANGE:` | `breaking` |
| Header matches and `type` is `feat` | `feature` |
| Everything else, including headers that do not match | `other` |

Type matching is case-insensitive for `feat`. The body is scanned for footers only on a non-bot commit. List-style lines a squash merge copies from the individual commits, such as `* feat: x`, are not parsed.

## Non-shipping paths

A path is non-shipping when any of these hold. Paths use `/` and are relative to the repository root.

| Rule | Match |
|------|-------|
| Directory prefix | `specs/`, `.specify/`, `.cursor/`, `.claude/`, `.opencode/`, `.github/`, `hack/`, `test/`, `tests/`, `testdata/` |
| File suffix | `.md` at any depth, `_test.go` at any depth |

Everything else ships. An unknown path ships. A deleted shipping path ships. A rename counts both the old and the new path.

## CLI

```text
go run ./hack/release/cmd/plan --sha <commit> [--bump auto|major|minor|patch]
```

The CLI:

1. Lists `vX.Y.Z` tags with `git tag --merged <sha>`, filtered to `^v[0-9]+\.[0-9]+\.[0-9]+$`.
2. Finds `Head` with `git tag --points-at <sha>` using the same filter.
3. Finds `Covered` with `git tag --contains <sha>` using the same filter, excluding tags that point at `<sha>`.
4. Lists commits with `git rev-list --no-merges <lastTag>..<sha>` (all commits when no tag), reading author, message, and `git diff-tree --root --no-commit-id --name-only -r`.
5. Calls the library and prints one JSON object to stdout. Diagnostics go to stderr. A git failure exits non-zero and prints no decision.

Output example:

```json
{
  "action": "release",
  "version": "1.5.0",
  "bump": "minor",
  "forced": false,
  "reason": "2 counted commits, 1 shipping; highest kind is feature",
  "commits": [
    {"sha": "3ee1f1d", "subject": "feat: add reader shortcuts", "kind": "feature"},
    {"sha": "52df5c1", "subject": "fix: decode entities", "kind": "other"}
  ]
}
```

Exit codes: 0 with a decision; 1 on any error. An error never produces `action: release`.
