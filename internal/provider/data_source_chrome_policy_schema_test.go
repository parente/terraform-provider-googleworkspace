// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestDataSourceChromePolicySchema_basic(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_chrome_policy_schema" "test" {
  schema_name = "chrome.users.MaxConnectionsPerProxy"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_chrome_policy_schema.test", "schema_name", "chrome.users.MaxConnectionsPerProxy"),
					resource.TestCheckResourceAttr("data.googleworkspace_chrome_policy_schema.test", "policy_description", "Sets maximum connections per proxy."),
					resource.TestCheckResourceAttr("data.googleworkspace_chrome_policy_schema.test", "support_uri", "https://support.google.com/chrome/a/answer/1"),
					resource.TestCheckResourceAttr("data.googleworkspace_chrome_policy_schema.test", "definition.#", "1"),
					resource.TestCheckResourceAttr("data.googleworkspace_chrome_policy_schema.test", "notices.#", "1"),
					resource.TestCheckResourceAttrSet("data.googleworkspace_chrome_policy_schema.test", "field_descriptions"),
				),
			},
		},
	})
}
