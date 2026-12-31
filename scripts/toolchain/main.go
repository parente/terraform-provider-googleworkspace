// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultCooldownDays        = 7
	defaultGoDLURL             = "https://go.dev/dl/?mode=json&include=all"
	defaultGitHubAPIBaseURL    = "https://api.github.com"
	defaultHashiCorpAPIBaseURL = "https://api.releases.hashicorp.com"
	maxGoCommitLookups         = 20
	httpUserAgent              = "terraform-provider-googleworkspace-toolchain"
)

var (
	goModDirectiveRe     = regexp.MustCompile(`^go\s+([0-9]+\.[0-9]+(?:\.[0-9]+)?)\s*$`)
	goModToolchainRe     = regexp.MustCompile(`^toolchain\s+go\S+\s*$`)
	terraformVersionRe   = regexp.MustCompile(`^(\s*terraform_version:\s*)"?([^"\s#]+)"?(.*)$`)
	actionVersionLineRe  = regexp.MustCompile(`^(\s*version:\s*)"?(v?[0-9]+\.[0-9]+\.[0-9]+)"?(.*)$`)
	golangciActionMarker = "uses: golangci/golangci-lint-action@"
)

type semver struct {
	major int
	minor int
	patch int
}

func (s semver) String() string {
	return fmt.Sprintf("%d.%d.%d", s.major, s.minor, s.patch)
}

func parseSemver(raw string) (semver, bool) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "go")
	s = strings.TrimPrefix(s, "v")
	if s == "" || strings.ContainsAny(s, "-+") {
		return semver{}, false
	}

	parts := strings.Split(s, ".")
	if len(parts) != 2 && len(parts) != 3 {
		return semver{}, false
	}

	nums := [3]int{}
	for i, part := range parts {
		if part == "" {
			return semver{}, false
		}
		for _, r := range part {
			if r < '0' || r > '9' {
				return semver{}, false
			}
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return semver{}, false
		}
		nums[i] = n
	}

	return semver{major: nums[0], minor: nums[1], patch: nums[2]}, true
}

func parseTerraformFloor(raw string) (semver, bool) {
	s := strings.TrimSpace(raw)
	if strings.HasSuffix(s, ".*") {
		base := strings.TrimSuffix(s, ".*")
		if strings.Count(base, ".") != 1 {
			return semver{}, false
		}
		return parseSemver(base)
	}
	return parseSemver(s)
}

func compareSemver(a, b semver) int {
	if a.major != b.major {
		if a.major < b.major {
			return -1
		}
		return 1
	}
	if a.minor != b.minor {
		if a.minor < b.minor {
			return -1
		}
		return 1
	}
	if a.patch != b.patch {
		if a.patch < b.patch {
			return -1
		}
		return 1
	}
	return 0
}

func isEligible(publishedAt, now time.Time, cooldownDays int) bool {
	if publishedAt.IsZero() {
		return false
	}
	cutoff := now.Add(-time.Duration(cooldownDays) * 24 * time.Hour)
	return !publishedAt.After(cutoff)
}

type toolResult struct {
	Current       string `json:"current"`
	CurrentDetail string `json:"current_detail,omitempty"`
	Target        string `json:"target"`
	Changed       bool   `json:"changed"`
	ReleaseDate   string `json:"release_date,omitempty"`
}

type result struct {
	Go                  toolResult `json:"go"`
	Terraform           toolResult `json:"terraform"`
	GolangciLint        toolResult `json:"golangci_lint"`
	HasToolchainUpdates bool       `json:"has_toolchain_updates"`
}

type currentVersions struct {
	goModRaw          string
	dotGoRaw          string
	goFloor           semver
	goFloorRaw        string
	terraformRaw      []string
	terraformFloor    semver
	terraformFloorRaw string
	golangciRaw       string
	golangciFloor     semver
}

type resolver struct {
	httpClient          *http.Client
	now                 func() time.Time
	goDLURL             string
	githubAPIBaseURL    string
	hashicorpAPIBaseURL string
	githubToken         string
}

func newResolver() *resolver {
	return &resolver{
		httpClient:          &http.Client{Timeout: 30 * time.Second},
		now:                 func() time.Time { return time.Now().UTC() },
		goDLURL:             defaultGoDLURL,
		githubAPIBaseURL:    defaultGitHubAPIBaseURL,
		hashicorpAPIBaseURL: defaultHashiCorpAPIBaseURL,
		githubToken:         strings.TrimSpace(os.Getenv("GITHUB_TOKEN")),
	}
}

