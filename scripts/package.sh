#!/usr/bin/env bash
set -euo pipefail

tag=${1:?expected a stable tag}
out=${2:?expected a new output directory}
if [[ ! $tag =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
    echo "Expected vMAJOR.MINOR.PATCH" >&2
    exit 1
fi
test "$(git rev-parse --verify "refs/tags/$tag^{commit}")" = "$(git rev-parse HEAD)"
git merge-base --is-ancestor HEAD refs/remotes/origin/main

mkdir "$out"
cp LICENSE synod.example.toml "$out"
for os in darwin linux windows; do
    suffix=
    if [[ $os == windows ]]; then suffix=.exe; fi
    for arch in amd64 arm64; do
        file="$out/synod-$os-$arch$suffix"
        CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-X main.version=$tag" -o "$file" .
        test -s "$file"
    done
done
cd "$out"
test "$(./synod-"$(go env GOOS)"-"$(go env GOARCH)" version)" = "$tag"
sha256sum synod-* > checksums.txt
sha256sum -c checksums.txt
