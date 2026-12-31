// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"google.golang.org/api/groupssettings/v1"
)

func TestDataSourceGroupSettings_basic(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	srv.seedGroupSettings(&groupssettings.Groups{
		Email:                "settings@example.org",
		WhoCanJoin:           "INVITED_CAN_JOIN",
		AllowExternalMembers: "true",
		IsArchived:           "true",
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_group_settings" "test" {
  email = "settings@example.org"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_group_settings.test", "email", "settings@example.org"),
					resource.TestCheckResourceAttr("data.googleworkspace_group_settings.test", "who_can_join", "INVITED_CAN_JOIN"),
					resource.TestCheckResourceAttr("data.googleworkspace_group_settings.test", "allow_external_members", "true"),
					resource.TestCheckResourceAttr("data.googleworkspace_group_settings.test", "is_archived", "true"),
				),
			},
		},
	})
}
