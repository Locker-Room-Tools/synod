#!/usr/bin/env bash
set -euo pipefail

require_main_head() {
    local head main
    if ! head=$(git rev-parse --verify HEAD) ||
        ! main=$(git rev-parse --verify refs/remotes/origin/main) ||
        [[ $head != "$main" ]]; then
        echo "Release commit must match the fetched origin/main tip" >&2
        exit 1
    fi
}

if [[ ${1:-} == --check-ref ]]; then
    ref=${2:?expected a release branch ref}
    if [[ $ref != refs/heads/release/* ]]; then
        echo "Dispatch from release/vMAJOR.MINOR.PATCH" >&2
        exit 1
    fi
    tag=${ref#refs/heads/release/}
    bash "$(dirname "$0")/check-version.sh" "$tag"
    require_main_head
    if git show-ref --verify --quiet "refs/tags/$tag"; then
        echo "Tag $tag already exists" >&2
        exit 1
    fi
    printf '%s\n' "$tag"
    exit
fi

tag=${1:?expected a stable tag}
out=${2:?expected a new output directory}
bash "$(dirname "$0")/check-version.sh" "$tag"
test "$(git rev-parse --verify "refs/tags/$tag^{commit}")" = "$(git rev-parse HEAD)"
require_main_head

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
