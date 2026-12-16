#!/usr/bin/env bash
set -euo pipefail

# Simulate a tagged build without changing the project's refs or contacting GitHub.
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
cp scripts/package.sh "$root/"
cd "$root"
git init -q -b main
touch LICENSE synod.example.toml
git add LICENSE synod.example.toml
git -c user.name=Fixture -c user.email=fixture@example.invalid commit -qm fixture
git tag v1.2.3
git update-ref refs/remotes/origin/main HEAD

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