func (r *resolver) getJSON(ctx context.Context, url string, githubAPI bool, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("creating request for %s: %w", url, err)
	}
	req.Header.Set("User-Agent", httpUserAgent)
	if githubAPI {
		req.Header.Set("Accept", "application/vnd.github+json")
		if r.githubToken != "" {
			req.Header.Set("Authorization", "Bearer "+r.githubToken)
		}
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("fetching %s: %w", url, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("GET %s returned HTTP %d: %s", url, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("decoding JSON from %s: %w", url, err)
	}
	return nil
}

func readCurrentVersions(repoRoot string) (currentVersions, error) {
	var cur currentVersions

	dotGoBytes, err := os.ReadFile(filepath.Join(repoRoot, ".go-version"))
	if err != nil {
		return cur, fmt.Errorf("reading .go-version: %w", err)
	}
	cur.dotGoRaw = strings.TrimSpace(string(dotGoBytes))
	dotGoVer, ok := parseSemver(cur.dotGoRaw)
	if !ok {
		return cur, fmt.Errorf("invalid Go version in .go-version: %q", cur.dotGoRaw)
	}

	goModBytes, err := os.ReadFile(filepath.Join(repoRoot, "go.mod"))
	if err != nil {
		return cur, fmt.Errorf("reading go.mod: %w", err)
	}
	foundGoMod := false
	for _, line := range strings.Split(string(goModBytes), "\n") {
		trimmed := strings.TrimSpace(line)
		if m := goModDirectiveRe.FindStringSubmatch(trimmed); m != nil {
			cur.goModRaw = m[1]
			foundGoMod = true
			break
		}
	}
	if !foundGoMod {
		return cur, errors.New("could not find go directive in go.mod")
	}
	goModVer, ok := parseSemver(cur.goModRaw)
	if !ok {
		return cur, fmt.Errorf("invalid Go version in go.mod: %q", cur.goModRaw)
	}

	if compareSemver(dotGoVer, goModVer) > 0 {
		cur.goFloor = dotGoVer
		cur.goFloorRaw = cur.dotGoRaw
	} else {
		cur.goFloor = goModVer
		cur.goFloorRaw = cur.goModRaw
	}

	ciBytes, err := os.ReadFile(filepath.Join(repoRoot, ".github", "workflows", "ci.yml"))
	if err != nil {
		return cur, fmt.Errorf("reading .github/workflows/ci.yml: %w", err)
	}
	ciLines := strings.Split(string(ciBytes), "\n")

	for _, line := range ciLines {
		if m := terraformVersionRe.FindStringSubmatch(line); m != nil {
			raw := m[2]
			v, ok := parseTerraformFloor(raw)
			if !ok {
				return cur, fmt.Errorf("invalid terraform_version in ci.yml: %q", raw)
			}
			cur.terraformRaw = append(cur.terraformRaw, raw)
			if len(cur.terraformRaw) == 1 || compareSemver(v, cur.terraformFloor) > 0 {
				cur.terraformFloor = v
				cur.terraformFloorRaw = raw
			}
		}
	}
	if len(cur.terraformRaw) == 0 {
		return cur, errors.New("could not find terraform_version in .github/workflows/ci.yml")
	}

	lintLineIdx, lintVer, err := findGolangciLintVersionLine(ciLines)
	if err != nil {
		return cur, err
	}
	if lintLineIdx < 0 {
		return cur, errors.New("could not find golangci/golangci-lint-action version in .github/workflows/ci.yml")
	}
	cur.golangciRaw = lintVer
	golangciVer, ok := parseSemver(lintVer)
	if !ok {
		return cur, fmt.Errorf("invalid golangci-lint version in ci.yml: %q", lintVer)
	}
	cur.golangciFloor = golangciVer

	return cur, nil
}

func leadingSpaces(s string) int {
	n := 0
	for n < len(s) && s[n] == ' ' {
		n++
	}
	return n
}

func findGolangciLintVersionLine(lines []string) (int, string, error) {
	for i, line := range lines {
		if !strings.Contains(line, golangciActionMarker) {
			continue
		}
		usesIndent := leadingSpaces(line)
		stepIndent := usesIndent
		if trimmed := strings.TrimLeft(line, " "); strings.HasPrefix(trimmed, "- ") {
			stepIndent = usesIndent
		} else if usesIndent >= 2 {
			stepIndent = usesIndent - 2
		}

		for j := i + 1; j < len(lines); j++ {
			next := lines[j]
			trimmed := strings.TrimSpace(next)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			indent := leadingSpaces(next)
			if indent < usesIndent || (indent == stepIndent && strings.HasPrefix(trimmed, "- ")) {
				break
			}
			if m := actionVersionLineRe.FindStringSubmatch(next); m != nil {
				return j, m[2], nil
			}
		}
		return -1, "", errors.New("found golangci/golangci-lint-action step without a pinned version line")
	}
	return -1, "", nil
}

type goDLRelease struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
}

