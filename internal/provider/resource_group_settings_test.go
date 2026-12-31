// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestResourceGroupSettings_basicAndUpdate(t *testing.T) {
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

resource "googleworkspace_group" "test" {
  email = "settings-group@example.org"
}

resource "googleworkspace_group_settings" "test" {
  email = googleworkspace_group.test.email
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group_settings.test", "email", "settings-group@example.org"),
					resource.TestCheckResourceAttr("googleworkspace_group_settings.test", "is_archived", "false"),
				),
			},
			{
				ResourceName:      "googleworkspace_group_settings.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_group" "test" {
  email = "settings-group@example.org"
}

resource "googleworkspace_group_settings" "test" {
  email                   = googleworkspace_group.test.email
  who_can_join            = "INVITED_CAN_JOIN"
  who_can_view_membership = "ALL_MANAGERS_CAN_VIEW"
  is_archived             = true
  allow_external_members  = true
  who_can_contact_owner   = "ALL_OWNERS_CAN_CONTACT"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group_settings.test", "who_can_join", "INVITED_CAN_JOIN"),
					resource.TestCheckResourceAttr("googleworkspace_group_settings.test", "who_can_view_membership", "ALL_MANAGERS_CAN_VIEW"),
					resource.TestCheckResourceAttr("googleworkspace_group_settings.test", "is_archived", "true"),
					resource.TestCheckResourceAttr("googleworkspace_group_settings.test", "allow_external_members", "true"),
					resource.TestCheckResourceAttr("googleworkspace_group_settings.test", "who_can_contact_owner", "ALL_OWNERS_CAN_CONTACT"),
				),
			},
			{
				ResourceName:      "googleworkspace_group_settings.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
