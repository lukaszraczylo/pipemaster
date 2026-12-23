#!/usr/bin/env bash
# Run by the shared release workflow before its test, version and release steps.
# The roundtrip package runs 19-24 minutes under -race (Nov 24 1315s, Nov 28
# 1412s, Nov 29 1161s); raise the go test timeout above its 10-minute default.
# The shared go-release test job is 45m, so this ceiling fires first and the
# panic names the stuck package.
set -euo pipefail
if [ -n "${GITHUB_ENV:-}" ]; then
  echo "GOFLAGS=-timeout=40m" >> "$GITHUB_ENV"
fi
