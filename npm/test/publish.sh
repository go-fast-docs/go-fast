#!/usr/bin/env bash
# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0
#
# Test npm/publish.sh with an npm that publishes nothing and lists a
# package only after it was asked for it $LAG times since it took it.
set -euo pipefail
cd "$(dirname "$0")/../.."
t=$(mktemp -d)
trap 'rm -rf "$t"' EXIT
mkdir "$t/bin"
cat > "$t/bin/npm" <<'N'
#!/usr/bin/env bash
if [ "$1" = view ]; then
  pkg="${3%@*}"; f="$STATE/${pkg//[@\/]/_}"
  [ -e "$f" ] || exit 1
  n=$(($(cat "$f") - 1)); echo "$n" > "$f"
  [ "$n" -lt 0 ] || exit 1
  echo "listed $pkg" >> "$STATE/log"; echo "${3##*@}"
else
  file="${!#}"; pkg="${file##*/}"; pkg="${pkg%-1.0.0.tgz}"
  [ "$pkg" = go-fast-docs ] || pkg="@go-fast-docs/${pkg#go-fast-docs-}"
  echo "published $pkg" >> "$STATE/log"; echo "$LAG" > "$STATE/${pkg//[@\/]/_}"
fi
N
printf '#!/bin/sh\n' > "$t/bin/sleep"
chmod +x "$t/bin/npm" "$t/bin/sleep"

# run NAME LAG [flags...]: the log of a run is then in $t/NAME/log.
run() {
  mkdir -p "$t/$1"
  STATE="$t/$1" LAG="$2" PATH="$t/bin:$PATH" npm/publish.sh 1.0.0 "${@:3}" > "$t/$1/out"
}
fail() { echo "FAIL: $1"; exit 1; }

run late 5
[ "$(grep -c '^published @' "$t/late/log")" = 6 ] || fail "not six platform packages"
[ "$(tail -1 "$t/late/log")" = "published go-fast-docs" ] || fail "go-fast-docs is not last"
[ "$(grep '^listed @' "$t/late/log" | sort -u | wc -l)" = 6 ] || fail "go-fast-docs came before npm listed all six"

if run never 1000; then fail "no error when npm never lists a package"; fi
grep -q 'published go-fast-docs$' "$t/never/log" && fail "go-fast-docs published without its platforms"

run dry 1000 --dry-run --tag dev
[ "$(tail -1 "$t/dry/log")" = "published go-fast-docs" ] || fail "a dry run waits"

# Again after a run that went through: nothing is published twice.
: > "$t/late/log"
echo -1 > "$t/late/go-fast-docs"
run late 0
grep -q '^published' "$t/late/log" && fail "published again"
echo ok
