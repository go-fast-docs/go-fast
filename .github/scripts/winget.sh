#!/usr/bin/env bash
# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0
#
# winget.sh DIRECTORY VERSION
#
# Puts the winget manifests that GoReleaser wrote to DIRECTORY on a branch
# of the fork of microsoft/winget-pkgs, in one commit on the fork's main
# branch, and prints the link that opens the pull request to Microsoft.
# It goes through GitHub's API: a clone of that repository is very large.
#
# GH_TOKEN is a token that may write the fork's contents. Without it the
# script says so and ends well. WINGET_FORK names another fork.
set -euo pipefail

dir=${1:?usage: winget.sh DIRECTORY VERSION}
version=${2:?usage: winget.sh DIRECTORY VERSION}
fork=${WINGET_FORK:-AOShei/winget-pkgs}
branch=gofast-$version
want=manifests/g/go-fast-docs/gofast/$version

# The three files, and nothing else, in the one directory of the version.
files=$(cd "$dir" && find . -type f | sed 's#^\./##' | LC_ALL=C sort)
expect=$(printf '%s\n' "$want/go-fast-docs.gofast.installer.yaml" "$want/go-fast-docs.gofast.locale.en-US.yaml" "$want/go-fast-docs.gofast.yaml")
if [ "$files" != "$expect" ]; then
	printf '::error::the manifests are not the three of %s:\n%s\n' "$want" "$files"
	exit 1
fi

if [ -z "${GH_TOKEN:-}" ]; then
	echo "::notice::no WINGET_FORK_TOKEN: the winget manifests are in the artifact winget, and were sent nowhere"
	exit 0
fi

base=$(gh api "repos/$fork" --jq .default_branch)
head=$(gh api "repos/$fork/git/ref/heads/$base" --jq .object.sha)
tree=$(while IFS= read -r f; do
	jq -n --arg path "$f" --rawfile content "$dir/$f" '{path: $path, mode: "100644", type: "blob", content: $content}'
done <<<"$files" | jq -s --arg base "$head" '{base_tree: $base, tree: .}' |
	gh api "repos/$fork/git/trees" --input - --jq .sha)
commit=$(jq -n --arg m "New version: go-fast-docs.gofast version $version" --arg t "$tree" --arg p "$head" '{message: $m, tree: $t, parents: [$p]}' |
	gh api "repos/$fork/git/commits" --input - --jq .sha)
# A second run of the same release writes the branch anew.
if gh api "repos/$fork/git/ref/heads/$branch" >/dev/null 2>&1; then
	gh api -X PATCH "repos/$fork/git/refs/heads/$branch" -f sha="$commit" -F force=true >/dev/null
else
	gh api "repos/$fork/git/refs" -f ref="refs/heads/$branch" -f sha="$commit" >/dev/null
fi

link="https://github.com/microsoft/winget-pkgs/compare/master...${fork%%/*}:$branch?expand=1"
echo "$link"
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
	printf 'winget: [open the pull request to Microsoft](%s) for go-fast-docs.gofast %s.\n' "$link" "$version" >>"$GITHUB_STEP_SUMMARY"
fi
