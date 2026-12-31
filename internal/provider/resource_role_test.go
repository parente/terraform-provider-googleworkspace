// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestResourceRole_basicAndUpdate(t *testing.T) {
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

resource "googleworkspace_role" "test" {
  name        = "custom-reader"
  description = "Read-only role"

  privileges {
    service_id     = "00haapch16h1ysv"
    privilege_name = "USERS_RETRIEVE"
  }
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_role.test", "name", "custom-reader"),
					resource.TestCheckResourceAttr("googleworkspace_role.test", "description", "Read-only role"),
					resource.TestCheckResourceAttr("googleworkspace_role.test", "privileges.#", "1"),
				),
			},
			{
				ResourceName:            "googleworkspace_role.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_role" "test" {
  name        = "custom-reader"
  description = "Updated read-only role"

  privileges {
    service_id     = "00haapch16h1ysv"
    privilege_name = "USERS_RETRIEVE"
  }

  privileges {
    service_id     = "00haapch16h1ysv"
    privilege_name = "GROUPS_RETRIEVE"
  }
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_role.test", "description", "Updated read-only role"),
					resource.TestCheckResourceAttr("googleworkspace_role.test", "privileges.#", "2"),
				),
			},
			{
				ResourceName:            "googleworkspace_role.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
		},
	})
}
