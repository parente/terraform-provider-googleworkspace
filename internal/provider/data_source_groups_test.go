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

func TestDataSourceGroups_paginated(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	srv.setPageSize(1)
	srv.seedGroup(&directory.Group{Email: "alpha@example.org", Name: "Alpha"})
	srv.seedGroup(&directory.Group{Email: "beta@example.org", Name: "Beta"})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_groups" "test" {}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_groups.test", "groups.#", "2"),
					resource.TestCheckResourceAttr("data.googleworkspace_groups.test", "groups.0.email", "alpha@example.org"),
					resource.TestCheckResourceAttr("data.googleworkspace_groups.test", "groups.1.email", "beta@example.org"),
				),
			},
		},
	})
}
