#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
target_os=${GOOS:-$(go env GOOS)}
target_arch=${GOARCH:-$(go env GOARCH)}
name="mahi-go-crm-$target_os-$target_arch"
mkdir -p dist
stage=$(mktemp -d "dist/build.XXXXXX")
mkdir -p "$stage/$name/public/build" "$stage/$name/docs"
npm run build
CGO_ENABLED=0 GOOS="$target_os" GOARCH="$target_arch" go build -trimpath -o "$stage/$name/mahi-go-crm" .
cp public/build/admin.js public/build/admin.css "$stage/$name/public/build/"
cp .env.example scripts/install.sh "$stage/$name/"
cp docs/phase-3.md docs/operations.md "$stage/$name/docs/"
COPYFILE_DISABLE=1 tar -czf "dist/$name.tar.gz" -C "$stage" "$name"
mv "$stage/$name" "$stage/release"
printf 'Archive %s\nRelease directory %s\n' "dist/$name.tar.gz" "$stage/release"
