#!/usr/bin/env bash
# Builds the Go build and the Swift build of specarch from this tree and
# compares them with swift/compare-builds. Run it from the repository root.
set -u
tmp=$(mktemp -d) || exit 2
trap 'rm -rf "$tmp"' EXIT
echo "compare-builds: on $(uname -n) ($(uname -s) $(uname -m))"
go build -o "$tmp/specarch-go" ./cmd/specarch || exit 2
swift build -c release --package-path swift || exit 2
go run ./swift/compare-builds "$tmp/specarch-go" swift/.build/release/specarch
