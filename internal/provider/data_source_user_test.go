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

func TestDataSourceUser_withID(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	usr := srv.seedUser(&directory.User{
		PrimaryEmail: "alice@example.org",
		Name:         &directory.UserName{GivenName: "Alice", FamilyName: "Smith"},
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_user" "test" {
  id = %q
}
`, testCustomerID, usr.Id),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_user.test", "id", usr.Id),
					resource.TestCheckResourceAttr("data.googleworkspace_user.test", "primary_email", "alice@example.org"),
					resource.TestCheckResourceAttr("data.googleworkspace_user.test", "name.0.full_name", "Alice Smith"),
				),
			},
		},
	})
}

func TestDataSourceUser_withEmail(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	usr := srv.seedUser(&directory.User{
		PrimaryEmail: "bob@example.org",
		Name:         &directory.UserName{GivenName: "Bob", FamilyName: "Jones"},
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_user" "test" {
  primary_email = "bob@example.org"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_user.test", "id", usr.Id),
					resource.TestCheckResourceAttr("data.googleworkspace_user.test", "name.0.full_name", "Bob Jones"),
				),
			},
		},
	})
}
