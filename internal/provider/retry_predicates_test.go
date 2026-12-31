// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"errors"
	"strconv"
	"testing"

	"google.golang.org/api/googleapi"
)

func TestIsCommonRetryableErrorCode_retryableErrorCode(t *testing.T) {
	codes := []int{500, 502, 503}
	for _, code := range codes {
		code := code
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			err := googleapi.Error{
				Code: code,
				Body: "some text describing error",
			}
			isRetryable, _ := isCommonRetryableErrorCode(&err)
			if !isRetryable {
				t.Errorf("Error not detected as retryable")
			}
		})
	}
}

func TestIsCommonRetryableErrorCode_otherError(t *testing.T) {
	err := googleapi.Error{
		Code: 404,
		Body: "Some unretryable issue",
	}
	isRetryable, _ := isCommonRetryableErrorCode(&err)
	if isRetryable {
		t.Errorf("Error incorrectly detected as retryable")
	}
	if retryable, _ := isCommonRetryableErrorCode(errors.New("plain error")); retryable {
		t.Errorf("Non-googleapi error incorrectly detected as retryable")
	}
}

func TestIsCommonRetryableErrorCode_loginRequired(t *testing.T) {
	retryable, _ := isCommonRetryableErrorCode(&googleapi.Error{
		Code: 401,
		Body: "Login Required",
	})
	if !retryable {
		t.Errorf("401 Login Required not detected as retryable")
	}

	retryable, _ = isCommonRetryableErrorCode(&googleapi.Error{
		Code: 401,
		Body: "Invalid Credentials",
	})
	if retryable {
		t.Errorf("401 Invalid Credentials incorrectly detected as retryable")
	}
}

func TestIsOperationReadQuotaError_quotaExceeded(t *testing.T) {
	err := googleapi.Error{
		Code: 403,
		Body: "Request rate higher than configured., quotaExceeded",
	}
	isRetryable, _ := isRateLimitExceeded(&err)
	if !isRetryable {
		t.Errorf("Error not detected as retryable")
	}
}

func TestIsOperationReadQuotaError_nonRetryable(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"403 without quotaExceeded", &googleapi.Error{Code: 403, Body: "Forbidden"}},
		{"404", &googleapi.Error{Code: 404, Body: "Not Found"}},
		{"non-googleapi error", errors.New("plain error")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if retryable, _ := isRateLimitExceeded(tc.err); retryable {
				t.Errorf("%s incorrectly detected as rate limit error", tc.name)
			}
		})
	}
}

func TestIsOperationReadQuotaError_rateLimitExceeded(t *testing.T) {
	err := googleapi.Error{
		Code: 429,
		Body: "Rate Limit Exceeded., rateLimitExceeded",
	}
	isRetryable, _ := isRateLimitExceeded(&err)
	if !isRetryable {
		t.Errorf("Error not detected as retryable")
	}
}

func TestGoogle404Error(t *testing.T) {
	gerr := googleapi.Error{
		Code:    404,
		Message: "notfound",
	}
	err := &gerr

	expected := true

	if isNotFound(err) != expected {
		t.Error("Failed: The error should have been detected as 404")
	}
}

func TestGoogleNot404Error(t *testing.T) {
	gerr := googleapi.Error{
		Code:    200,
		Message: "notfound",
	}
	err := &gerr

	expected := false

	if isNotFound(err) != expected {
		t.Error("Failed: The error was detected as a 404 but should not have been")
	}
}
