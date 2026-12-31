// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestResourceUser_basicAndImport(t *testing.T) {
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

resource "googleworkspace_user" "test" {
  primary_email = "dwight@example.org"
  password      = "34819d7beeabb9260a5c854bc85b3e44"
  hash_function = "MD5"

  name {
    family_name = "Schrute"
    given_name  = "Dwight"
  }
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_user.test", "primary_email", "dwight@example.org"),
					resource.TestCheckResourceAttr("googleworkspace_user.test", "name.0.full_name", "Dwight Schrute"),
				),
			},
			{
				ResourceName:            "googleworkspace_user.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag", "password", "hash_function"},
			},
			{
				ResourceName:            "googleworkspace_user.test",
				ImportState:             true,
				ImportStateId:           "dwight@example.org",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag", "password", "hash_function"},
			},
		},
	})
}

func TestResourceUser_noPassword(t *testing.T) {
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

resource "googleworkspace_user" "test" {
  primary_email = "nopass@example.org"

  name {
    family_name = "User"
    given_name  = "NoPass"
  }
}
`, testCustomerID),
				ExpectError: regexp.MustCompile("Password is required"),
			},
		},
	})
}

func TestResourceUser_aliasesAdminAndCustomSchemas(t *testing.T) {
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

resource "googleworkspace_schema" "birthday" {
  schema_name = "birthday"

  fields {
    field_name = "birthday"
    field_type = "DATE"
  }

  fields {
    field_name   = "favorite_numbers"
    field_type   = "INT64"
    multi_valued = true
  }
}

resource "googleworkspace_org_unit" "test" {
  name                 = "admins"
  parent_org_unit_path = "/"
}

resource "googleworkspace_user" "test" {
  primary_email = "admin@example.org"
  password      = "secretpassword"
  is_admin      = true
  aliases       = ["alias1@example.org", "alias2@example.org"]

  name {
    family_name = "Admin"
    given_name  = "Super"
  }

  custom_schemas {
    schema_name = googleworkspace_schema.birthday.schema_name
    schema_values = {
      "birthday"         = jsonencode("1980-01-20")
      "favorite_numbers" = jsonencode([1, 2, 3])
    }
  }
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_user.test", "is_admin", "true"),
					resource.TestCheckResourceAttr("googleworkspace_user.test", "aliases.#", "2"),
					resource.TestCheckResourceAttr("googleworkspace_user.test", "org_unit_path", "/"),
					resource.TestCheckResourceAttr("googleworkspace_user.test", "custom_schemas.#", "1"),
					resource.TestCheckResourceAttr("googleworkspace_user.test", "custom_schemas.0.schema_name", "birthday"),
				),
			},
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_schema" "birthday" {
  schema_name = "birthday"

  fields {
    field_name = "birthday"
    field_type = "DATE"
  }

  fields {
    field_name   = "favorite_numbers"
    field_type   = "INT64"
    multi_valued = true
  }
}

resource "googleworkspace_org_unit" "test" {
  name                 = "admins"
  parent_org_unit_path = "/"
}

resource "googleworkspace_user" "test" {
  primary_email = "admin@example.org"
  password      = "secretpassword"
  is_admin      = false
  aliases       = ["alias1@example.org"]
  org_unit_path = googleworkspace_org_unit.test.org_unit_path

  name {
    family_name = "Admin"
    given_name  = "Former"
  }

  custom_schemas {
    schema_name = googleworkspace_schema.birthday.schema_name
    schema_values = {
      "birthday"         = jsonencode("1981-02-21")
      "favorite_numbers" = jsonencode([4, 5])
    }
  }
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_user.test", "is_admin", "false"),
					resource.TestCheckResourceAttr("googleworkspace_user.test", "aliases.#", "1"),
					resource.TestCheckResourceAttr("googleworkspace_user.test", "org_unit_path", "/admins"),
					resource.TestCheckResourceAttr("googleworkspace_user.test", "name.0.full_name", "Former Admin"),
				),
			},
			{
				ResourceName:            "googleworkspace_user.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag", "password", "hash_function"},
			},
		},
	})
}
