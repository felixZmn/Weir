# Quickstart: Automated Delivery

Validation for the delivery workflow, the chart digest pin, and Dependabot. No cluster is required for the local checks. A live publication check needs `main` on `felixZmn/Weir` after the workflow is merged.

## Prerequisites

- Go 1.27.4
- Node 22
- Helm 3
- The envtest binaries the controller suite already uses (`ENVTEST=1`)

cosign and ko are required only for the live publication check.

## 1. Decision rules

```bash
go test ./hack/release/ ./charts/weir/ -count=1
```

Expected:

- Unmarked `0.1.0` becomes `0.1.1`, and `appVersion` uses that same number at package time.
- Incompatible `0.1.4` becomes `0.2.0`.
- Breaking `0.4.2` becomes `1.0.0`. Breaking `1.2.3` becomes `2.0.0`.
- A push that contains both marks keeps breaking.
- `web/` builds the API only. `internal/controller/` builds the operator only. `internal/store/` builds both. `specs/` and `.github/` build neither.
- An unclassified path is an error.
- Chart render: empty digest prints `repository:tag`; a set digest prints `repository@sha256:…`; the API does not take the operator digest; migration stays `postgres:16-alpine`.

## 2. Same checks as the merge gate

```bash
ENVTEST=1 make test
make web-test
helm lint charts/weir
helm template weir charts/weir >/tmp/weir-template.yaml
```

`make web-test` uses Node 22. `make web-e2e` is not required here.

## 3. Repository settings

These are not files. Confirm them on `felixZmn/Weir` before relying on security proposals or the merge gate:

- Dependency graph, Dependabot alerts, and Dependabot security updates are on.
- Branch protection on `main` requires the verify job.
- The publish job has no required reviewer and no environment wait.
- Workflow permissions are granted by `delivery.yml`, not by a default write token.

## 4. Proposal shape

After `.github/dependabot.yml` is on `main`:

- A direct Go, npm, or Actions update opens its own pull request within the weekly run, subject to GitHub's version cooldown.
- That pull request's checks do not include a package push.
- No pull request from this bot edits `charts/weir` image tags or `test/oidc/compose.yaml`.
- A security alert for one of those direct dependencies opens a pull request without waiting for the weekly run.

## 5. Live publication

Use a commit that changes the reader only, with no `Release-As` trailer and no release label.

Within 30 minutes of the push to `main`:

- GitHub Release `v<next>` exists. Its `api` digest is new. Its `operator` digest matches the previous release.
- `cosign verify` succeeds for the new API digest using the identity in [contracts/consumer.md](./contracts/consumer.md).
- `helm show values oci://ghcr.io/felixzmn/weir/charts/weir --version <next>` shows that API digest and the previous operator digest.
- The migration image is unchanged.

Then confirm a docs-only commit under `specs/` creates no new Release.

A retry after a forced chart-push failure reuses the signed work tag and publishes the same version rather than the following one. A retry after the chart tag exists and its signature verifies creates the missing GitHub Release and does not push that version again. A chart tag whose signature does not verify is not overwritten. Do not point this workflow at a cluster.
