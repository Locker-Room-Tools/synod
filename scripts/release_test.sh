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
    if output=$(bash package.sh --check-ref "${@:2}" 2>&1) || [[ $output != *"$1"* ]]; then
        echo "Unexpected check for ${*:2}: $output" >&2
        exit 1
    fi
}

reject_ref "origin/main tip" refs/heads/main v1.2.4
git update-ref refs/remotes/origin/main HEAD
test "$(bash package.sh --check-ref refs/heads/main v1.2.4)" = v1.2.4

for ref in refs/heads/dev refs/heads/release/v1.2.4 refs/tags/v1.2.4; do
    reject_ref "Dispatch from main" "$ref" v1.2.4
done
reject_ref "Expected vMAJOR.MINOR.PATCH" refs/heads/main
for version in '' v1.2.4-rc.1 $'v1.2.4\ntag=v1.2.5'; do
    reject_ref "Expected vMAJOR.MINOR.PATCH" refs/heads/main "$version"
done
reject_ref "already exists" refs/heads/main v1.2.3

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
reject_ref "origin/main tip" refs/heads/main v1.2.5

git update-ref refs/remotes/origin/main HEAD
git checkout -q --detach v1.2.3
reject v1.2.3
reject_ref "origin/main tip" refs/heads/main v1.2.5
