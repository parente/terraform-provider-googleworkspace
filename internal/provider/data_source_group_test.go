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

func TestDataSourceGroup_withID(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	grp := srv.seedGroup(&directory.Group{
		Email:       "sales@example.org",
		Name:        "Sales",
		Description: "Sales team",
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_group" "test" {
  id = %q
}
`, testCustomerID, grp.Id),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_group.test", "id", grp.Id),
					resource.TestCheckResourceAttr("data.googleworkspace_group.test", "email", "sales@example.org"),
					resource.TestCheckResourceAttr("data.googleworkspace_group.test", "name", "Sales"),
				),
			},
		},
	})
}

func TestDataSourceGroup_withEmail(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	grp := srv.seedGroup(&directory.Group{
		Email:       "eng@example.org",
		Name:        "Engineering",
		Description: "Engineering team",
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_group" "test" {
  email = "eng@example.org"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_group.test", "id", grp.Id),
					resource.TestCheckResourceAttr("data.googleworkspace_group.test", "name", "Engineering"),
				),
			},
		},
	})
}
