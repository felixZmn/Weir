# Contract: Delivery Workflow

Repository: `felixZmn/Weir`. Workflow file: `.github/workflows/delivery.yml`.

## Triggers

| Event | Verify | Publish |
|-------|--------|---------|
| `pull_request` | Yes | No |
| `push` to `main` | Yes | Yes, after verify succeeds |
| Any other ref, tag, or `workflow_dispatch` | No | No |

Publish also requires `github.repository == 'felixZmn/Weir'`. A fork may verify. A fork cannot publish.

Do not add `pull_request_target`. Do not put registry or signing credentials in the verify job.

## Permissions

Workflow token starts with no permissions.

| Job | Permissions |
|-----|-------------|
| Verify | `contents: read` |
| Publish | `contents: write`, `pull-requests: read`, `packages: write`, `id-token: write` |

`contents: write` is only for creating the GitHub Release and its tag. Publish does not push commits. `pull-requests: read` is only so the job can load labels from `GET /repos/felixZmn/Weir/commits/{sha}/pulls`. If that call fails, the job stops before it publishes. An empty label list is a successful call.

## Concurrency

Group: `publish`. `cancel-in-progress: false`. Applies to the publish job so queued `main` pushes run one at a time.

## Verify

Must pass before publish starts:

- `make test` with envtest assets and `ENVTEST=1`
- `make web-test` with Node 22
- `helm lint charts/weir` and `helm template` of the unpackaged chart
- `go test ./hack/release/ ./charts/weir/`

`make web-e2e` is not part of this contract.

## Publish outcomes

| Push contents | Images | Chart | Release |
|---------------|--------|-------|---------|
| Ignored paths only | None | None | None |
| Operator input, digest unchanged | None | None, unless the chart input also changed | None, unless the chart changed |
| Operator input, digest changed | Signed operator digest | New chart version; API digest copied from the previous release | New `v<version>` |
| API input, digest changed | Signed API digest | New chart version; operator digest copied from the previous release | New `v<version>` |
| Both digests changed | Both signed | One chart version referencing both new digests | New `v<version>` |
| Chart input only | None | New chart version referencing the previous digests | New `v<version>` |
| Unclassified path | None | None | Job fails |

A push of ignored paths publishes nothing even when no Release exists yet. The first push that does qualify, while no Release exists, builds and signs both images and publishes the next version after `0.1.0`. Later publications copy forward the digest of whichever image did not change.

## Image contract

- Operator command: `KO_DOCKER_REPO=ko.local ko build ./cmd --bare --push=false`. `ko.local` loads the image into the local daemon. ko must not contact the registry. An empty `KO_DOCKER_REPO` makes ko 0.17.1 reject the image name `:latest`.
- API command: web build, then `KO_DOCKER_REPO=ko.local GOFLAGS=-tags=weirweb ko build ./cmd/api --bare --push=false`. A bare `ko build ./cmd/api` does not satisfy this contract. `make ko-build-api` is the same sequence only when its ko invocation is also `--push=false` and does not push.
- Registry login uses `GITHUB_TOKEN`.
- Push the local image with crane using only the work tag `operator-<commit>` or `api-<commit>` on `ghcr.io/felixzmn/weir`. Do not pass `latest`, and do not let ko push.
- Sign `ghcr.io/felixzmn/weir@<digest>` with `cosign sign --yes` immediately after that push. Then `cosign verify` with:
  - identity `https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main`
  - issuer `https://token.actions.githubusercontent.com`
- If verification fails, delete the work tag and fail before the chart step. Do not push a replacement manifest over an existing tag.
- If the work tag already points at a verifying digest, reuse that digest and do not push another manifest.

## Chart contract

Temporary package only. Do not commit the rewritten files.

- `helm package` with `--version` and `--app-version` set to the next version.
- `values.yaml` in that package sets `image.digest` and `api.image.digest` to the digests this publication offers, including a digest copied forward when that image did not change.
- `migration.image` stays `postgres` / `16-alpine` unless the source chart already says otherwise.
- If `oci://ghcr.io/felixzmn/weir/charts/weir` does not have that version, `helm push` to `oci://ghcr.io/felixzmn/weir/charts`, then sign the chart digest with the same identity as an image.
- If that version is already present and `cosign verify` succeeds, do not push and do not overwrite the tag.
- If that version is already present and verification fails, fail without pushing and without creating a Release.
- Create the GitHub Release only after chart verification, including when the verifying chart was pushed by an earlier attempt. Tag `v<version>`. Body lines are exactly those in [data-model.md](../data-model.md).

## Failure contract

| Failure | Consumer-facing result |
|---------|------------------------|
| Verify fails | Publish does not run |
| Image signature fails | Chart is not pushed. Previous release remains current |
| Chart push fails | Previous release remains current. Retry reuses signed work tags and the same next version, then pushes the chart |
| Chart signature fails | Release is not created. Previous release remains current. Retry does not overwrite the tag. If the chart later verifies, retry creates the Release without pushing again |
| Second run after a completed release for a different commit | Chooses the following version. Does not overwrite the previous tag |

No job talks to a Kubernetes API server.
