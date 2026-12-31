# Stabilization Fork Setup Plan

- **Date:** 2026-12-31
- **Status:** Completed
- **Maintainer:** `parente`

## Goal & Scope

Set up `parente/terraform-provider-googleworkspace` as a standalone, low-touch, **continual stabilization fork** of the archived `hashicorp/terraform-provider-googleworkspace` provider.

- **In scope:** Tracking Go, Terraform Plugin SDK, GitHub Actions, and Google Workspace API client updates so the existing 13 resources and 14 data sources keep building and working cleanly.
- **Out of scope:** New resources, new data sources, new features, or expanding Google Workspace API coverage. GitHub Issues are intentionally disabled.
- **Rollout approach:** Crawl-walk-run. Start with Dependabot auto-merge only, human-reviewed Gemini monthly maintenance PRs, and Release Please PRs gated on `vars.RELEASE_ENABLED` until the new GPG signing key is configured.
- **Catch-up upgrades:** `go.mod` and `.go-version` are intentionally left untouched during setup so the new automation performs the backlog catch-up upgrades once activated.

## Target Architecture

```mermaid
flowchart TD
    D["Dependabot (monthly, grouped, 7d cooldown)<br/>all gomod (direct + indirect) -> fix(deps):<br/>actions -> chore(deps):"] -->|"signed PR"| CI["CI Workflow<br/>Build and Lint / Validate Docs / Unit Tests"]
    CI -->|"workflow_run: success<br/>actor == dependabot[bot]"| AM["Dependabot Auto-Merge<br/>gh pr merge --auto --squash"]
    AM -->|"merges when required checks pass"| MAIN["main"]

    M["Monthly Maintenance (1x/mo + manual)<br/>deterministic 7d-cooldown Go/TF/golangci-lint bump<br/>+ conditional Gemini CLI remediation"] -->|"signed PR via create-pull-request<br/>(human review)"| MAIN

    MAIN -->|"push with fix:/feat:"| RP["Release Please<br/>opens/updates Release PR + CHANGELOG"]
    RP -->|"human merges Release PR (crawl phase)<br/>creates tag + draft release"| GATE{"vars.RELEASE_ENABLED == 'true'?"}
    GATE -->|"yes (after GPG rotation)"| REL["release.yml (workflow_call)<br/>GoReleaser build + GPG sign + publish"]
    REL --> REG["Terraform Registry sync"]
    GR["Draft release stays unpublished"]
    GATE -->|"no"| GR
```

## Key Design Invariants

