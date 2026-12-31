// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func writeFixtureRepo(t *testing.T, dotGo, goMod, dotTF, dotLint string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".go-version"), []byte(dotGo), 0o644); err != nil {
		t.Fatalf("writing .go-version: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatalf("writing go.mod: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".terraform-version"), []byte(dotTF), 0o644); err != nil {
		t.Fatalf("writing .terraform-version: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".golangci-lint-version"), []byte(dotLint), 0o644); err != nil {
		t.Fatalf("writing .golangci-lint-version: %v", err)
	}
	return dir
}

func TestParseAndCompareSemver(t *testing.T) {
	t.Parallel()

	valid := []struct {
		in   string
		want semver
	}{
		{"1.27.5", semver{1, 27, 5}},
		{"go1.27.0", semver{1, 27, 0}},
		{"v2.16.0", semver{2, 16, 0}},
		{"1.26", semver{1, 26, 0}},
	}
	for _, tc := range valid {
		got, ok := parseSemver(tc.in)
		if !ok || got != tc.want {
			t.Errorf("parseSemver(%q) = (%v, %v), want (%v, true)", tc.in, got, ok, tc.want)
		}
	}

	invalid := []string{"1.28rc1", "1.17.0-alpha1", "~> v2", "1.2.3+build", "1.2.3.4", "1.17.*", ""}
	for _, in := range invalid {
		if got, ok := parseSemver(in); ok {
			t.Errorf("parseSemver(%q) = (%v, true), want false", in, got)
		}
	}

	if compareSemver(semver{1, 27, 4}, semver{1, 27, 5}) != -1 {
		t.Error("expected 1.27.4 < 1.27.5")
	}
	if compareSemver(semver{1, 27, 5}, semver{1, 27, 4}) != 1 {
		t.Error("expected 1.27.5 > 1.27.4")
	}
	if compareSemver(semver{1, 26, 9}, semver{1, 27, 0}) != -1 {
		t.Error("expected 1.26.9 < 1.27.0")
	}
	if compareSemver(semver{0, 9, 9}, semver{1, 0, 0}) != -1 {
		t.Error("expected 0.9.9 < 1.0.0")
	}
	if compareSemver(semver{1, 27, 5}, semver{1, 27, 5}) != 0 {
		t.Error("expected 1.27.5 == 1.27.5")
	}
	if compareSemver(semver{2, 0, 0}, semver{1, 99, 99}) != 1 {
		t.Error("expected 2.0.0 > 1.99.99")
	}

	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	if !isEligible(now.AddDate(0, 0, -7), now, 7) {
		t.Error("expected release exactly 7 days old to be eligible")
	}
	if isEligible(now.AddDate(0, 0, -7).Add(time.Second), now, 7) {
		t.Error("expected release 1s newer than 7 days to be ineligible")
	}
	if isEligible(time.Time{}, now, 7) {
		t.Error("expected zero timestamp to be ineligible")
	}
}

