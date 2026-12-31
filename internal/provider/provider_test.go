// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
)

const testFakeCredentialsPath = "./test-data/fake-creds.json"

func TestProvider(t *testing.T) {
	if err := New("dev")().InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

// checkDiags will check to see if any of the diags have type error, and if so, they will return the first
// error. It will print warnings until it hits an error.
func checkDiags(diags diag.Diagnostics) error {
	if diags.HasError() {
		for _, d := range diags {
			if d.Severity == diag.Error {
				return fmt.Errorf("Error: %s (%s)", d.Summary, d.Detail)
			}

			fmt.Println("Warning: ", d.Detail)
		}
	}

	return nil
}