- **MPL-2.0 attribution:** Retain original `Copyright (c) HashiCorp, Inc.` headers in inherited files (appending `Copyright (c) <year> Peter Parente` on modified source files), put only `Copyright (c) <year> Peter Parente` + `SPDX-License-Identifier: MPL-2.0` on new code files, keep `LICENSE` + `NOTICE` in GoReleaser zip archives, and strip copyright headers only from rendered `docs/` code blocks via `scripts/strip-doc-headers.go` so `examples/` source files retain MPL-2.0 notices.
- **100% offline test suite:** Replace all live Google Workspace acceptance tests and sweepers with an in-process `httptest.Server` mock covering `admin/directory/v1`, `groupssettings/v1`, `chromepolicy/v1`, and `gmail/v1` (with pagination and ETag/`304 Not Modified` consistency semantics), eliminating any requirement for a live Workspace test tenant.
- **Signed commits preserved on `main`:** Keep `required_signatures` enabled. Local commits are SSH-signed; Dependabot, `release-please`, and `peter-evans/create-pull-request` (`sign-commits: true`) create GitHub-signed commits. Admin bypass (`actor_id: 5`) is configured for emergency recovery only.
- **Squash-only merges (`PR_TITLE` + `COMMIT_MESSAGES`):** Repository merge settings allow squash merges only, using the PR title as the commit subject (so PR titles deterministically drive `release-please` and avoid duplicate merge-commit bullets in `CHANGELOG.md`) while keeping full branch commit messages in the squash commit body.
- **Atomic releases:** `release-please` creates draft releases (`draft: true`) so the Terraform Registry never indexes an incomplete release before GoReleaser uploads GPG-signed artifacts; `release.yml` publishes atomically via `gh release edit --draft=false`.
- **Monthly vulnerability scanning:** `govulncheck ./...` runs on the monthly cadence inside `Monthly Maintenance` (after applying cooldown-eligible Go updates, surfaced in `$GITHUB_STEP_SUMMARY` and the maintenance PR body) rather than in PR `CI`, so PRs and `Dependabot Auto-Merge` are never blocked by cooldown windows or unfixed upstream advisories.
- **7-day cooldown & deterministic-first updates:** Dependabot owns all Go module updates (direct and indirect) and GitHub Actions under a 7-day cooldown (`cooldown.default-days: 7`). `Monthly Maintenance` resolves Go, Terraform, and `golangci-lint` upgrades deterministically via `scripts/toolchain/` with the same 7-day minimum release age, runs baseline checks without invoking AI, and invokes Gemini CLI only when baseline checks fail or when `instructions` / `force_ai_audit` are passed.
- **Standards-based agent assets:** Repository skills live under `.agents/skills/` and plans under `.agents/plans/YYYYMMDD-<name>.md`; root `AGENTS.md` documents scope, commands, and pitfalls for both local agents and GitHub Actions Gemini CLI.

## Sequenced Stages

### Stage 0 — Leave GitHub Fork Network (Manual)
- Detach from archived `hashicorp/terraform-provider-googleworkspace` via GitHub Settings → Danger Zone → **Leave fork network** so future PRs and Code Search indexing live on the standalone repo.
- Confirm Terraform Registry still links to `parente/terraform-provider-googleworkspace`.

### Stage 1 — Fork Hygiene, Licensing & Docs (`chore/fork-hygiene-and-docs`)
1. `chore(license): add fork copyright notice and bundle license in goreleaser`
   - Update `LICENSE`, add `NOTICE`, update `.goreleaser.yml` (`formats: [zip]`, bundle `LICENSE.txt` and `NOTICE`, `release.mode: keep-existing`, `release.draft: true`), and ignore `.gemini/` and `gha-creds-*.json` in `.gitignore`.
2. `chore: remove upstream HashiCorp internal files`
   - Remove `CODEOWNERS`, `META.d/`, `.release/`, `.github/infra/`, `.github/vault/`, `.github/CODE_OF_CONDUCT.md`, and `.github/ISSUE_TEMPLATE.md`.
3. `docs: refresh README, contributing guide, templates, and strip doc headers`
   - Rewrite `README.md` and `.github/CONTRIBUTING.md` for continual stabilization scope (`parente/googleworkspace`, Issues disabled, migration snippet).
   - Update `templates/index.md.tmpl` and `templates/guides/upgrade_guide.md`, fix `credentials` description typo in `internal/provider/provider.go`, add `scripts/strip-doc-headers.go`, wire into `GNUmakefile`, and regenerate `docs/`.

### Stage 2 — Offline HTTP-Mock Unit Test Suite (`test/offline-mock-suite`)
1. `refactor(provider): add internal transport and retry hooks for offline testing`
   - Unexported `testTransport` on `apiClient` (propagated into `NewGmailService`), `newWithTestTransport` in `provider.go`, and `retryContextFunc` in `retry_utils.go`.
2. `test: add mock Google Workspace HTTP server and remove live sweepers`
   - Add `internal/provider/mock_server_test.go` (`TestMain` fast retry hook + stateful `httptest.Server` across all 4 APIs).
   - Delete all 8 `*_sweeper_test.go` files and `provider_no_impersonation_test.go`, remove `sweep`/`testacc` from `GNUmakefile`, and make `provider_config_test.go` 100% offline.
