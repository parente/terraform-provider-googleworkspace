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

See the [upgrade guide](docs/guides/upgrade_guide.md) for additional details.

## Development

### Prerequisites

- [Go](https://go.dev/dl/) (version specified in [`.go-version`](.go-version) and [`go.mod`](go.mod))
- [Terraform](https://developer.hashicorp.com/terraform/install) (for `make generate` documentation generation)
- [golangci-lint](https://golangci-lint.run/) (for `make lint`)

### Common Commands

```shell
make build      # Check formatting and install the provider binary
make fmt        # Format all Go files with gofmt -w -s .
make fmtcheck   # Verify Go formatting
make lint       # Run golangci-lint across ./...
make test       # Run unit tests
make generate   # Format examples, regenerate docs/, and strip license headers from rendered code blocks
```

## License & Attribution

This repository is licensed under the [Mozilla Public License Version 2.0 (MPL-2.0)](LICENSE). See [NOTICE](NOTICE) for full provenance and attribution details.

- Originally created and maintained by HashiCorp, Inc. at [`hashicorp/terraform-provider-googleworkspace`](https://github.com/hashicorp/terraform-provider-googleworkspace) (archived).
- Special recognition to Chase and the contributors of [`DeviaVir/terraform-provider-gsuite`](https://github.com/DeviaVir/terraform-provider-gsuite), which originally inspired the upstream provider.
