// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestResourceGroupMember_basicAndUpdate(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_group" "test" {
  email = "team@example.org"
}

resource "googleworkspace_group_member" "test" {
  group_id = googleworkspace_group.test.id
  email    = "member@example.org"
  role     = "MEMBER"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group_member.test", "email", "member@example.org"),
					resource.TestCheckResourceAttr("googleworkspace_group_member.test", "role", "MEMBER"),
					resource.TestCheckResourceAttr("googleworkspace_group_member.test", "delivery_settings", "ALL_MAIL"),
					resource.TestCheckResourceAttr("googleworkspace_group_member.test", "status", "ACTIVE"),
				),
			},
			{
				ResourceName:            "googleworkspace_group_member.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_group" "test" {
  email = "team@example.org"
}

resource "googleworkspace_group_member" "test" {
  group_id          = googleworkspace_group.test.id
  email             = "member@example.org"
  role              = "MANAGER"
  delivery_settings = "DAILY"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group_member.test", "role", "MANAGER"),
					resource.TestCheckResourceAttr("googleworkspace_group_member.test", "delivery_settings", "DAILY"),
				),
			},
			{
				ResourceName:            "googleworkspace_group_member.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
		},
	})
}
