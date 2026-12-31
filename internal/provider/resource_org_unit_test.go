// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestResourceOrgUnit_basicAndUpdate(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		CheckDestroy:      srv.checkDestroyed,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_org_unit" "test" {
  name                 = "engineering"
  description          = "Engineering department"
  parent_org_unit_path = "/"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_org_unit.test", "name", "engineering"),
					resource.TestCheckResourceAttr("googleworkspace_org_unit.test", "org_unit_path", "/engineering"),
					resource.TestCheckResourceAttr("googleworkspace_org_unit.test", "block_inheritance", "false"),
				),
			},
			{
				ResourceName:            "googleworkspace_org_unit.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_org_unit" "test" {
  name                 = "platform"
  description          = "Platform engineering"
  parent_org_unit_path = "/"
  block_inheritance    = true
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_org_unit.test", "name", "platform"),
					resource.TestCheckResourceAttr("googleworkspace_org_unit.test", "description", "Platform engineering"),
					resource.TestCheckResourceAttr("googleworkspace_org_unit.test", "org_unit_path", "/platform"),
					resource.TestCheckResourceAttr("googleworkspace_org_unit.test", "block_inheritance", "true"),
				),
			},
			{
				ResourceName:            "googleworkspace_org_unit.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
		},
	})
}