type githubCommitResp struct {
	Commit struct {
		Committer struct {
			Date time.Time `json:"date"`
		} `json:"committer"`
		Author struct {
			Date time.Time `json:"date"`
		} `json:"author"`
	} `json:"commit"`
}

type hashicorpRelease struct {
	Version          string    `json:"version"`
	IsPrerelease     bool      `json:"is_prerelease"`
	TimestampCreated time.Time `json:"timestamp_created"`
}

type githubRelease struct {
	TagName     string    `json:"tag_name"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
}

type candidate struct {
	raw string
	ver semver
}

func (r *resolver) resolveGo(ctx context.Context, cur currentVersions, cooldownDays int) (string, string, error) {
	var releases []goDLRelease
	if err := r.getJSON(ctx, r.goDLURL, false, &releases); err != nil {
		return "", "", err
	}

	seen := make(map[semver]struct{})
	var candidates []candidate
	for _, rel := range releases {
		if !rel.Stable {
			continue
		}
		raw := strings.TrimPrefix(strings.TrimSpace(rel.Version), "go")
		v, ok := parseSemver(raw)
		if !ok {
			continue
		}
		if _, exists := seen[v]; exists {
			continue
		}
		seen[v] = struct{}{}
		candidates = append(candidates, candidate{raw: raw, ver: v})
	}

	sort.Slice(candidates, func(i, j int) bool {
		return compareSemver(candidates[i].ver, candidates[j].ver) > 0
	})

	now := r.now()
	lookups := 0
	baseURL := strings.TrimRight(r.githubAPIBaseURL, "/")
	for _, cand := range candidates {
		if compareSemver(cand.ver, cur.goFloor) < 0 {
			break
		}
		if lookups >= maxGoCommitLookups {
			break
		}
		lookups++

		var commit githubCommitResp
		commitURL := fmt.Sprintf("%s/repos/golang/go/commits/go%s", baseURL, cand.raw)
		if err := r.getJSON(ctx, commitURL, true, &commit); err != nil {
			return "", "", err
		}
		publishedAt := commit.Commit.Committer.Date
		if publishedAt.IsZero() {
			publishedAt = commit.Commit.Author.Date
		}
		if isEligible(publishedAt, now, cooldownDays) {
			return cand.raw, publishedAt.UTC().Format("2006-01-02"), nil
		}
	}

	return cur.goFloorRaw, "", nil
}

func (r *resolver) resolveTerraform(ctx context.Context, cur currentVersions, cooldownDays int) (string, string, error) {
	baseURL := strings.TrimRight(r.hashicorpAPIBaseURL, "/")
	url := baseURL + "/v1/releases/terraform?limit=20"

	var releases []hashicorpRelease
	if err := r.getJSON(ctx, url, false, &releases); err != nil {
		return "", "", err
	}

	now := r.now()
	var bestVer semver
	bestRaw := ""
	bestDate := ""
	found := false

	for _, rel := range releases {
		if rel.IsPrerelease {
			continue
		}
		raw := strings.TrimSpace(rel.Version)
		v, ok := parseSemver(raw)
		if !ok || v.major != cur.terraformFloor.major {
			continue
		}
		if !isEligible(rel.TimestampCreated, now, cooldownDays) {
			continue
		}
		if compareSemver(v, cur.terraformFloor) < 0 {
			continue
		}
		if !found || compareSemver(v, bestVer) > 0 {
			found = true
			bestVer = v
			bestRaw = raw
			bestDate = rel.TimestampCreated.UTC().Format("2006-01-02")
		}
	}

	if !found {
		return cur.terraformFloorRaw, "", nil
	}
	return bestRaw, bestDate, nil
}

func (r *resolver) resolveGolangciLint(ctx context.Context, cur currentVersions, cooldownDays int) (string, string, error) {
	baseURL := strings.TrimRight(r.githubAPIBaseURL, "/")
	url := baseURL + "/repos/golangci/golangci-lint/releases?per_page=30"

	var releases []githubRelease
	if err := r.getJSON(ctx, url, true, &releases); err != nil {
		return "", "", err
	}

	now := r.now()
	var bestVer semver
	bestRaw := ""
	bestDate := ""
	found := false

	for _, rel := range releases {
		if rel.Draft || rel.Prerelease {
			continue
		}
		v, ok := parseSemver(rel.TagName)
		if !ok || v.major != cur.golangciFloor.major {
			continue
		}
		if !isEligible(rel.PublishedAt, now, cooldownDays) {
			continue
		}
		if compareSemver(v, cur.golangciFloor) < 0 {
			continue
		}
		if !found || compareSemver(v, bestVer) > 0 {
			found = true
			bestVer = v
			bestRaw = "v" + v.String()
			bestDate = rel.PublishedAt.UTC().Format("2006-01-02")
		}
	}

	if !found {
		return cur.golangciRaw, "", nil
	}
	return bestRaw, bestDate, nil
}

type targetOverrides struct {
	goVersion            string
	goReleaseDate        string
	terraformVersion     string
	terraformReleaseDate string
	golangciVersion      string
	golangciReleaseDate  string
}

func (t targetOverrides) hasAny() bool {
	return t.goVersion != "" || t.terraformVersion != "" || t.golangciVersion != ""
}

func (t targetOverrides) hasAll() bool {
	return t.goVersion != "" && t.terraformVersion != "" && t.golangciVersion != ""
}

func (r *resolver) resolveAll(ctx context.Context, repoRoot string, cooldownDays int, overrides targetOverrides) (result, error) {
	if cooldownDays < 0 {
		return result{}, fmt.Errorf("cooldown-days must be >= 0, got %d", cooldownDays)
	}
	if overrides.hasAny() && !overrides.hasAll() {
		return result{}, errors.New("when specifying target overrides, all of --target-go, --target-terraform, and --target-golangci-lint are required")
	}

	cur, err := readCurrentVersions(repoRoot)
	if err != nil {
		return result{}, err
	}

	var targetGo, goDate string
	var targetTF, tfDate string
	var targetLint, lintDate string

	if overrides.hasAll() {
		targetGo = strings.TrimPrefix(strings.TrimSpace(overrides.goVersion), "go")
		if _, ok := parseSemver(targetGo); !ok {
			return result{}, fmt.Errorf("invalid --target-go value: %q", overrides.goVersion)
		}
		goDate = strings.TrimSpace(overrides.goReleaseDate)

		targetTF = strings.TrimSpace(overrides.terraformVersion)
		if _, ok := parseSemver(targetTF); !ok {
			return result{}, fmt.Errorf("invalid --target-terraform value: %q", overrides.terraformVersion)
		}
		tfDate = strings.TrimSpace(overrides.terraformReleaseDate)

		targetLint = strings.TrimSpace(overrides.golangciVersion)
		if v, ok := parseSemver(targetLint); !ok {
			return result{}, fmt.Errorf("invalid --target-golangci-lint value: %q", overrides.golangciVersion)
		} else {
			targetLint = "v" + v.String()
		}
		lintDate = strings.TrimSpace(overrides.golangciReleaseDate)
	} else {
		targetGo, goDate, err = r.resolveGo(ctx, cur, cooldownDays)
		if err != nil {
			return result{}, fmt.Errorf("resolving Go version: %w", err)
		}
		targetTF, tfDate, err = r.resolveTerraform(ctx, cur, cooldownDays)
		if err != nil {
			return result{}, fmt.Errorf("resolving Terraform version: %w", err)
		}
		targetLint, lintDate, err = r.resolveGolangciLint(ctx, cur, cooldownDays)
		if err != nil {
			return result{}, fmt.Errorf("resolving golangci-lint version: %w", err)
		}
	}

	goDetail := ""
	if cur.dotGoRaw != cur.goModRaw {
		goDetail = fmt.Sprintf("go.mod: %s, .go-version: %s", cur.goModRaw, cur.dotGoRaw)
	}
	goChanged := cur.goModRaw != targetGo || cur.dotGoRaw != targetGo

	tfCurrent, tfDetail, tfChanged := summarizeTerraformCurrent(cur.terraformRaw, targetTF)
	lintChanged := cur.golangciRaw != targetLint

	res := result{
		Go: toolResult{
			Current:       cur.goModRaw,
			CurrentDetail: goDetail,
			Target:        targetGo,
			Changed:       goChanged,
			ReleaseDate:   goDate,
		},
		Terraform: toolResult{
			Current:       tfCurrent,
			CurrentDetail: tfDetail,
			Target:        targetTF,
			Changed:       tfChanged,
			ReleaseDate:   tfDate,
		},
		GolangciLint: toolResult{
			Current:     cur.golangciRaw,
			Target:      targetLint,
			Changed:     lintChanged,
			ReleaseDate: lintDate,
		},
	}
	res.HasToolchainUpdates = res.Go.Changed || res.Terraform.Changed || res.GolangciLint.Changed
	return res, nil
}

func summarizeTerraformCurrent(raws []string, target string) (string, string, bool) {
	changed := false
	seen := make(map[string]struct{}, len(raws))
	var unique []string
	for _, raw := range raws {
		if raw != target {
			changed = true
		}
		if _, ok := seen[raw]; !ok {
			seen[raw] = struct{}{}
			unique = append(unique, raw)
		}
	}
	if len(unique) == 1 {
		return unique[0], "", changed
	}
	return unique[0], strings.Join(unique, ", "), changed
}

func applyUpdates(repoRoot string, res result) error {
	if res.Go.Changed {
		dotGoPath := filepath.Join(repoRoot, ".go-version")
		if err := os.WriteFile(dotGoPath, []byte(res.Go.Target+"\n"), 0o644); err != nil {
			return fmt.Errorf("writing .go-version: %w", err)
		}

		goModPath := filepath.Join(repoRoot, "go.mod")
		goModInfo, err := os.Stat(goModPath)
		if err != nil {
			return fmt.Errorf("stat go.mod: %w", err)
		}
		goModBytes, err := os.ReadFile(goModPath)
		if err != nil {
			return fmt.Errorf("reading go.mod: %w", err)
		}
		updatedGoMod := updateGoMod(string(goModBytes), res.Go.Target)
		if err := os.WriteFile(goModPath, []byte(updatedGoMod), goModInfo.Mode().Perm()); err != nil {
			return fmt.Errorf("writing go.mod: %w", err)
		}
	}

	if res.Terraform.Changed || res.GolangciLint.Changed {
		ciPath := filepath.Join(repoRoot, ".github", "workflows", "ci.yml")
		ciInfo, err := os.Stat(ciPath)
		if err != nil {
			return fmt.Errorf("stat ci.yml: %w", err)
		}
		ciBytes, err := os.ReadFile(ciPath)
		if err != nil {
			return fmt.Errorf("reading ci.yml: %w", err)
		}
		updatedCI, err := updateCIWorkflow(string(ciBytes), res)
		if err != nil {
			return err
		}
		if err := os.WriteFile(ciPath, []byte(updatedCI), ciInfo.Mode().Perm()); err != nil {
			return fmt.Errorf("writing ci.yml: %w", err)
		}
	}

	return nil
}

func updateGoMod(content, targetGo string) string {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	removedToolchain := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if goModDirectiveRe.MatchString(trimmed) {
			out = append(out, "go "+targetGo)
			continue
		}
		if goModToolchainRe.MatchString(trimmed) {
			removedToolchain = true
			continue
		}
		if removedToolchain && trimmed == "" && len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
			removedToolchain = false
			continue
		}
		removedToolchain = false
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func updateCIWorkflow(content string, res result) (string, error) {
	lines := strings.Split(content, "\n")

	if res.Terraform.Changed {
		for i, line := range lines {
			if m := terraformVersionRe.FindStringSubmatch(line); m != nil {
				lines[i] = fmt.Sprintf(`%s"%s"%s`, m[1], res.Terraform.Target, m[3])
			}
		}
	}

	if res.GolangciLint.Changed {
		idx, _, err := findGolangciLintVersionLine(lines)
		if err != nil {
			return "", err
		}
		if idx < 0 {
			return "", errors.New("could not find golangci/golangci-lint-action version line in ci.yml")
		}
		m := actionVersionLineRe.FindStringSubmatch(lines[idx])
		if m == nil {
			return "", fmt.Errorf("unexpected version line format in ci.yml: %q", lines[idx])
		}
		lines[idx] = fmt.Sprintf("%s%s%s", m[1], res.GolangciLint.Target, m[3])
	}

	return strings.Join(lines, "\n"), nil
}

func writeGitHubOutput(path string, res result) error {
	var b strings.Builder
	writeKV := func(k, v string) {
		fmt.Fprintf(&b, "%s=%s\n", k, v)
	}

	writeKV("current_go", res.Go.Current)
	writeKV("target_go", res.Go.Target)
	writeKV("go_changed", strconv.FormatBool(res.Go.Changed))
	writeKV("go_release_date", res.Go.ReleaseDate)
	writeKV("current_terraform", res.Terraform.Current)
	writeKV("target_terraform", res.Terraform.Target)
	writeKV("terraform_changed", strconv.FormatBool(res.Terraform.Changed))
	writeKV("terraform_release_date", res.Terraform.ReleaseDate)
	writeKV("current_golangci_lint", res.GolangciLint.Current)
	writeKV("target_golangci_lint", res.GolangciLint.Target)
	writeKV("golangci_lint_changed", strconv.FormatBool(res.GolangciLint.Changed))
	writeKV("golangci_lint_release_date", res.GolangciLint.ReleaseDate)
	writeKV("has_toolchain_updates", strconv.FormatBool(res.HasToolchainUpdates))

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("opening github-output file: %w", err)
	}
	if _, err := f.WriteString(b.String()); err != nil {
		_ = f.Close()
		return fmt.Errorf("writing github-output file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("closing github-output file: %w", err)
	}
	return nil
}

func formatToolLine(name string, t toolResult) string {
	current := "`" + t.Current + "`"
	if t.CurrentDetail != "" {
		current = fmt.Sprintf("`%s` (%s)", t.Current, t.CurrentDetail)
	}
	dateSuffix := ""
	if t.ReleaseDate != "" {
		dateSuffix = fmt.Sprintf(" (released %s)", t.ReleaseDate)
	}
	if t.Changed {
		return fmt.Sprintf("- **%s:** %s -> `%s`%s\n", name, current, t.Target, dateSuffix)
	}
	return fmt.Sprintf("- **%s:** `%s` (unchanged)%s\n", name, t.Target, dateSuffix)
}

func formatMarkdownSummary(res result, cooldownDays int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Cooldown policy: **%d days** minimum release age.\n\n", cooldownDays)
	b.WriteString(formatToolLine("Go", res.Go))
	b.WriteString(formatToolLine("Terraform (CI)", res.Terraform))
	b.WriteString(formatToolLine("golangci-lint (CI)", res.GolangciLint))
	return b.String()
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("toolchain", flag.ContinueOnError)
	cooldownDays := fs.Int("cooldown-days", defaultCooldownDays, "minimum release age in days")
	repoRoot := fs.String("repo-root", ".", "path to repository root")
	apply := fs.Bool("apply", false, "apply version updates to .go-version, go.mod, and .github/workflows/ci.yml")
	targetGo := fs.String("target-go", "", "pre-resolved target Go version")
	targetTerraform := fs.String("target-terraform", "", "pre-resolved target Terraform version")
	targetGolangciLint := fs.String("target-golangci-lint", "", "pre-resolved target golangci-lint version")
	goReleaseDate := fs.String("go-release-date", "", "pre-resolved Go release date")
	tfReleaseDate := fs.String("terraform-release-date", "", "pre-resolved Terraform release date")
	lintReleaseDate := fs.String("golangci-lint-release-date", "", "pre-resolved golangci-lint release date")
	githubOutput := fs.String("github-output", "", "path to append GitHub Actions outputs")
	summaryFile := fs.String("summary-file", "", "path to write Markdown summary")
	jsonOut := fs.Bool("json", false, "print JSON result to stdout")

	if err := fs.Parse(args); err != nil {
		return err
	}

	r := newResolver()
	overrides := targetOverrides{
		goVersion:            *targetGo,
		goReleaseDate:        *goReleaseDate,
		terraformVersion:     *targetTerraform,
		terraformReleaseDate: *tfReleaseDate,
		golangciVersion:      *targetGolangciLint,
		golangciReleaseDate:  *lintReleaseDate,
	}

	res, err := r.resolveAll(context.Background(), *repoRoot, *cooldownDays, overrides)
	if err != nil {
		return err
	}

	if *apply {
		if err := applyUpdates(*repoRoot, res); err != nil {
			return err
		}
	}

	if *githubOutput != "" {
		if err := writeGitHubOutput(*githubOutput, res); err != nil {
			return err
		}
	}

	summary := formatMarkdownSummary(res, *cooldownDays)
	if *summaryFile != "" {
		if err := os.WriteFile(*summaryFile, []byte(summary), 0o644); err != nil {
			return fmt.Errorf("writing summary file: %w", err)
		}
	}

	if *jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(res)
	}
	_, err = io.WriteString(stdout, summary)
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "toolchain: %v\n", err)
		os.Exit(1)
	}
}
