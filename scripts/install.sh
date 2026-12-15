#!/bin/sh
set -eu

fail() { printf '%s\n' "$*" >&2; exit 1; }

case "$(uname -s)" in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *) fail "Synod requires macOS or Linux. Use install.ps1 on Windows." ;;
esac
case "$(uname -m)" in
    arm64|aarch64) arch=arm64 ;;
    amd64|x86_64) arch=amd64 ;;
    *) fail "Unsupported CPU architecture." ;;
esac

dir="${HOME:?}/.local/bin"
target="$dir/synod"
if [ -L "$HOME/.local" ] || [ -L "$dir" ]; then
    fail "Synod installation directories must not be symbolic links."
fi
if [ -e "$target" ] || [ -L "$target" ]; then
    fail "$target already exists. Use synod update for a managed installation."
fi

mkdir -p "$dir"
stage=$(mktemp -d "$dir/.synod-install.XXXXXXXX")
trap 'rm -f "$stage/checksums.txt" "$stage/synod"; rmdir "$stage"' EXIT
trap 'exit 1' HUP INT TERM

asset="synod-$os-$arch"
base=https://github.com/Locker-Room-Tools/synod/releases/latest/download
download() {
    curl -q --proto '=https' --proto-redir '=https' --fail --silent --show-error \
        --location --max-time 120 --output "$stage/$2" "$base/$1"
}
download checksums.txt checksums.txt
download "$asset" synod
expected=$(awk -v file="$asset" '$2 == file { print }' "$stage/checksums.txt")
if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum < "$stage/synod")
else
    actual=$(shasum -a 256 < "$stage/synod")
fi
[ -s "$stage/synod" ] && [ "${actual%% *}  $asset" = "$expected" ] || fail "Invalid SHA-256 checksum for $asset."

chmod 755 "$stage/synod"
ln "$stage/synod" "$target"
printf 'Installed Synod at %s\n' "$target"
