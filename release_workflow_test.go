// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofast

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestReleaseWorkflow reads .github/workflows/release.yml, which runs
// only when a version is tagged and so is tried by nothing else: every
// check that can stop a release comes before the step that publishes
// it, the attestation follows that step at once, and each action is
// pinned by its commit.
func TestReleaseWorkflow(t *testing.T) {
	b, err := os.ReadFile(".github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	at := func(s string) int {
		t.Helper()
		if strings.Count(text, s) != 1 {
			t.Fatalf("%q is in the workflow %d times, want once", s, strings.Count(text, s))
		}
		return strings.Index(text, s)
	}
	order := []string{
		"- name: The tag is a release's, on main",
		"- name: Release notes from CHANGELOG.md",
		"- name: The tree is the tag's",
		"- name: The command built here says the tag's version",
		"- uses: goreleaser/goreleaser-action@", // publishes
		"- uses: actions/attest@",
		"- name: The binary says the tag's version",
		"- name: Python wheels",
	}
	for i := 1; i < len(order); i++ {
		if at(order[i-1]) > at(order[i]) {
			t.Errorf("%q comes after %q", order[i-1], order[i])
		}
	}
	// The guard refuses a pre-release tag and a commit that is not on main.
	guard := text[at(order[0]):at(order[1])]
	for _, want := range []string{`'^v[0-9]+\.[0-9]+\.[0-9]+$'`, "git merge-base --is-ancestor HEAD refs/remotes/origin/main", "exit 1"} {
		if !strings.Contains(guard, want) {
			t.Errorf("the guard has no %q", want)
		}
	}
	// The command is built as .goreleaser.yaml builds it.
	releaser, err := os.ReadFile(".goreleaser.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"CGO_ENABLED=0", "-trimpath", "-s -w"} {
		if !strings.Contains(string(releaser), want) || !strings.Contains(text[at(order[3]):at(order[4])], want) {
			t.Errorf("%q is not in both .goreleaser.yaml and the build before the release", want)
		}
	}
	pinned := regexp.MustCompile(`^[\w.-]+/[\w./-]+@[0-9a-f]{40} # v\d+\.\d+\.\d+$`)
	uses := 0
	for line := range strings.SplitSeq(text, "\n") {
		if _, action, ok := strings.Cut(line, "uses: "); ok && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			uses++
			if !pinned.MatchString(action) {
				t.Errorf("not pinned by its commit, with its version beside it: %s", action)
			}
		}
	}
	if uses == 0 {
		t.Error("no action found")
	}
}
