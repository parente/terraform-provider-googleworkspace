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

func TestDataSourceUsers_paginated(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	srv.setPageSize(1)
	srv.seedUser(&directory.User{
		PrimaryEmail: "alice@example.org",
		Name:         &directory.UserName{GivenName: "Alice", FamilyName: "One"},
	})
	srv.seedUser(&directory.User{
		PrimaryEmail: "bob@example.org",
		Name:         &directory.UserName{GivenName: "Bob", FamilyName: "Two"},
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_users" "test" {}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_users.test", "users.#", "2"),
					resource.TestCheckResourceAttr("data.googleworkspace_users.test", "users.0.primary_email", "alice@example.org"),
					resource.TestCheckResourceAttr("data.googleworkspace_users.test", "users.1.primary_email", "bob@example.org"),
				),
			},
		},
	})
}
