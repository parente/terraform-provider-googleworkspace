---
page_title: "Migration Guide"
subcategory: ""
description: |-
  Guide to migrating Terraform configurations and state from hashicorp/googleworkspace to parente/googleworkspace.
---

# Migrating from `hashicorp/googleworkspace` to `parente/googleworkspace`

HashiCorp archived `hashicorp/terraform-provider-googleworkspace` and no longer publishes updates or releases. `parente/googleworkspace` is a drop-in continual stabilization fork that preserves the existing 13 resources, 14 data sources, and schemas.

## Migration Steps

1. Update your `required_providers` block to use `parente/googleworkspace`:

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

2. Replace the provider source address in your Terraform state:

```shell
terraform state replace-provider hashicorp/googleworkspace parente/googleworkspace
```

3. Re-initialize Terraform and verify your plan shows no unintended changes:

```shell
terraform init -upgrade
terraform plan
```