3. `test: replace resource acceptance tests with offline mock unit tests`
   - Rewrite all 13 `internal/provider/resource_*_test.go` files using `resource.UnitTest` against `mockWorkspaceServer`.
4. `test: replace data source acceptance tests with offline mock unit tests`
   - Rewrite all 14 `internal/provider/data_source_*_test.go` files using `resource.UnitTest` against `mockWorkspaceServer` (preserving `TestDataSourcePrivileges_flattenAndPrune`).

### Stage 3 — Hardened CI, Linter Config, Monthly Dependabot & Auto-Merge (`ci/hardened-ci-and-dependabot`)
1. `chore(lint): add explicit golangci-lint v2 configuration` (`.golangci.yml`).
2. `ci: replace test workflow with hardened CI workflow` (`.github/workflows/ci.yml` named `CI`, pinned action SHAs, no `paths-ignore`, `concurrency`, `permissions: { contents: read }`; required jobs: `Build and Lint`, `Validate Documentation`, `Unit Tests`; advisory job: `Vulnerability Check`).
3. `ci(deps): configure monthly grouped Dependabot with auto-merge` (monthly `dependabot.yml` with 7-day cooldown, grouped version/security updates, Conventional Commit prefixes; `dependabot-auto-merge.yml` using `workflow_run` on `CI`, `dependabot[bot]` guard, no PR checkout, `gh pr merge --auto --squash`).
- **Post-merge repo settings:** Enable `allow_auto_merge`, `delete_branch_on_merge`, disable Issues/Projects/Wiki, update repo description and homepage, set Actions default permissions to `read`, add Admin bypass to `main` ruleset, and create `Default branch checks` ruleset requiring the 3 CI jobs.

### Stage 4 — Release Please & Draft-to-Publish GoReleaser (`ci/release-please`)
1. `ci(release): configure release-please and wire GoReleaser workflow_call`
   - Add `.release-please-manifest.json` (`0.8.0`), `release-please-config.json` (`release-type: "go"`, `draft: true`), and `.github/workflows/release-please.yml` calling `./.github/workflows/release.yml` when `release_created == 'true' && vars.RELEASE_ENABLED == 'true'`.
   - Update `.github/workflows/release.yml` to support `workflow_call` and manual `push: tags: ['v*']` with pinned SHAs and atomic `gh release edit --draft=false`.

### Stage 5 — `AGENTS.md`, `.agents/skills/` & Monthly Gemini Maintenance (`chore/agents-and-monthly-maintenance`)
1. `docs(agents): add AGENTS.md and stabilization maintenance skills`
   - Add root `AGENTS.md` (referencing `.agents/plans/` for design history and plans) plus `.agents/skills/monthly-maintenance/SKILL.md` and `.agents/skills/docs-and-examples/SKILL.md`.
2. `ci(maintenance): add monthly Gemini CLI maintenance workflow`
   - Add `.github/workflows/monthly-maintenance.yml` using pinned `google-github-actions/run-gemini-cli` (`secrets.GEMINI_API_KEY`), deterministic post-Gemini verification, and `peter-evans/create-pull-request` (`sign-commits: true`) opening a human-reviewed PR.
3. Follow-up refinement (`ci/deterministic-toolchain-cooldown`): add stdlib-only `scripts/toolchain/` cooldown resolver (7-day minimum release age for Go, Terraform, and `golangci-lint`), expand Dependabot `gomod` to `dependency-type: "all"`, pin `terraform_version` in `ci.yml` (`generate` and `test`), align `vulncheck` to `go-version-file: "go.mod"`, and gate Gemini CLI in `monthly-maintenance.yml` to run only on failed baseline checks or explicit manual `instructions` / `force_ai_audit`.

