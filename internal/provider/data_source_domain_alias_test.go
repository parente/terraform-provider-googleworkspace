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

func TestDataSourceDomainAlias_basic(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	srv.seedDomainAlias(&directory.DomainAlias{
		DomainAliasName:  "alias.example.org",
		ParentDomainName: "example.org",
		Verified:         true,
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_domain_alias" "test" {
  domain_alias_name = "alias.example.org"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_domain_alias.test", "domain_alias_name", "alias.example.org"),
					resource.TestCheckResourceAttr("data.googleworkspace_domain_alias.test", "parent_domain_name", "example.org"),
					resource.TestCheckResourceAttr("data.googleworkspace_domain_alias.test", "verified", "true"),
				),
			},
		},
	})
}
