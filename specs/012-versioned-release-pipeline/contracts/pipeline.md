# Contract: Release Pipeline Workflow

Repository: `felixZmn/Weir`. Workflow file: `.github/workflows/delivery.yml`. The file name stays, because it is part of every artifact's signing identity.

## Triggers

| Event | Verify and build check | Publish |
|-------|------------------------|---------|
| `pull_request` | Yes | No |
| `push` to `main` | Yes | Yes, after verify succeeds |
| `workflow_dispatch` on `main` | Yes | Yes, after verify succeeds |
| `workflow_dispatch` on any other ref | Fails at the first step | No |
| Tag push, release event, or any other event | Not wired | No |

Publish also requires `github.repository == 'felixZmn/Weir'`. A fork can run verify and the build check, and cannot publish.

No workflow is triggered by a tag. The tag is created inside the publish job, as the last step (FR-018).

Do not add `pull_request_target`. Do not give the verify or build-check jobs a registry or signing credential.

### Manual start inputs

| Input | Values | Default | Meaning |
|-------|--------|---------|---------|
| `bump` | `auto`, `major`, `minor`, `patch` | `auto` | `auto` uses the commit rules. A level forces that bump from the last release, and releases even when no shipping path changed |

If the run's commit already has a release tag, `bump` is ignored and the version is reused.

## Permissions

Workflow token starts with no permissions.

| Job | Permissions |
|-----|-------------|
| `verify` | `contents: read` |
| `build-check` | `contents: read` |
| `publish` | `contents: write`, `packages: write`, `id-token: write` |
| automerge `merge` job | `contents: write`, `pull-requests: write`, `actions: write` |

`contents: write` in `publish` is only for creating the Release and its tag. The pipeline never pushes a commit. `pull-requests: read` from feature 011 is removed.

## Concurrency

Group: `publish`, `cancel-in-progress: false`, set on the publish job. Push and dispatch runs share it. A run that is publishing is never cancelled. A pending run may be replaced by a newer pending run, which is safe because every run derives its version from the tags that exist when it starts (FR-020).

## Jobs

### `verify` (unchanged checks)

`make test` with envtest and `ENVTEST=1`, `make web-test` on Node 22, `helm lint charts/weir`, `helm template` with the required auth values, `go test ./hack/release/... ./charts/weir/`.

### `build-check` (new)

Runs on every trigger, with `contents: read`:

1. `make web-build`.
2. `KO_DOCKER_REPO=ko.local ko build ./cmd --bare --push=false`.
3. `KO_DOCKER_REPO=ko.local GOFLAGS=-tags=weirweb ko build ./cmd/api --bare --push=false`.
4. `helm package charts/weir --version 0.0.0-check --app-version 0.0.0-check` into a temp directory.

No registry login and no `docker push`. A failure fails the check and blocks nothing else from running, but publish needs both `verify` and `build-check` to succeed.

### `publish`

Needs `verify` and `build-check`. Runs only on `push` or `workflow_dispatch` to `refs/heads/main` in `felixZmn/Weir`. Steps:

1. Checkout with `fetch-depth: 0` and tags.
2. Install Go, Node, Helm, cosign, ko, and crane.
3. `go run ./hack/release/cmd/plan` with the dispatch input (see [decision.md](./decision.md)). Print the reason to the run summary.
4. If `action` is `none`, stop successfully.
5. Run `hack/release/publish.sh` with the version, commit, and counted commits.

### Ordering inside `publish.sh`

```text
login (GHCR via GITHUB_TOKEN)
for each image: build (ko, local) → push sha tag → retag X.Y.Z → sign → verify
chart: package (temp copy) → push → sign → verify
Release: create vX.Y.Z at the commit (creates the tag)
```

A step that fails stops the script. The step name and artifact reference are printed (FR-029). The Release is never created ahead of an unverified artifact (FR-017).

## Dependabot automerge change

After the squash merge succeeds, or the pull request is found already merged, the job runs:

```text
gh workflow run delivery.yml --ref main -f bump=auto
```

This is needed because a merge by `GITHUB_TOKEN` does not start `push` workflows. The dispatch uses the same decision rules, so a merge that touches only `.github/` produces `action: none`.

## Outcomes

| Run | Images | Chart | Tag and Release |
|-----|--------|-------|-----------------|
| PR (any author) | Built locally, not pushed | Packaged locally, not pushed | None |
| Push or auto dispatch, no shipping path in counted commits | None | None | None |
| Push or auto dispatch, shipping path present | `X.Y.Z` and sha tag, both signed | `X.Y.Z`, signed | `vX.Y.Z` |
| Forced dispatch | As above even with no shipping path | As above | As above |
| Commit already tagged | Verified present | Verified present | Release created only if missing |
| Commit contained in a newer release tag | None | None | None |
| Artifact for this version came from a different commit | Unchanged | Unchanged | None; run fails |
