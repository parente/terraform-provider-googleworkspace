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

func TestDataSourceGroupMembers_paginatedAndDerived(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	srv.setPageSize(1)
	grp := srv.seedGroup(&directory.Group{Email: "parent@example.org"})
	srv.seedGroupMember(grp.Id, &directory.Member{Email: "alice@example.org", Role: "MEMBER", Type: "USER"})
	srv.seedGroupMember(grp.Id, &directory.Member{Email: "bob@example.org", Role: "OWNER", Type: "USER"})
	srv.seedDerivedGroupMember(grp.Id, &directory.Member{Email: "nested@example.org", Role: "MEMBER", Type: "USER"})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_group_members" "direct" {
  group_id = %q
}

data "googleworkspace_group_members" "derived" {
  group_id                   = %q
  include_derived_membership = true
}
`, testCustomerID, grp.Id, grp.Id),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_group_members.direct", "members.#", "2"),
					resource.TestCheckResourceAttr("data.googleworkspace_group_members.derived", "members.#", "3"),
				),
			},
		},
	})
}
