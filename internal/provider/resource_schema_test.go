// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestResourceSchema_basic(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		CheckDestroy:      srv.checkDestroyed,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_schema" "test" {
  schema_name = "birthday"

  fields {
    field_name = "birthday"
    field_type = "DATE"
  }
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_schema.test", "schema_name", "birthday"),
					resource.TestCheckResourceAttr("googleworkspace_schema.test", "fields.#", "1"),
				),
			},
			{
				ResourceName:            "googleworkspace_schema.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag", "fields.0.etag"},
			},
		},
	})
}

func TestResourceSchema_fullAndUpdate(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		CheckDestroy:      srv.checkDestroyed,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_schema" "test" {
  schema_name  = "details"
  display_name = "schema test full"

  fields {
    field_name       = "birthday"
    field_type       = "DATE"
    read_access_type = "ADMINS_AND_SELF"
  }

  fields {
    field_name   = "favorite_numbers"
    field_type   = "INT64"
    multi_valued = true

    numeric_indexing_spec {
      min_value = 1.0
      max_value = 10.5
    }
  }
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_schema.test", "display_name", "schema test full"),
					resource.TestCheckResourceAttr("googleworkspace_schema.test", "fields.1.numeric_indexing_spec.0.max_value", "10.5"),
				),
			},
			{
				ResourceName:            "googleworkspace_schema.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag", "fields.0.etag", "fields.1.etag"},
			},
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_schema" "test" {
  schema_name  = "details"
  display_name = "schema test full update"

  fields {
    field_name = "birthday"
    field_type = "DATE"
  }

  fields {
    field_name   = "favorite_numbers"
    field_type   = "INT64"
    multi_valued = true

    numeric_indexing_spec {
      min_value = 1.0
      max_value = 13.2
    }
  }
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_schema.test", "display_name", "schema test full update"),
					resource.TestCheckResourceAttr("googleworkspace_schema.test", "fields.1.numeric_indexing_spec.0.max_value", "13.2"),
				),
			},
			{
				ResourceName:            "googleworkspace_schema.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag", "fields.0.etag", "fields.1.etag"},
			},
		},
	})
}
