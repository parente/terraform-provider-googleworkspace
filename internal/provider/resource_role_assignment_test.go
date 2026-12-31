// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	directory "google.golang.org/api/admin/directory/v1"
)

func TestResourceRoleAssignment_basic(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	srv.seedRole(&directory.Role{RoleId: 42, RoleName: "_GROUPS_ADMIN_ROLE"})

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
  primary_email = "role-user@example.org"
  password      = "secretpassword"

  name {
    family_name = "Scott"
    given_name  = "Michael"
  }
}

data "googleworkspace_role" "test" {
  name = "_GROUPS_ADMIN_ROLE"
}

resource "googleworkspace_role_assignment" "test" {
  role_id     = data.googleworkspace_role.test.id
  assigned_to = googleworkspace_user.test.id
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_role_assignment.test", "scope_type", "CUSTOMER"),
					resource.TestCheckResourceAttr("googleworkspace_role_assignment.test", "role_id", "42"),
				),
			},
			{
				ResourceName:            "googleworkspace_role_assignment.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
		},
	})
}

func TestResourceRoleAssignment_orgUnitInvalid(t *testing.T) {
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

resource "googleworkspace_role" "test" {
  name = "ou-role"
  privileges {
    service_id     = "00haapch16h1ysv"
    privilege_name = "USERS_RETRIEVE"
  }
}

resource "googleworkspace_role_assignment" "test" {
  role_id     = googleworkspace_role.test.id
  assigned_to = "usr-123"
  scope_type  = "ORG_UNIT"
}
`, testCustomerID),
				ExpectError: regexp.MustCompile("Attribute cannot be empty"),
			},
		},
	})
}

func TestResourceRoleAssignment_orgUnit(t *testing.T) {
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

resource "googleworkspace_org_unit" "test" {
  name                 = "role-ou"
  parent_org_unit_path = "/"
}

resource "googleworkspace_role" "test" {
  name = "ou-role"
  privileges {
    service_id     = "00haapch16h1ysv"
    privilege_name = "USERS_RETRIEVE"
  }
}

resource "googleworkspace_role_assignment" "test" {
  role_id     = googleworkspace_role.test.id
  assigned_to = "usr-123"
  scope_type  = "ORG_UNIT"
  org_unit_id = googleworkspace_org_unit.test.id
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_role_assignment.test", "scope_type", "ORG_UNIT"),
				),
			},
			{
				ResourceName:            "googleworkspace_role_assignment.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
		},
	})
}
