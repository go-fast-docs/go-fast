#!/usr/bin/env bash
# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0
#
# Publish the npm packages of a version from npm-packages/, as `npm pack`
# named them (@go-fast-docs/linux-x64 as go-fast-docs-linux-x64-<v>.tgz):
# the platforms' packages first, and go-fast-docs once npm lists every one
# of them. npm lists a package some minutes after it took it, and leaves
# out an optional dependency it does not find without an error: installed
# in between, go-fast-docs would have no program. A version already on npm
# is left as it is, so that a release can be run again. Further arguments
# go to `npm publish` (the checks give --dry-run --tag dev; a dry run
# waits for nothing).
#
#     npm/publish.sh 0.7.4 [npm publish flags...]
#
# With NODE_AUTH_TOKEN set it publishes with the token and --provenance
# (a token needs the flag for provenance); without it, by trusted
# publishing, whose provenance is automatic.
set -euo pipefail

v="$1"
shift
flags=(--access public "$@")
if [ -n "${NODE_AUTH_TOKEN:-}" ]; then
  flags+=(--provenance)
fi
platforms=(@go-fast-docs/{linux,darwin,win32}-{x64,arm64})

# listed says whether npm lists the version of package $1.
listed() {
  [ "$(npm view --prefer-online "$1@$v" version 2>/dev/null)" = "$v" ]
}

publish() {
  if listed "$1"; then
    echo "$1@$v is on npm already"
    return
  fi
  local file="${1#@}"
  file="${file//\//-}-$v.tgz"
  # "./": npm reads dir/file.tgz as a GitHub repository, user/repo.
  npm publish "${flags[@]}" "./npm-packages/$file"
}

for name in "${platforms[@]}"; do
  publish "$name"
done
if [[ " $* " != *" --dry-run "* ]]; then
  # At most 20 minutes for all of them together.
  tries=120
  for name in "${platforms[@]}"; do
    until listed "$name"; do
      if [ $((tries--)) -eq 0 ]; then
        echo "::error::npm does not list $name@$v yet; go-fast-docs is not published. Run this job again once it does."
        exit 1
      fi
      sleep 10
    done
    echo "npm lists $name@$v"
  done
fi
publish go-fast-docs
