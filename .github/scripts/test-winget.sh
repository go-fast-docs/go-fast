#!/usr/bin/env bash
# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0
#
# test-winget.sh DIRECTORY VERSION
#
# Tests winget.sh with manifests that GoReleaser wrote (dist/winget) and a
# gh that only notes what it is asked.
set -euo pipefail

dir=$(cd "${1:?usage: test-winget.sh DIRECTORY VERSION}" && pwd)
version=${2:?usage: test-winget.sh DIRECTORY VERSION}
script=$(cd "$(dirname "$0")" && pwd)/winget.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

mkdir "$tmp/bin"
cat >"$tmp/bin/gh" <<'EOF'
#!/usr/bin/env bash
echo "$*" >>"$LOG"
case "$*" in
*/git/trees*) cat >"$LOG.tree"; echo tree1 ;;
*/git/commits*) cat >"$LOG.commit"; echo commit1 ;;
*default_branch*) echo master ;;
*/git/ref/heads/master*) echo head1 ;;
*/git/ref/heads/gofast-*) [ "${EXISTS:-}" = 1 ] ;;
esac
EOF
chmod +x "$tmp/bin/gh"
export PATH="$tmp/bin:$PATH" WINGET_FORK=someone/winget-pkgs
unset GITHUB_STEP_SUMMARY

fail() { echo "FAIL: $*"; exit 1; }

# A new branch: one commit on the fork's main branch, with three files.
out=$(LOG="$tmp/new" GH_TOKEN=x "$script" "$dir" "$version")
[ "$out" = "https://github.com/microsoft/winget-pkgs/compare/master...someone:gofast-$version?expand=1" ] || fail "link: $out"
jq -e --arg v "$version" '.base_tree == "head1" and (.tree | length) == 3 and all(.tree[]; (.path | startswith("manifests/g/go-fast-docs/gofast/" + $v + "/")) and (.content | contains("PackageVersion: " + $v)))' "$tmp/new.tree" >/dev/null || fail "tree"
jq -e '.tree == "tree1" and .parents == ["head1"]' "$tmp/new.commit" >/dev/null || fail "commit"
grep -q "git/refs -f ref=refs/heads/gofast-$version -f sha=commit1" "$tmp/new" || fail "no new branch"
if grep -v 'repos/someone/winget-pkgs' "$tmp/new"; then fail "asks for something else than the fork"; fi

# The same release again: the branch is written anew.
LOG="$tmp/again" EXISTS=1 GH_TOKEN=x "$script" "$dir" "$version" >/dev/null
grep -q "PATCH .*git/refs/heads/gofast-$version -f sha=commit1" "$tmp/again" || fail "branch not updated"

# Without a token nothing is asked of GitHub, and it is no failure.
LOG="$tmp/none" GH_TOKEN='' "$script" "$dir" "$version" | grep -q '::notice::' || fail "no notice"
[ ! -e "$tmp/none" ] || fail "asked without a token"

# Files of another version are not sent.
if LOG="$tmp/other" GH_TOKEN=x "$script" "$dir" 9.9.9 >/dev/null; then fail "sent another version"; fi
[ ! -e "$tmp/other" ] || fail "asked for another version"
echo "winget.sh: ok"