func TestResolve_CooldownAndOrdering(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	var goCommitCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/dl/":
			_ = json.NewEncoder(w).Encode([]goDLRelease{
				{Version: "go1.28rc1", Stable: false},
				{Version: "go1.27.6", Stable: true},
				{Version: "go1.27.5", Stable: true},
				{Version: "go1.27.4", Stable: true},
			})
		case "/repos/golang/go/commits/go1.27.6":
			goCommitCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"commit": map[string]any{
					"committer": map[string]any{"date": now.AddDate(0, 0, -3).Format(time.RFC3339)},
				},
			})
		case "/repos/golang/go/commits/go1.27.5":
			goCommitCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"commit": map[string]any{
					"committer": map[string]any{"date": now.AddDate(0, 0, -10).Format(time.RFC3339)},
				},
			})
		case "/v1/releases/terraform":
			_ = json.NewEncoder(w).Encode([]hashicorpRelease{
				{Version: "1.17.5-beta1", IsPrerelease: true, TimestampCreated: now.AddDate(0, 0, -30)},
				{Version: "2.0.0", IsPrerelease: false, TimestampCreated: now.AddDate(0, 0, -30)},
				{Version: "1.17.4", IsPrerelease: false, TimestampCreated: now.AddDate(0, 0, -2)},
				{Version: "1.16.7", IsPrerelease: false, TimestampCreated: now.AddDate(0, 0, -14)},
				{Version: "1.17.3", IsPrerelease: false, TimestampCreated: now.AddDate(0, 0, -15)},
			})
		case "/repos/golangci/golangci-lint/releases":
			_ = json.NewEncoder(w).Encode([]githubRelease{
				{TagName: "v3.0.0", PublishedAt: now.AddDate(0, 0, -30)},
				{TagName: "v2.17.0", Draft: true, PublishedAt: now.AddDate(0, 0, -20)},
				{TagName: "v2.17.0-rc1", Prerelease: true, PublishedAt: now.AddDate(0, 0, -20)},
				{TagName: "v2.16.1", PublishedAt: now.AddDate(0, 0, -5)},
				{TagName: "v2.16.0", PublishedAt: now.AddDate(0, 0, -10)},
			})
		default:
			http.NotFound(w, req)
		}
	}))
	t.Cleanup(srv.Close)

	repo := writeFixtureRepo(t, "1.24.6\n", "module example.com/test\n\ngo 1.26.0\n", "1.17.2\n", "v2.14.0\n")
	r := &resolver{
		httpClient:          srv.Client(),
		now:                 func() time.Time { return now },
		goDLURL:             srv.URL + "/dl/?mode=json&include=all",
		githubAPIBaseURL:    srv.URL,
		hashicorpAPIBaseURL: srv.URL,
	}

	got, err := r.resolveAll(context.Background(), repo, 7, targetOverrides{})
	if err != nil {
		t.Fatalf("resolveAll error: %v", err)
	}

	if goCommitCalls.Load() != 2 {
		t.Errorf("expected exactly 2 Go commit lookups, got %d", goCommitCalls.Load())
	}
	if got.Go.Target != "1.27.5" || !got.Go.Changed || got.Go.ReleaseDate != "2026-12-21" {
		t.Errorf("unexpected Go result: %+v", got.Go)
	}
	if got.Terraform.Target != "1.17.3" || !got.Terraform.Changed || got.Terraform.ReleaseDate != "2026-12-16" {
		t.Errorf("unexpected Terraform result: %+v", got.Terraform)
	}
	if got.GolangciLint.Target != "v2.16.0" || !got.GolangciLint.Changed || got.GolangciLint.ReleaseDate != "2026-12-21" {
		t.Errorf("unexpected golangci-lint result: %+v", got.GolangciLint)
	}
	if !got.HasToolchainUpdates {
		t.Error("expected HasToolchainUpdates = true")
	}
}

func TestResolve_NoDowngradeAndGoSync(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/dl/":
			_ = json.NewEncoder(w).Encode([]goDLRelease{
				{Version: "go1.26.1", Stable: true},
				{Version: "go1.25.9", Stable: true},
			})
		case "/repos/golang/go/commits/go1.26.1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"commit": map[string]any{
					"committer": map[string]any{"date": now.AddDate(0, 0, -2).Format(time.RFC3339)},
				},
			})
		case "/v1/releases/terraform":
			_ = json.NewEncoder(w).Encode([]hashicorpRelease{
				{Version: "1.16.9", IsPrerelease: false, TimestampCreated: now.AddDate(0, 0, -30)},
			})
		case "/repos/golangci/golangci-lint/releases":
			_ = json.NewEncoder(w).Encode([]githubRelease{
				{TagName: "v2.14.0", PublishedAt: now.AddDate(0, 0, -30)},
			})
		default:
			http.NotFound(w, req)
		}
	}))
	t.Cleanup(srv.Close)

	repo := writeFixtureRepo(t, "1.24.6\n", "module example.com/test\n\ngo 1.26.0\n", "1.17.2\n", "v2.14.0\n")
	r := &resolver{
		httpClient:          srv.Client(),
		now:                 func() time.Time { return now },
		goDLURL:             srv.URL + "/dl/?mode=json&include=all",
		githubAPIBaseURL:    srv.URL,
		hashicorpAPIBaseURL: srv.URL,
	}

	got, err := r.resolveAll(context.Background(), repo, 7, targetOverrides{})
	if err != nil {
		t.Fatalf("resolveAll error: %v", err)
	}

	if got.Go.Target != "1.26.0" {
		t.Errorf("Go target = %q, want 1.26.0 (must not downgrade)", got.Go.Target)
	}
	if !got.Go.Changed {
		t.Error("expected Go.Changed = true to sync .go-version from 1.24.6 to 1.26.0")
	}
	if got.Terraform.Target != "1.17.2" || got.Terraform.Changed {
		t.Errorf("unexpected Terraform result: %+v (want target 1.17.2, changed false)", got.Terraform)
	}
	if got.GolangciLint.Target != "v2.14.0" || got.GolangciLint.Changed {
		t.Errorf("unexpected golangci-lint result: %+v", got.GolangciLint)
	}
}

