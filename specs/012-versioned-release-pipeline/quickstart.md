# Quickstart: Versioned Release Pipeline

Validation for the decision rules, the chart defaults, the publish behavior, and one live release. Local checks need no registry login. The live check needs `main` on `felixZmn/Weir` after the workflow change is merged.

## Prerequisites

- Go 1.27.4, Node 22, Helm 3.16, Docker
- `crane` and `ko` for the publish test
- The envtest binaries the controller suite uses (`ENVTEST=1`)
- cosign for the live check only

## 1. Decision rules

```bash
go test ./hack/release/... -count=1
```

Expected, from the rules in [contracts/decision.md](./contracts/decision.md):

- Last tag `1.4.2`: `fix:`, `chore:`, `docs:`, and free-form messages touching shipping paths give `1.4.3`. A `feat:` gives `1.5.0`. `feat!:` or a `BREAKING CHANGE:` footer gives `2.0.0`. Mixed commits take the highest.
- No earlier tag: bump computed from `0.0.0`.
- Docs-only, `specs/`, `.github/`, `test/`, `*_test.go`, and `*.md` changes give `none`.
- A commit with `[skip release]` adds no shipping path and no bump and is not listed.
- A dependency-bot commit with a shipping path gives `1.4.3`, even with `BREAKING CHANGE:` in its body. A bot commit that only changes `.github/` gives `none`.
- A forced level releases with no shipping path. A tagged commit gives `reuse`. A commit inside a newer tag gives `none`.
- An unknown top-level path ships.

## 2. Chart defaults

```bash
go test ./charts/weir/ -count=1
helm package charts/weir --version 9.9.9 --app-version 9.9.9 --destination /tmp/weir-chart
helm template weir /tmp/weir-chart/weir-9.9.9.tgz --namespace weir \
  --set auth.issuer=https://idp.example/application/o/weir/ --set auth.audience=weir-reader \
  | grep 'image:'
```

Expected: operator and retire images `ghcr.io/felixzmn/weir/operator:9.9.9`, API image `ghcr.io/felixzmn/weir/api:9.9.9`, migration image `postgres:16-alpine`. Setting `image.digest` or `api.image.digest` renders `repo@sha256:…` instead. A plain `helm template charts/weir` renders `…:0.0.0-dev`.

## 3. Publish behavior against a local registry

```bash
go test ./hack/release/test/... -count=1   # or the script named in tasks.md
```

The test starts a throwaway `registry:2`, stubs cosign, and runs `publish.sh`:

| Case | Expected |
|------|----------|
| First publish of `1.0.0` | Both images have `1.0.0` and `sha-<commit>` at one digest each. The chart `1.0.0` carries the commit annotation. A Release is requested last |
| Same commit again | Nothing in the registry changes. Exit 0 |
| Interrupted after the sha tags | Rerun retags `1.0.0` to the existing digest and finishes |
| Chart pushed, signing stubbed to fail once | Rerun signs and verifies, then finishes |
| Different commit, same version | Exit non-zero naming the artifact. Existing tags and digests are unchanged |

## 4. Same checks as the merge gate

```bash
ENVTEST=1 make test
make web-test
helm lint charts/weir
```

## 5. Live release

One-time repository settings (not files):

- Actions: allow `GITHUB_TOKEN` to create packages. After the first image push, if GHCR reports the new packages as unlinked, link `weir/operator` and `weir/api` to the repository in package settings and grant the repository write access.
- No release credential is stored anywhere.

Then:

1. Open a pull request that changes an application source file. Expect `verify` and `build-check` to pass and no image, chart, tag, or Release to appear.
2. Merge it (squash, title `fix: ...`). Expect a release `vX.Y.(Z+1)` with image, chart, tag, and Release at the same version.
3. Verify and inspect:
   ```bash
   cosign verify ghcr.io/felixzmn/weir/operator:X.Y.Z \
     --certificate-identity https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main \
     --certificate-oidc-issuer https://token.actions.githubusercontent.com
   helm pull oci://ghcr.io/felixzmn/weir/charts/weir --version X.Y.Z
   git log origin/main --author='github-actions' --oneline   # expect nothing
   ```
4. Merge a docs-only change. Expect no new version.
5. Merge a shipping change with `[skip release]` in the title. Expect no new version.
6. Merge a Dependabot update that changes `go.sum` or `web/package-lock.json`. Expect a patch release started by the automerge dispatch. Merge one that changes only a workflow file. Expect no release.
7. Rerun the successful publish run. Expect it to skip every artifact and exit 0.
8. Start `delivery` manually on `main` with `bump: minor` on an untagged commit. Expect the next minor version.

## Success criteria map

| Criterion | Where it is checked |
|-----------|---------------------|
| SC-001 | Live step 2 (time from merge to Release) |
| SC-002 | Chart defaults, step 2, and live step 3 |
| SC-003 | Live steps 4, 5, and the CI-only dependency case |
| SC-004 | Live step 1, and a fork pull request |
| SC-005 | Publish behavior, steps 2 and 5 of the table; live step 7 |
| SC-006 | Decision rules |
| SC-007 | Live step 6 |
| SC-008 | Live step 3, `git log` check |
| SC-009 | Publish behavior, partial-failure rows |
