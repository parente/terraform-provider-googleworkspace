// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestResourceDomainAlias_basic(t *testing.T) {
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

resource "googleworkspace_domain_alias" "test" {
  domain_alias_name  = "alias.example.org"
  parent_domain_name = "example.org"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_domain_alias.test", "domain_alias_name", "alias.example.org"),
					resource.TestCheckResourceAttr("googleworkspace_domain_alias.test", "parent_domain_name", "example.org"),
					resource.TestCheckResourceAttr("googleworkspace_domain_alias.test", "verified", "true"),
				),
			},
			{
				ResourceName:      "googleworkspace_domain_alias.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
