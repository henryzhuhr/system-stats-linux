#!/bin/sh
# Run from the repository root. Only test files staged for the next commit.
set -eu
git diff --cached --check
branch=$(git branch --show-current)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git checkout-index --all --prefix="$work/"
cd "$work"
sh scripts/check-version.sh "$branch"
if [ -n "$(gofmt -l .)" ]; then
    gofmt -l .
    exit 1
fi
packages=$(go list ./...)
if [ -n "$packages" ]; then
    go test -race ./...
    go vet ./...
    golangci-lint run
    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...
fi
STATS_IMAGE=example.com/stats:check docker compose config --quiet
