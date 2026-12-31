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

func TestDataSourceSchema_withID(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	sc := srv.seedSchema(&directory.Schema{
		SchemaName: "birthday",
		Fields: []*directory.SchemaFieldSpec{
			{FieldName: "birthday", FieldType: "DATE"},
		},
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_schema" "test" {
  schema_id = %q
}
`, testCustomerID, sc.SchemaId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_schema.test", "schema_id", sc.SchemaId),
					resource.TestCheckResourceAttr("data.googleworkspace_schema.test", "schema_name", "birthday"),
					resource.TestCheckResourceAttr("data.googleworkspace_schema.test", "fields.#", "1"),
				),
			},
		},
	})
}

func TestDataSourceSchema_withName(t *testing.T) {
	t.Parallel()

	srv := newMockWorkspaceServer(t)
	sc := srv.seedSchema(&directory.Schema{
		SchemaName: "employee",
		Fields: []*directory.SchemaFieldSpec{
			{FieldName: "badge", FieldType: "STRING"},
		},
	})

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: newMockProviderFactories(srv),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "googleworkspace" {
  customer_id = %q
}

data "googleworkspace_schema" "test" {
  schema_name = "employee"
}
`, testCustomerID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.googleworkspace_schema.test", "schema_id", sc.SchemaId),
					resource.TestCheckResourceAttr("data.googleworkspace_schema.test", "fields.#", "1"),
				),
			},
		},
	})
}
