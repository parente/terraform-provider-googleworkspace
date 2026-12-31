// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	directory "google.golang.org/api/admin/directory/v1"
)

func TestDataSourceGroupMember_withID(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	grp := srv.seedGroup(&directory.Group{Email: "team@example.org"})
	mbr := srv.seedGroupMember(grp.Id, &directory.Member{
		Email:            "alice@example.org",
		Role:             "MEMBER",
		Type:             "USER",
		DeliverySettings: "ALL_MAIL",
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_group_member" "test" {
  group_id  = %q
  member_id = %q
}
`, testCustomerID, grp.Id, mbr.Id),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_group_member.test", "member_id", mbr.Id),
					resource.TestCheckResourceAttr("data.googleworkspace_group_member.test", "email", "alice@example.org"),
					resource.TestCheckResourceAttr("data.googleworkspace_group_member.test", "role", "MEMBER"),
				),
			},
		},
	})
}

func TestDataSourceGroupMember_withEmail(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	grp := srv.seedGroup(&directory.Group{Email: "team@example.org"})
	mbr := srv.seedGroupMember(grp.Id, &directory.Member{
		Email:            "bob@example.org",
		Role:             "OWNER",
		Type:             "USER",
		DeliverySettings: "DAILY",
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_group_member" "test" {
  group_id = %q
  email    = "bob@example.org"
}
`, testCustomerID, grp.Id),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_group_member.test", "member_id", mbr.Id),
					resource.TestCheckResourceAttr("data.googleworkspace_group_member.test", "role", "OWNER"),
					resource.TestCheckResourceAttr("data.googleworkspace_group_member.test", "delivery_settings", "DAILY"),
				),
			},
		},
	})
}