func TestReadCurrentVersions_Errors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		removeFile  string
		dotTF       string
		dotLint     string
		errContains string
	}{
		{
			name:        "missing terraform version file",
			removeFile:  ".terraform-version",
			dotTF:       "1.17.3\n",
			dotLint:     "v2.14.0\n",
			errContains: ".terraform-version",
		},
		{
			name:        "invalid terraform version",
			dotTF:       "1.17.*\n",
			dotLint:     "v2.14.0\n",
			errContains: "invalid Terraform version",
		},
		{
			name:        "missing golangci-lint version file",
			removeFile:  ".golangci-lint-version",
			dotTF:       "1.17.3\n",
			dotLint:     "v2.14.0\n",
			errContains: ".golangci-lint-version",
		},
		{
			name:        "invalid golangci-lint version",
			dotTF:       "1.17.3\n",
			dotLint:     "not-a-semver\n",
			errContains: "invalid golangci-lint version",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := writeFixtureRepo(t, "1.27.5\n", "module example.com/test\n\ngo 1.27.5\n", tc.dotTF, tc.dotLint)
			if tc.removeFile != "" {
				if err := os.Remove(filepath.Join(repo, tc.removeFile)); err != nil {
					t.Fatalf("removing %s: %v", tc.removeFile, err)
				}
			}
			_, err := readCurrentVersions(repo)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.errContains)
			}
			if !strings.Contains(err.Error(), tc.errContains) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.errContains)
			}
		})
	}
}

func TestApplyUpdates(t *testing.T) {
	t.Parallel()

	t.Run("full update", func(t *testing.T) {
		t.Parallel()

		goMod := "module example.com/test\n\ngo 1.26.0\n\ntoolchain go1.26.2\n\nrequire ()\n"
		repo := writeFixtureRepo(t, "1.24.6\n", goMod, "1.17.2\n", "v2.14.0\n")

		res := result{
			Go: toolResult{
				Current: "1.26.0",
				Target:  "1.27.5",
				Changed: true,
			},
			Terraform: toolResult{
				Current: "1.17.2",
				Target:  "1.17.4",
				Changed: true,
			},
			GolangciLint: toolResult{
				Current: "v2.14.0",
				Target:  "v2.16.0",
				Changed: true,
			},
			HasToolchainUpdates: true,
		}

		if err := applyUpdates(repo, res); err != nil {
			t.Fatalf("applyUpdates error: %v", err)
		}

		dotGo, err := os.ReadFile(filepath.Join(repo, ".go-version"))
		if err != nil {
			t.Fatalf("reading .go-version: %v", err)
		}
		if string(dotGo) != "1.27.5\n" {
			t.Errorf(".go-version = %q, want %q", string(dotGo), "1.27.5\n")
		}

		updatedGoMod, err := os.ReadFile(filepath.Join(repo, "go.mod"))
		if err != nil {
			t.Fatalf("reading go.mod: %v", err)
		}
		wantGoMod := "module example.com/test\n\ngo 1.27.5\n\nrequire ()\n"
		if string(updatedGoMod) != wantGoMod {
			t.Errorf("go.mod =\n%q\nwant:\n%q", string(updatedGoMod), wantGoMod)
		}

		dotTF, err := os.ReadFile(filepath.Join(repo, ".terraform-version"))
		if err != nil {
			t.Fatalf("reading .terraform-version: %v", err)
		}
		if string(dotTF) != "1.17.4\n" {
			t.Errorf(".terraform-version = %q, want %q", string(dotTF), "1.17.4\n")
		}

		dotLint, err := os.ReadFile(filepath.Join(repo, ".golangci-lint-version"))
		if err != nil {
			t.Fatalf("reading .golangci-lint-version: %v", err)
		}
		if string(dotLint) != "v2.16.0\n" {
			t.Errorf(".golangci-lint-version = %q, want %q", string(dotLint), "v2.16.0\n")
		}

		if _, err := os.Stat(filepath.Join(repo, ".github", "workflows", "ci.yml")); !os.IsNotExist(err) {
			t.Errorf("expected ci.yml not to be created/modified, stat err = %v", err)
		}
	})

	t.Run("partial update touches only changed file", func(t *testing.T) {
		t.Parallel()

		goMod := "module example.com/test\n\ngo 1.27.5\n"
		repo := writeFixtureRepo(t, "1.27.5\n", goMod, "1.17.3\n", "v2.14.0\n")

		res := result{
			Go: toolResult{
				Current: "1.27.5",
				Target:  "1.27.5",
				Changed: false,
			},
			Terraform: toolResult{
				Current: "1.17.3",
				Target:  "1.17.3",
				Changed: false,
			},
			GolangciLint: toolResult{
				Current: "v2.14.0",
				Target:  "v2.16.0",
				Changed: true,
			},
			HasToolchainUpdates: true,
		}

		if err := applyUpdates(repo, res); err != nil {
			t.Fatalf("applyUpdates error: %v", err)
		}

		dotGo, err := os.ReadFile(filepath.Join(repo, ".go-version"))
		if err != nil || string(dotGo) != "1.27.5\n" {
			t.Errorf(".go-version = %q (err %v), want unchanged 1.27.5\\n", string(dotGo), err)
		}
		updatedGoMod, err := os.ReadFile(filepath.Join(repo, "go.mod"))
		if err != nil || string(updatedGoMod) != goMod {
			t.Errorf("go.mod = %q (err %v), want unchanged %q", string(updatedGoMod), err, goMod)
		}
		dotTF, err := os.ReadFile(filepath.Join(repo, ".terraform-version"))
		if err != nil || string(dotTF) != "1.17.3\n" {
			t.Errorf(".terraform-version = %q (err %v), want unchanged 1.17.3\\n", string(dotTF), err)
		}
		dotLint, err := os.ReadFile(filepath.Join(repo, ".golangci-lint-version"))
		if err != nil || string(dotLint) != "v2.16.0\n" {
			t.Errorf(".golangci-lint-version = %q (err %v), want v2.16.0\\n", string(dotLint), err)
		}
	})
}

