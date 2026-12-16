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

checksum() {
    if command -v sha256sum >/dev/null 2>&1; then
        hash=$(sha256sum < "$1")
    else
        hash=$(shasum -a 256 < "$1")
    fi
    printf '%s\n' "${hash%% *}"
}

valid_receipt() {
    [ ! -L "$1" ] && [ -f "$1" ] && [ ! -s "$1" ]
}

launch() {
    [ ! -L "$target" ] && [ -f "$target" ] && [ -x "$target" ] || fail "Unsafe Synod executable: $target"
    digest=$(checksum "$target")
    valid_receipt "$dir/.synod-installed-$digest" ||
        fail "Unverified Synod at $target. Move it aside and reinstall from a trusted release."
    minimum=$(cat "$(dirname "$0")/minimum-version")
    current=$("$target" version </dev/null)
    # Compare decimal components without depending on GNU sort or integer width.
    awk -v have="$current" -v need="$minimum" 'BEGIN {
        version = "^v(0|[1-9][0-9]*)[.](0|[1-9][0-9]*)[.](0|[1-9][0-9]*)$"
        if (have !~ version || need !~ version) exit 1
        split(substr(have, 2), a, "[.]")
        split(substr(need, 2), b, "[.]")
        for (i = 1; i <= 3; i++) {
            if (length(a[i]) != length(b[i])) exit (length(a[i]) < length(b[i]))
            if ("x" a[i] != "x" b[i]) exit ("x" a[i] < "x" b[i])
        }
    }' || fail "Synod $minimum or newer required. Run $target update and reconnect."
    exec "$target" --compact
}

if [ -e "$target" ] || [ -L "$target" ]; then
    if [ "${1:-}" = --launch ]; then launch; fi
    fail "$target already exists. Use synod update for a managed installation."
fi

install() (
    umask 077
    mkdir -p "$dir"
    stage=$(mktemp -d "$dir/.synod-install.XXXXXXXX")
    trap 'rm -f "$stage/checksums.txt" "$stage/synod" "$stage/receipt"; rmdir "$stage"' EXIT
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
    actual=$(checksum "$stage/synod")
    [ -s "$stage/synod" ] && [ "$actual  $asset" = "$expected" ] || fail "Invalid SHA-256 checksum for $asset."

    chmod 755 "$stage/synod"
    receipt="$dir/.synod-installed-$actual"
    : > "$stage/receipt"
    if ! valid_receipt "$receipt"; then
        [ ! -L "$receipt" ] && [ ! -d "$receipt" ] || fail "Unsafe installation receipt: $receipt"
        ln "$stage/receipt" "$receipt" 2>/dev/null || valid_receipt "$receipt" || fail "Cannot record Synod installation."
    fi
    # Another client may have finished its own verified download first.
    if ! ln "$stage/synod" "$target" 2>/dev/null; then
        [ "${1:-}" = --launch ] && [ -f "$target" ] || fail "Cannot install Synod at $target."
    fi
)

install "$@"
if [ "${1:-}" = --launch ]; then launch; fi
printf 'Installed Synod at %s\n' "$target"