### Stage 6 — Activation, Automated Catch-Up & First Release
1. Enable Dependabot vulnerability alerts, security updates, and version updates.
2. Add repository secret `GEMINI_API_KEY` (and optional `GEMINI_MODEL` variable).
3. Validate Dependabot's first grouped PRs auto-merge cleanly after `CI` passes.
4. Trigger `Monthly Maintenance` via `workflow_dispatch` to catch up Go, Terraform matrix, and `golangci-lint`, then review and merge.
5. Rotate GPG signing key, upload public key to Terraform Registry, update `GPG_PRIVATE_KEY` and `PASSPHRASE` secrets, set `RELEASE_ENABLED=true`, and merge the `release-please` PR to publish `v0.8.1`.

## Walk / Run Follow-Ups (Deferred)

- Auto-merge `release-please` patch Release PRs once GPG signing and Terraform Registry sync have been verified over several releases.
- Migrate Gemini CLI authentication from `GEMINI_API_KEY` to short-lived GCP Workload Identity Federation credentials.

## Progress & Deviations Log

| Stage | Status | Notes |
| --- | --- | --- |
| Stage 0 | Done | Left GitHub fork network; Terraform Registry source link verified intact. |
| Stage 1 | Done | Merged as PR #2 (`ba097cf`). GitHub kept PR numbering from pre-detachment PR #1. |
| Plan doc | Done | Merged as PR #3. Stored at `.agents/plans/20261231-stabilization-fork-setup.md` (`YYYYMMDD-<name>.md` naming). |
| Stage 2 | Done | Merged as PR #4 (69 PASS, 0 FAIL, 0 SKIP). New mock tests caught and fixed a latent nil-pointer dereference in `flattenSmtpMsa` during import. |
| Stage 3 | Done | Merged as PR #5. Applied repo settings and branch rulesets via `gh api` (kept `can_approve_pull_request_reviews: true` so GitHub Actions workflows can create PRs). |
| Stage 4 | Done | Merged as PR #6 (also fixed README Terraform Registry badge and added CI status badge). |
| Stage 5 | Done | Merged as PR #8. |
| Stage 6 | Done | Dependabot activated; PR #10 patched for `oauth2` v0.36.0 `SA1019` deprecation & merged; PR #11 added README Maintainer Runbook & merged; PR #9 rebased & auto-merged cleanly via `Dependabot Auto-Merge`. First `Monthly Maintenance` run `52993502044` succeeded and PR #12 was merged (`a1c03f2`, Go `1.27.5` + indirect updates). PR #13 (`57a7e4a`) added the deterministic 7-day cooldown resolver & conditional Gemini remediation, immediately validated by Dependabot auto-merging PR #14 (`d41e0d5`, 16 updates including indirect modules). Switched repo to squash-only merges (`PR_TITLE` + `COMMIT_MESSAGES`) and documented PR-title release semantics in PR #15 (`5106c44`). Standalone manual release action when ready: rotate GPG signing key, update `GPG_PRIVATE_KEY` / `PASSPHRASE` secrets, set `RELEASE_ENABLED=true`, and merge PR #7 (`v0.8.1`). |
| Post-setup | Done | Moved `govulncheck` from PR `CI` (`ci.yml`) into a dedicated reporting step in `monthly-maintenance.yml` (PR #16, `fa3f461`). Updated `.goreleaser.yml` with `use_existing_draft: true` and `replace_existing_artifacts: true` (PR #17, `c4d3794`). Added `# Changelog` heading and backfilled `0.8.0` notes in `CHANGELOG.md` (PR #18, `092e29c`). Published `v0.8.1` (GPG-signed, synced on Terraform Registry). Split `release-please.yml` into 3 ordered jobs so draft release tags materialize before GoReleaser and next release PRs wait until publishing completes (PR #20, `c64aa63`). Ran one-off mutation testing (`gremlins v0.10.2` + 10 targeted semantic mutants) and closed identified test gaps in `test/close-mutation-testing-gaps`. |