func TestWriteGithubOutputAndSummary(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	outPath := filepath.Join(dir, "github_output")

	res := result{
		Go: toolResult{
			Current:       "1.26.0",
			CurrentDetail: "go.mod: 1.26.0, .go-version: 1.24.6",
			Target:        "1.27.5",
			Changed:       true,
			ReleaseDate:   "2026-12-08",
		},
		Terraform: toolResult{
			Current:     "1.17.3",
			Target:      "1.17.3",
			Changed:     false,
			ReleaseDate: "2026-12-02",
		},
		GolangciLint: toolResult{
			Current:     "v2.14.0",
			Target:      "v2.16.0",
			Changed:     true,
			ReleaseDate: "2026-12-09",
		},
		HasToolchainUpdates: true,
	}

	if err := writeGitHubOutput(outPath, res); err != nil {
		t.Fatalf("writeGitHubOutput error: %v", err)
	}

	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("reading github_output: %v", err)
	}
	out := string(raw)
	for _, want := range []string{
		"current_go=1.26.0\n",
		"target_go=1.27.5\n",
		"go_changed=true\n",
		"go_release_date=2026-12-08\n",
		"current_terraform=1.17.3\n",
		"target_terraform=1.17.3\n",
		"terraform_changed=false\n",
		"terraform_release_date=2026-12-02\n",
		"current_golangci_lint=v2.14.0\n",
		"target_golangci_lint=v2.16.0\n",
		"golangci_lint_changed=true\n",
		"golangci_lint_release_date=2026-12-09\n",
		"has_toolchain_updates=true\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("github_output missing %q:\n%s", want, out)
		}
	}

	summary := formatMarkdownSummary(res, 7)
	for _, want := range []string{
		"Cooldown policy: **7 days**",
		"**Go:** `1.26.0` (go.mod: 1.26.0, .go-version: 1.24.6) -> `1.27.5` (released 2026-12-08)",
		"**Terraform (CI):** `1.17.3` (unchanged) (released 2026-12-02)",
		"**golangci-lint (CI):** `v2.14.0` -> `v2.16.0` (released 2026-12-09)",
	} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary missing %q:\n%s", want, summary)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestResolveAll_ValidationAndOverrides(t *testing.T) {
	t.Parallel()

	repo := writeFixtureRepo(t, "1.27.5\n", "module example.com/test\n\ngo 1.27.5\n", "1.17.2\n", "v2.14.0\n")
	r := &resolver{
		httpClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				t.Errorf("unexpected HTTP call to %s", req.URL)
				return &http.Response{StatusCode: http.StatusInternalServerError, Body: http.NoBody, Request: req}, nil
			}),
		},
	}

	if _, err := r.resolveAll(context.Background(), repo, -1, targetOverrides{}); err == nil {
		t.Error("expected error for cooldownDays = -1")
	}

	partials := []targetOverrides{
		{goVersion: "1.27.5"},
		{goVersion: "1.27.5", terraformVersion: "1.17.3"},
		{terraformVersion: "1.17.3", golangciVersion: "v2.16.0"},
	}
	for _, ov := range partials {
		if _, err := r.resolveAll(context.Background(), repo, 7, ov); err == nil {
			t.Errorf("expected error for partial overrides %+v", ov)
		}
	}

	invalids := []targetOverrides{
		{goVersion: "not-a-semver", terraformVersion: "1.17.3", golangciVersion: "v2.16.0"},
		{goVersion: "1.27.5", terraformVersion: "1.17.*", golangciVersion: "v2.16.0"},
		{goVersion: "1.27.5", terraformVersion: "1.17.3", golangciVersion: "bad"},
	}
	for _, ov := range invalids {
		if _, err := r.resolveAll(context.Background(), repo, 7, ov); err == nil {
			t.Errorf("expected error for invalid overrides %+v", ov)
		}
	}

	// Ensure full valid overrides perform zero HTTP requests.
	r.httpClient = nil
	got, err := r.resolveAll(context.Background(), repo, 7, targetOverrides{
		goVersion:            "go1.27.5",
		goReleaseDate:        "2026-12-08",
		terraformVersion:     "1.17.3",
		terraformReleaseDate: "2026-12-02",
		golangciVersion:      "2.16.0",
		golangciReleaseDate:  "2026-12-09",
	})
	if err != nil {
		t.Fatalf("resolveAll with full overrides failed: %v", err)
	}
	if got.Go.Changed {
		t.Errorf("expected Go.Changed = false, got %+v", got.Go)
	}
	if !got.Terraform.Changed || got.Terraform.Target != "1.17.3" {
		t.Errorf("expected Terraform changed -> 1.17.3, got %+v", got.Terraform)
	}
	if !got.GolangciLint.Changed || got.GolangciLint.Target != "v2.16.0" {
		t.Errorf("expected golangci-lint changed -> v2.16.0, got %+v", got.GolangciLint)
	}
	if !got.HasToolchainUpdates {
		t.Error("expected HasToolchainUpdates = true")
	}
}

