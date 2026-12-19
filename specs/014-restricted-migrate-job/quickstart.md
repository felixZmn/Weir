# Quickstart: Restricted Pod Security for Chart Workloads

Validation for the rendered chart, the existing migration behavior, and live install and upgrade. Chart render checks are required and are not enough on their own. Live restricted install, live restricted upgrade, live second-upgrade idempotency, and live unrestricted install must succeed before this feature is complete. If no cluster is available, those live outcomes stay open.

## Prerequisites

- Go 1.27.4 and Helm 3.16
- For the live checks: a Kubernetes cluster with PGO installed, a storage class the chart can use, pull access to the Weir images, and permission to label a namespace `pod-security.kubernetes.io/enforce: restricted`

## 1. Chart render and restricted checks

```bash
go test ./charts/weir/ -count=1
helm template weir charts/weir --namespace weir \
  --set auth.issuer=https://idp.example/application/o/weir/ \
  --set auth.audience=weir-reader
```

Expected, from [contracts/migrate-job.md](./contracts/migrate-job.md) and [contracts/restricted-workloads.md](./contracts/restricted-workloads.md):

- `weir-migrate` is present with the current hook annotations, wait loop, SQL files, and Secret reference.
- The default migrate helper image is `postgres:18-alpine`.
- The migrate pod has `runAsNonRoot: true`, `seccompProfile.type: RuntimeDefault`, and `runAsUser: 70`.
- The migrate container has `allowPrivilegeEscalation: false`, `runAsNonRoot: true`, `runAsUser: 70`, and `capabilities.drop: ["ALL"]`.
- The rendered migrate, API, operator, and `weir-retire-subscription` pod specs pass the restricted controls.
- `--set migration.enabled=false` omits the migrate Job.
- `--set api.enabled=false` and `--set database.enabled=false` omit those workloads; remaining rendered pods still pass.
- `database.postgresVersion` remains `16`.

## 2. Existing chart tests

```bash
go test ./charts/weir/ -count=1
helm lint charts/weir
```

Expected: image default and digest tests still pass. The migration image is `postgres:18-alpine`.

## 3. Live restricted install and upgrade

These steps are required. Skipping them does not complete the feature. Run them only after the default helper is `postgres:18-alpine`.

Label a fresh namespace and install:

```bash
kubectl create namespace weir
kubectl label namespace weir pod-security.kubernetes.io/enforce=restricted --overwrite
helm upgrade --install weir charts/weir --namespace weir \
  --set image.tag=<operator-tag> \
  --set api.image.tag=<api-tag> \
  --set auth.issuer=<issuer> \
  --set auth.audience=<audience>
```

Expected:

- Helm exits 0. No Pod Security admission rejection.
- `weir-migrate` is created and completes.
- The migrate Job image is `postgres:18-alpine`.
- Migrate logs show the Secret wait and `migrations applied`.
- The rendered Job keeps delete policy `before-hook-creation,hook-succeeded` and has no continue-on-failure annotation.
- Postgres instance pods are admitted and the database becomes available.
- `weir-retire-subscription` is admitted when that hook runs.
- API and operator pods become Ready.

Upgrade the same release, then upgrade a second time:

```bash
helm upgrade weir charts/weir --namespace weir \
  --reuse-values
```

Expected: the migrate Job is created again, completes, and does not fail because schema objects already exist. API and operator pods become Ready again.

## 4. Unrestricted namespace

Repeat the install in a live namespace without the restricted label. Expected: install still succeeds, the migrate Job completes, and API and operator pods become Ready. This live check is also required.

## 5. Release notes

Before publish, confirm `charts/weir/Chart.yaml` is still `0.0.0-dev` and `charts/weir/README.md` says that all chart workloads, including `weir-migrate`, now meet restricted Pod Security. After the shipping change is released, open the GitHub Release for that `vX.Y.Z`. Expected: the notes include that same sentence, and the chart version is newer than `0.3.0`. The post-release confirmation is not an implement gate and is not a substitute for the live cluster checks above.
