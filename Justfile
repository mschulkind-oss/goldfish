# Local development, CI, and release gates

default: check

setup:
    go mod download
    go install honnef.co/go/tools/cmd/staticcheck@latest

install:
    go install ./cmd/goldfish

format:
    go fmt ./...

lint:
    go vet ./...
    staticcheck ./...

lint-ci:
    @test -z "$(gofmt -l cmd internal pkg tools)" || (gofmt -l cmd internal pkg tools && exit 1)
    go vet ./...
    staticcheck ./...

test *args:
    go test ./... {{args}}
    python3 scripts/validate_examples.py
    sh scripts/test-changelog-section.sh

check: format lint test

check-ci: lint-ci test

done: format check

last-release:
    @git tag --list 'v[0-9]*' --sort=-v:refname | head -1

release *args:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ "$#" -gt 0 ]; then
        echo "error: just release takes no arguments; it reads the newest dated section in CHANGELOG.md" >&2
        exit 2
    fi
    if [ -n "$(git status --porcelain)" ]; then
        echo "error: working tree is dirty; commit or stash changes before releasing" >&2
        exit 1
    fi
    branch=$(git symbolic-ref --short HEAD 2>/dev/null || true)
    if [ "$branch" != "main" ]; then
        echo "error: must release from main (current branch: ${branch:-detached})" >&2
        exit 1
    fi
    version=$(sh scripts/release-version.sh)
    sh scripts/changelog-section.sh "$version" >/dev/null
    tag="v$version"
    git fetch origin main --tags
    head_sha=$(git rev-parse HEAD)
    origin_sha=$(git rev-parse origin/main)
    if [ "$head_sha" != "$origin_sha" ]; then
        echo "error: HEAD ($head_sha) does not match origin/main ($origin_sha)" >&2
        exit 1
    fi
    if git rev-parse "$tag" >/dev/null 2>&1; then
        tag_sha=$(git rev-parse "$tag^{commit}")
        if [ "$tag_sha" != "$head_sha" ]; then
            echo "error: tag $tag already exists at $tag_sha (HEAD is $head_sha)" >&2
            exit 1
        fi
        echo "Tag $tag already points to HEAD ($head_sha); resuming release-request.yml dispatch..."
    fi
    gh workflow run release-request.yml --ref main -f sha="$head_sha"
    echo "Dispatched release-request.yml for $tag at $head_sha"
