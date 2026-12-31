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

func TestDataSourceRole_paginated(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	srv.setPageSize(1)
	srv.seedRole(&directory.Role{RoleId: 10, RoleName: "_GROUPS_ADMIN_ROLE", IsSystemRole: true})
	srv.seedRole(&directory.Role{RoleId: 20, RoleName: "_USER_MANAGEMENT_ADMIN_ROLE", IsSystemRole: true})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_role" "test" {
  name = "_USER_MANAGEMENT_ADMIN_ROLE"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_role.test", "id", "20"),
					resource.TestCheckResourceAttr("data.googleworkspace_role.test", "name", "_USER_MANAGEMENT_ADMIN_ROLE"),
					resource.TestCheckResourceAttr("data.googleworkspace_role.test", "is_system_role", "true"),
				),
			},
		},
	})
}