func TestRun_EndToEndOfflineOverrides(t *testing.T) {
	t.Parallel()

	repo := writeFixtureRepo(t, "1.26.0\n", "module example.com/test\n\ngo 1.26.0\n", "1.17.2\n", "v2.14.0\n")
	outPath := filepath.Join(t.TempDir(), "github_output")
	summaryPath := filepath.Join(t.TempDir(), "summary.md")

	var stdout bytes.Buffer
	err := run([]string{
		"--repo-root=" + repo,
		"--cooldown-days=7",
		"--apply",
		"--target-go=1.27.5",
		"--target-terraform=1.17.3",
		"--target-golangci-lint=v2.16.0",
		"--go-release-date=2026-12-08",
		"--github-output=" + outPath,
		"--summary-file=" + summaryPath,
		"--json",
	}, &stdout)
	if err != nil {
		t.Fatalf("run error: %v", err)
	}

	var got result
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON stdout %q: %v", stdout.String(), err)
	}
	if !got.Go.Changed || !got.Terraform.Changed || !got.GolangciLint.Changed || !got.HasToolchainUpdates {
		t.Errorf("unexpected run result: %+v", got)
	}

	dotGo, err := os.ReadFile(filepath.Join(repo, ".go-version"))
	if err != nil || string(dotGo) != "1.27.5\n" {
		t.Errorf(".go-version = %q (err %v), want 1.27.5\\n", string(dotGo), err)
	}
	dotTF, err := os.ReadFile(filepath.Join(repo, ".terraform-version"))
	if err != nil || string(dotTF) != "1.17.3\n" {
		t.Errorf(".terraform-version = %q (err %v), want 1.17.3\\n", string(dotTF), err)
	}
	dotLint, err := os.ReadFile(filepath.Join(repo, ".golangci-lint-version"))
	if err != nil || string(dotLint) != "v2.16.0\n" {
		t.Errorf(".golangci-lint-version = %q (err %v), want v2.16.0\\n", string(dotLint), err)
	}
	summary, err := os.ReadFile(summaryPath)
	if err != nil || !strings.Contains(string(summary), "released 2026-12-08") {
		t.Errorf("unexpected summary file %q (err %v)", string(summary), err)
	}
	ghOut, err := os.ReadFile(outPath)
	if err != nil || !strings.Contains(string(ghOut), "target_golangci_lint=v2.16.0\n") {
		t.Errorf("unexpected github output file %q (err %v)", string(ghOut), err)
	}
}
