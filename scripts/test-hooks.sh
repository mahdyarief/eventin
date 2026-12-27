#!/usr/bin/env bash
# Exercise actual staged blobs without changing the contributor's index or files.
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -f "$tmp/index" "$tmp/index.lock" "$tmp/message" "$tmp/output"; rmdir "$tmp"' EXIT
export GIT_INDEX_FILE="$tmp/index"
git read-tree HEAD

stage() {
  local oid
  oid=$(git hash-object -w --stdin)
  git update-index --add --cacheinfo "100644,$oid,$1"
}

expect_failure() {
  local pattern=$1
  shift
  if "$@" > "$tmp/output" 2>&1 || ! grep -Fq "$pattern" "$tmp/output"; then
    cat "$tmp/output" >&2
    echo "Expected rejection containing $pattern" >&2
    exit 1
  fi
}

printf 'feat(ticket): validate QR\n' > "$tmp/message"
.githooks/commit-msg "$tmp/message"
printf 'update stuff\n' > "$tmp/message"
expect_failure 'Conventional Commit' .githooks/commit-msg "$tmp/message"

awk 'BEGIN {for (i=0;i<501;i++) print "// line"}' | stage server/check.go
expect_failure '501 lines' .githooks/pre-commit
printf '//%020000d\n' 1 | stage server/check.go
expect_failure '20003 bytes' .githooks/pre-commit
printf 'package   check\n' | stage server/check.go
expect_failure 'run gofmt' .githooks/pre-commit
printf 'package check\n' | stage server/check.go

# The working copy stays formatted while the index contains a bad version.
printf 'export const name="test"\n' | stage web/src/config/env.ts
expect_failure 'run Prettier' .githooks/pre-commit
printf 'const unused = 1\n' | stage web/src/config/env.ts
expect_failure 'no-unused-vars' .githooks/pre-commit
printf 'export const name = 1\n' | stage web/src/config/env.ts
.githooks/pre-commit
echo 'Git hook checks passed'
