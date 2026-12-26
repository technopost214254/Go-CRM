#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
deps=$(go list -deps ./packages/...)
if printf '%s\n' "$deps" | grep '^github.com/goravel/'; then
  echo 'Keep Goravel dependencies in the application adapters.' >&2
  exit 1
fi
go test ./packages/...
