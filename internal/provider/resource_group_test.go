// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestResourceGroup_basic(t *testing.T) {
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

resource "googleworkspace_group" "test" {
  email = "sales@example.org"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group.test", "email", "sales@example.org"),
					resource.TestCheckResourceAttr("googleworkspace_group.test", "admin_created", "true"),
				),
			},
			{
				ResourceName:            "googleworkspace_group.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
		},
	})
}

func TestResourceGroup_fullAndAliases(t *testing.T) {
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

resource "googleworkspace_group" "test" {
  email       = "eng@example.org"
  name        = "Engineering"
  description = "Engineering group"
  aliases     = ["engineering@example.org", "dev@example.org"]
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group.test", "name", "Engineering"),
					resource.TestCheckResourceAttr("googleworkspace_group.test", "aliases.#", "2"),
				),
			},
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_group" "test" {
  email       = "eng@example.org"
  name        = "Engineering Updated"
  description = "Updated description"
  aliases     = ["engineering@example.org"]
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group.test", "name", "Engineering Updated"),
					resource.TestCheckResourceAttr("googleworkspace_group.test", "description", "Updated description"),
					resource.TestCheckResourceAttr("googleworkspace_group.test", "aliases.#", "1"),
					resource.TestCheckResourceAttr("googleworkspace_group.test", "aliases.0", "engineering@example.org"),
				),
			},
			{
				ResourceName:            "googleworkspace_group.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"etag"},
			},
		},
	})
}

func TestResourceGroup_outOfBandDeleteDrift(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	var firstID string

	config := fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_group" "test" {
  email = "drift@example.org"
  name  = "Drift Group"
}
`, testCustomerID)

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		CheckDestroy:      srv.checkDestroyed,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources["googleworkspace_group.test"]
					if !ok {
						return fmt.Errorf("can't find group resource: googleworkspace_group.test")
					}
					firstID = rs.Primary.ID
					return nil
				},
			},
			{
				PreConfig: func() {
					srv.deleteGroup(firstID)
				},
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_group.test", "email", "drift@example.org"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources["googleworkspace_group.test"]
						if !ok {
							return fmt.Errorf("can't find recreated group resource: googleworkspace_group.test")
						}
						if rs.Primary.ID == firstID {
							return fmt.Errorf("expected group to be recreated with a new ID after 404 drift, still got %q", firstID)
						}
						return nil
					},
				),
			},
		},
	})
}
