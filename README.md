# Terraform Provider Google Workspace

[![Terraform Registry](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fregistry.terraform.io%2Fv1%2Fproviders%2Fparente%2Fgoogleworkspace&query=%24.version&prefix=v&label=terraform%20registry&color=7B42BC)](https://registry.terraform.io/providers/parente/googleworkspace/latest)
[![Releases](https://img.shields.io/github/v/release/parente/terraform-provider-googleworkspace)](https://github.com/parente/terraform-provider-googleworkspace/releases)
[![CI](https://github.com/parente/terraform-provider-googleworkspace/actions/workflows/ci.yml/badge.svg)](https://github.com/parente/terraform-provider-googleworkspace/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/parente/terraform-provider-googleworkspace)](https://github.com/parente/terraform-provider-googleworkspace/blob/main/LICENSE)

This provider manages domains, users, groups, org units, roles, schemas, Chrome policies, and Gmail send-as aliases in Google Workspace using Terraform.

## About & Maintenance Scope

`parente/terraform-provider-googleworkspace` is an independent, **continual stabilization fork** of the archived [`hashicorp/terraform-provider-googleworkspace`](https://github.com/hashicorp/terraform-provider-googleworkspace) repository.

- **In scope:** Tracking Go, Terraform Plugin SDK, GitHub Actions, and Google Workspace API client updates so existing resources and data sources continue building and working cleanly.
- **Out of scope:** New resources, new data sources, new features, or expanding Google Workspace API coverage.
- **Issues:** GitHub Issues are intentionally disabled on this repository. See [CONTRIBUTING.md](.github/CONTRIBUTING.md) if you need context on the maintenance scope.

This project is not affiliated with, endorsed by, or supported by HashiCorp, Inc. or Google LLC.

## Using the Provider

Configure the provider source as `parente/googleworkspace`:

```terraform
terraform {
  required_providers {
    googleworkspace = {
      source  = "parente/googleworkspace"
      version = "~> 0.8"
    }
  }
}
```

See the [provider documentation on the Terraform Registry](https://registry.terraform.io/providers/parente/googleworkspace/latest/docs) for authentication setup, resources, and data sources.

## Migrating from `hashicorp/googleworkspace`

If you are migrating an existing Terraform configuration from the archived HashiCorp provider:

1. Update `source` in `required_providers` from `"hashicorp/googleworkspace"` to `"parente/googleworkspace"`.
2. Update your state file:

```shell
terraform state replace-provider hashicorp/googleworkspace parente/googleworkspace
terraform init -upgrade
```

See the [migration guide](docs/guides/migration_guide.md) for additional details.

## Development

### Prerequisites

- [Go](https://go.dev/dl/) (version specified in [`.go-version`](.go-version) and [`go.mod`](go.mod))
- [Terraform](https://developer.hashicorp.com/terraform/install) (version specified in [`.terraform-version`](.terraform-version), for `make generate` documentation generation)
- [golangci-lint](https://golangci-lint.run/) (version specified in [`.golangci-lint-version`](.golangci-lint-version), for `make lint`)

### Common Commands

```shell
make build      # Check formatting and install the provider binary
make fmt        # Format all Go files with gofmt -w -s .
make fmtcheck   # Verify Go formatting
make lint       # Run golangci-lint across ./...
make test       # Run unit tests
make generate   # Format examples, regenerate docs/, and strip license headers from rendered code blocks
```

## Maintainer Runbook

### What Runs Automatically

- **1st of each month:** `CI` runs a scheduled drift check, and Dependabot opens grouped PRs (`github-actions` as `chore(deps):`, all direct and indirect `gomod` updates as `fix(deps):`, both with a 7-day cooldown). Security updates open immediately without cooldown. Green Dependabot PRs merge automatically via `Dependabot Auto-Merge`.
- **3rd of each month (or manual dispatch):** `Monthly Maintenance` deterministically resolves Go, Terraform, and `golangci-lint` upgrades that are at least 7 days old via `scripts/toolchain/`, applies them, and runs `make fmtcheck`, `make lint`, idempotent `make generate`, `make test`, and `govulncheck` (recording vulnerability results in the workflow summary and PR description). If the baseline checks pass (and no manual `instructions` or `force_ai_audit` input is given), it opens a signed PR (`chore/monthly-maintenance`) with no AI invocation. Gemini CLI (`GEMINI_API_KEY`) runs only to remediate failing checks or handle explicit manual instructions/audits.
- **On `fix:` / `feat:` merges to `main`:** `Release Please` opens or updates a rolling Release PR (`chore(main): release X.Y.Z`) with updated `CHANGELOG.md`.
- **Squash-only merges:** The repository enforces squash-only merges using `PR_TITLE` as the commit subject and `COMMIT_MESSAGES` in the body, so PR titles drive `release-please` versioning and `CHANGELOG.md` entries while full branch commit messages stay preserved in git history.

### Monthly Checklist (in order)

1. **Check Dependabot PRs (usually hands-off):** Green PRs merge automatically. If one fails `CI` (for example, due to an upstream deprecation), push a fix commit to it and merge it, or trigger `Monthly Maintenance` with instructions to remediate it.
2. **Review & merge `Monthly Maintenance` PR (if open):** Inspect the deterministic toolchain summary, diff, and Gemini remediation summary (if invoked). Because `GITHUB_TOKEN`-created PRs do not auto-trigger `CI`, approve the pending workflow runs in the GitHub PR UI so `CI` runs before merging.
3. **Review & merge `Release Please` PR (when ready to publish):** Confirm `CHANGELOG.md` and the version bump. GoReleaser only builds, GPG-signs, and publishes when repository variable `RELEASE_ENABLED` is `true` and valid `GPG_PRIVATE_KEY` / `PASSPHRASE` secrets are configured (otherwise the release stays a draft). Once published, the Terraform Registry syncs automatically.
4. **Periodic housekeeping:** Review `govulncheck` output in the `Monthly Maintenance` workflow summary or PR description (if an urgent Go stdlib patch needs immediate pickup, dispatch `Monthly Maintenance` with `cooldown_days: "0"`), rotate `GEMINI_API_KEY` and GPG signing keys as needed, and track follow-ups in [`.agents/plans/`](.agents/plans/).

## License & Attribution

This repository is licensed under the [Mozilla Public License Version 2.0 (MPL-2.0)](LICENSE). See [NOTICE](NOTICE) for full provenance and attribution details.

- Originally created and maintained by HashiCorp, Inc. at [`hashicorp/terraform-provider-googleworkspace`](https://github.com/hashicorp/terraform-provider-googleworkspace) (archived).
- Special recognition to Chase and the contributors of [`DeviaVir/terraform-provider-gsuite`](https://github.com/DeviaVir/terraform-provider-gsuite), which originally inspired the upstream provider.
