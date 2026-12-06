# Data Model: Versioned Release Pipeline

No database table and no CRD. These are the records the pipeline reads and writes.

## Release identity

One semantic version shared by every artifact of a release.

| Field | Rule |
|-------|------|
| Format | `MAJOR.MINOR.PATCH`, no leading zeros, no pre-release suffix |
| Git form | Tag `vMAJOR.MINOR.PATCH` |
| Last release | Highest matching tag reachable from the run's commit. `0.0.0` when none |
| Immutability | A version, once published as an image tag, chart version, or git tag, is never overwritten |
| Repository record | The git tag only. No file in the tree carries the current version |

## Commit (counted or not)

| Field | Rule |
|-------|------|
| Source | Non-merge commits between the last release tag (exclusive) and the run's commit (inclusive) |
| Skipped | The message contains `[skip release]`, case-insensitive. A skipped commit adds no path and no bump and is not listed in the notes |
| Paths | Files the commit changed |
| Shipping | At least one changed path is not non-shipping (see [contracts/decision.md](./contracts/decision.md)) |
| Kind | `breaking`, `feature`, or `other` (see below) |
| Bot commit | Author is `dependabot[bot]` or `renovate[bot]`, or the scope is `deps` or `deps-dev` |

Kind rules for a counted commit:

| Condition | Kind |
|-----------|------|
| Not a bot commit, and the header has `!` before the colon, or the body has a line starting `BREAKING CHANGE:` or `BREAKING-CHANGE:` | `breaking` |
| Not a bot commit, and the header type is `feat` | `feature` |
| Anything else, including a non-conventional message and any bot commit | `other` |

## Bump

| Input | Result |
|-------|--------|
| Any counted `breaking` commit | `major`: `(M+1).0.0` |
| Else any counted `feature` commit | `minor`: `M.(m+1).0` |
| Else any counted commit | `patch`: `M.m.(p+1)` |
| Forced level on a manual start | Replaces the derived level |

Only commits that count may raise the bump. Only commits that touch a shipping path make a release necessary. Counted commits that touch only non-shipping paths still contribute their kind to the bump once a release happens.

## Release decision

Output of the decision step.

| Field | Meaning |
|-------|---------|
| `action` | `release`, `none`, or `reuse` |
| `version` | `X.Y.Z` for `release` and `reuse`, empty for `none` |
| `bump` | `major`, `minor`, `patch`, or empty. `forced` is true when set by the maintainer |
| `reason` | Short text for the run log, such as `no shipping path in 3 counted commits` or `commit already covered by v1.4.3` |
| `commits` | The counted commits (short sha, subject, kind), used for the notes |

`reuse` means the commit already carries a release tag: run publish as an idempotent retry. `none` also covers a commit already contained in a newer release tag.

## Published image

| Field | Rule |
|-------|------|
| Components | `operator` and `api` |
| Repository | `ghcr.io/felixzmn/weir/operator`, `ghcr.io/felixzmn/weir/api` |
| Tags | `X.Y.Z` and `sha-<first 12 hex of commit>`. Neither is moved once set |
| Identity | Digest of the `sha-<commit>` tag. `X.Y.Z` must resolve to the same digest |
| Signature | Keyless cosign over the digest |

## Published chart

| Field | Rule |
|-------|------|
| Location | `ghcr.io/felixzmn/weir/charts/weir` |
| Version and appVersion | `X.Y.Z` stamped at package time |
| Default image tags | Resolve to appVersion, so `X.Y.Z` |
| Source marker | Chart annotation `org.opencontainers.image.revision` is the full commit. It is added to the packaged copy only |
| Signature | Keyless cosign over the chart digest |

## Release record

| Field | Rule |
|-------|------|
| Tag | `vX.Y.Z` on the released commit |
| GitHub Release | Title `vX.Y.Z`, target the released commit |
| Notes | Counted commits (short sha and subject), image references with digests, chart reference, and the verification command |
| Created | Last, after every artifact is published and verified |

## State transitions

```text
no tag for commit
  → images pushed (sha tag, then version tag) → images signed and verified
  → chart pushed → chart signed and verified
  → Release created (tag appears)
tag for commit exists
  → every artifact verified present → done (retry no-op)
```

Any step can fail and be rerun. A rerun only skips an artifact that is identical for the same commit, and fails on one that is not (FR-019).
