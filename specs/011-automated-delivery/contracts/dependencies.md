# Contract: Dependency Proposals

File: `.github/dependabot.yml`, version 2.

## Ecosystems

| Ecosystem | Directory | Schedule | Open pull request limit |
|-----------|-----------|----------|-------------------------|
| `gomod` | `/` | weekly | 20 |
| `npm` | `/web` | weekly | 20 |
| `github-actions` | `/` | weekly | 20 |

Each ecosystem has a `minor-and-patch` group for version updates. The group matches every dependency and includes only `minor` and `patch`. A major update is not in that group, so it stays its own pull request. There is no `multi-ecosystem-groups` entry and no `ignore`. `applies-to` is `version-updates`, so security updates stay on the alert path.

Do not add `helm` or `docker`. Those ecosystems would propose image tag changes inside `charts/weir` and `test/oidc/compose.yaml`, including the Postgres images this automation must leave alone.

## One proposal

Minor and patch version updates for one ecosystem share one pull request. Go modules, npm packages, and GitHub Actions stay in separate pull requests. A major update of any one dependency is its own pull request. Transitive Go and npm dependencies move only because a direct declaration moved.

## Security fixes

Repository settings that make this contract true, and that are not expressed in the YAML file:

- Dependency graph enabled
- Dependabot alerts enabled
- Dependabot security updates enabled

A public advisory for a direct dependency in one of the three ecosystems opens a security pull request without waiting for Monday. GitHub's version-update cooldown does not apply to security updates. Security pull requests use GitHub's own cap of 10 open security pull requests, separate from the version limit above.

## What a proposal must not do

- The pull request workflow must not merge the proposal or publish an image or a chart. It runs the verify job only, with a read-only token.
- It must not close or block another dependency proposal. The version limit of 20 is there so one stuck pull request is not the only available slot. If that limit is reached, Dependabot stops opening further version proposals until one is merged or closed; that pause is reported by GitHub and is not a deletion of the proposals already open.
- It must not edit `image.digest`, `image.tag`, `api.image`, or `migration.image`.

## Automerge

`.github/workflows/dependabot-automerge.yml` runs from `main` after the `delivery` workflow completes. It squash-merges the pull request only when all of these are true: the repository is `felixZmn/Weir`, the completed run was a `pull_request`, its conclusion is `success`, its actor is `dependabot[bot]`, and the head branch starts with `dependabot/`. The pull request author must be Dependabot and the base branch must be `main`. A failed or skipped verify does not merge. This workflow does not run on the pull request token and does not use `pull_request_target`.

## After merge

A merged proposal is an ordinary push to `main`. Publication follows [delivery.md](./delivery.md). A Go or npm change that alters an image digest publishes that image. An Actions-only change is under `.github/` and publishes nothing. The merge is unmarked, so a publication increments the patch number.
