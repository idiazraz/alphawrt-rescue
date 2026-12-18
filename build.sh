#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-only
# Copyright (C) 2026 Razman Zaidi
# Build AlphaWRT Rescue for every OS into dist/. Needs Go 1.26+.
#   ./build.sh [version]
set -eu
cd "$(dirname "$0")"
V=${1:-$(git describe --tags --always 2>/dev/null || echo dev)}
rm -rf dist && mkdir dist
for t in linux/amd64 linux/arm64 darwin/arm64 darwin/amd64 windows/amd64 windows/arm64; do
	os=${t%/*} arch=${t#*/} ext=
	[ "$os" = windows ] && ext=.exe
	CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X main.version=$V" \
		-o "dist/alphawrt-rescue-$V-$os-$arch$ext" .
done
cd dist && shasum -a 256 alphawrt-rescue-* > SHA256SUMS && ls -l
