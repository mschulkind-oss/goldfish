# Local development, CI, and release gates

default: check

setup:
    go mod download
    go install honnef.co/go/tools/cmd/staticcheck@latest

install:
    go install ./cmd/clicheck

format:
    go fmt ./...

lint:
    go vet ./...
    staticcheck ./...

lint-ci:
    @test -z "$(gofmt -l .)" || (gofmt -l . && exit 1)
    go vet ./...
    staticcheck ./...

test *args:
    go test ./... {{args}}
    python3 scripts/validate_examples.py

check: format lint test

check-ci: lint-ci test

done: format check

last-release:
    @git tag --list 'v[0-9]*' --sort=-v:refname | head -1

release version:
    #!/usr/bin/env bash
    set -euo pipefail
    tag="v{{version}}"
    if git rev-parse "$tag" >/dev/null 2>&1; then
        echo "error: tag $tag already exists" >&2
        exit 1
    fi
    if [ -n "$(git status --porcelain)" ]; then
        echo "error: working tree is dirty" >&2
        exit 1
    fi
    just check-ci
    git tag -a "$tag" -m "Release $tag"
    git push origin "$tag"
