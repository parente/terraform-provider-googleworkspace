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

func TestDataSourceOrgUnit_withOrgUnitID(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	ou := srv.seedOrgUnit(&directory.OrgUnit{
		Name:              "engineering",
		Description:       "Engineering OU",
		ParentOrgUnitPath: "/",
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_org_unit" "test" {
  org_unit_id = %q
}
`, testCustomerID, ou.OrgUnitId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_org_unit.test", "org_unit_id", ou.OrgUnitId),
					resource.TestCheckResourceAttr("data.googleworkspace_org_unit.test", "name", "engineering"),
					resource.TestCheckResourceAttr("data.googleworkspace_org_unit.test", "org_unit_path", "/engineering"),
				),
			},
		},
	})
}

func TestDataSourceOrgUnit_withOrgUnitPath(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	ou := srv.seedOrgUnit(&directory.OrgUnit{
		Name:              "sales",
		Description:       "Sales OU",
		ParentOrgUnitPath: "/",
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_org_unit" "test" {
  org_unit_path = "/sales"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_org_unit.test", "org_unit_id", ou.OrgUnitId),
					resource.TestCheckResourceAttr("data.googleworkspace_org_unit.test", "name", "sales"),
				),
			},
		},
	})
}
