// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestResourceGmailSendAsAlias_basicAndUpdate(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		CheckDestroy:      srv.checkDestroyed,
		Steps: []resource.TestStep{
			{
				Config: testResourceGmailSendAsAliasBasicConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_gmail_send_as_alias.test", "primary_email", "alice@example.org"),
					resource.TestCheckResourceAttr("googleworkspace_gmail_send_as_alias.test", "send_as_email", "alias@example.org"),
					resource.TestCheckResourceAttr("googleworkspace_gmail_send_as_alias.test", "display_name", "Alice Alias"),
					resource.TestCheckResourceAttr("googleworkspace_gmail_send_as_alias.test", "verification_status", "accepted"),
				),
			},
			{
				ResourceName:      "googleworkspace_gmail_send_as_alias.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testResourceGmailSendAsAliasSMTPConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("googleworkspace_gmail_send_as_alias.test", "display_name", "Alice Updated"),
					resource.TestCheckResourceAttr("googleworkspace_gmail_send_as_alias.test", "reply_to_address", "reply@example.org"),
					resource.TestCheckResourceAttr("googleworkspace_gmail_send_as_alias.test", "signature", "<b>Alice</b>"),
					resource.TestCheckResourceAttr("googleworkspace_gmail_send_as_alias.test", "smtp_msa.0.host", "smtp.example.org"),
					resource.TestCheckResourceAttr("googleworkspace_gmail_send_as_alias.test", "smtp_msa.0.port", "587"),
					resource.TestCheckResourceAttr("googleworkspace_gmail_send_as_alias.test", "smtp_msa.0.security_mode", "starttls"),
				),
			},
			{
				ResourceName:            "googleworkspace_gmail_send_as_alias.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"smtp_msa.0.username", "smtp_msa.0.password"},
			},
		},
	})
}

func testResourceGmailSendAsAliasBasicConfig() string {
	return fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_gmail_send_as_alias" "test" {
  primary_email = "alice@example.org"
  send_as_email = "alias@example.org"
  display_name  = "Alice Alias"
}
`, testCustomerID)
}

func testResourceGmailSendAsAliasSMTPConfig() string {
	return fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

resource "googleworkspace_gmail_send_as_alias" "test" {
  primary_email    = "alice@example.org"
  send_as_email    = "alias@example.org"
  display_name     = "Alice Updated"
  reply_to_address = "reply@example.org"
  signature        = "<b>Alice</b>"
  is_default       = true

  smtp_msa {
    host          = "smtp.example.org"
    port          = 587
    username      = "smtp-user"
    password      = "smtp-pass"
    security_mode = "starttls"
  }
}
`, testCustomerID)
}
