#!/bin/sh
# Keep the closing brace last so a truncated curl stream cannot start installation.
{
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
check_installation_directory() {
    if [ -L "$HOME/.local" ] || [ -L "$dir" ]; then
        fail "Synod installation directories must not be symbolic links."
    fi
}
check_installation_directory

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
    lock="$dir/.synod-maintenance.lock"
    locked=0
    trap '
        if [ "$locked" = 1 ]; then unlink "$lock"; fi
        rm -f "$stage/checksums.txt" "$stage/synod" "$stage/receipt"
        rmdir "$stage"
    ' EXIT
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
    check_installation_directory
    # Concurrent mkdir calls can both report success on Ubuntu 26.04 (uutils 0.10).
    # link claims the same path exclusively, including against Go maintenance.
    : > "$stage/receipt"
    remaining=3
    until link "$stage/receipt" "$lock" 2>/dev/null; do
        if [ "$remaining" -eq 0 ] || [ -L "$lock" ]; then
            fail "Cannot lock Synod installation at $lock. Retry after installation or maintenance finishes."
        fi
        remaining=$((remaining - 1))
        sleep 1
    done
    locked=1

    # A previous installer may have finished while this download was in flight.
    if [ -e "$target" ] || [ -L "$target" ]; then
        [ "${1:-}" = --launch ] && exit 0
        fail "$target already exists. Use synod update for a managed installation."
    fi

    if [ "${1:-}" != --launch ]; then
        version=$("$stage/synod" version </dev/null)
    fi
    receipt="$dir/.synod-installed-$actual"
    created_receipt=0
    if ! valid_receipt "$receipt"; then
        link "$stage/receipt" "$receipt" 2>/dev/null || fail "Cannot record Synod installation at $receipt."
        created_receipt=1
    fi
    # The link utility never treats the destination as a directory.
    if ! link "$stage/synod" "$target" 2>/dev/null; then
        if [ "$created_receipt" = 1 ]; then rm -f "$receipt"; fi
        fail "Cannot install Synod at $target."
    fi
    if [ "${1:-}" != --launch ]; then
        printf 'Installed Synod %s at %s (SHA-256 verified)\n' "$version" "$target"
    fi
)

install "$@"
if [ "${1:-}" = --launch ]; then launch; fi
if [ "$(command -v synod || true)" = "$target" ]; then
    echo 'Synod is available on PATH.'
else
    echo 'To use this installation in your current shell, run:'
    echo 'export PATH="$HOME/.local/bin:$PATH"'
fi
printf 'Configuration: %s/.config/synod/synod.toml\n' "$HOME"
}
