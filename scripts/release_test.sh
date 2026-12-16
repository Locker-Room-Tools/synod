#!/usr/bin/env bash
set -euo pipefail

# Simulate a tagged build without changing the project's refs or contacting GitHub.
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
cp scripts/package.sh scripts/check-version.sh "$root/"
cd "$root"
bash check-version.sh v0.0.1
for invalid in v01.0.0 v0.0.1-rc.1 v1.2 v1.2.3/extra 1.2.3; do
    if bash check-version.sh "$invalid" 2>/dev/null; then
        echo "Unexpected stable version $invalid" >&2
        exit 1
    fi
done

git init -q -b main
touch LICENSE synod.example.toml
git add LICENSE synod.example.toml
git -c user.name=Fixture -c user.email=fixture@example.invalid commit -qm fixture
git tag v1.2.3

reject_ref() {
    local output
    if output=$(bash package.sh --check-ref "$1" 2>&1) || [[ $output != *"$2"* ]]; then
        echo "Unexpected check for $1: $output" >&2
        exit 1
    fi
}

reject_ref refs/heads/release/v1.2.4 "origin/main tip"
git update-ref refs/remotes/origin/main HEAD
test "$(bash package.sh --check-ref refs/heads/release/v1.2.4)" = v1.2.4

reject_ref refs/heads/main "Dispatch from release/"
reject_ref refs/tags/v1.2.4 "Dispatch from release/"
reject_ref refs/heads/release/v1.2.4-rc.1 "Expected vMAJOR.MINOR.PATCH"
reject_ref refs/heads/release/v1.2.3 "already exists"

reject() {
    if bash package.sh "$1" dist 2>/dev/null; then
        echo "Unexpected package success for $1" >&2
        exit 1
    fi
    test ! -e dist
}

reject main
git tag v1.2.3-rc.1
reject v1.2.3-rc.1
git -c user.name=Fixture -c user.email=fixture@example.invalid commit -qm next --allow-empty
git tag v1.2.4
reject v1.2.4
reject v1.2.3
reject_ref refs/heads/release/v1.2.5 "origin/main tip"

git update-ref refs/remotes/origin/main HEAD
git checkout -q --detach v1.2.3
reject v1.2.3
reject_ref refs/heads/release/v1.2.5 "origin/main tip"
