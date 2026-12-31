// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestResourceGroupMembers_lifecycle(t *testing.T) {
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
  email = "members-group@example.org"
}

resource "googleworkspace_group_members" "test" {
  group_id = googleworkspace_group.test.id

  members {
    email = "alice@example.org"
    role  = "MEMBER"
  }
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group_members.test", "members.#", "1"),
				),
			},
			{
				ResourceName:      "googleworkspace_group_members.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_group" "test" {
  email = "members-group@example.org"
}

resource "googleworkspace_group_members" "test" {
  group_id = googleworkspace_group.test.id

  members {
    email = "alice@example.org"
    role  = "OWNER"
  }

  members {
    email = "bob@example.org"
    role  = "MEMBER"
  }
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group_members.test", "members.#", "2"),
				),
			},
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_group" "test" {
  email = "members-group@example.org"
}

resource "googleworkspace_group_members" "test" {
  group_id = googleworkspace_group.test.id
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group_members.test", "members.#", "0"),
				),
			},
			{
				ResourceName:      "googleworkspace_group_members.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
