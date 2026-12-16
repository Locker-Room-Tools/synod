#!/bin/sh
# Exercise the bootstrap without contacting GitHub or touching the user's home.
set -eu

installer="$(dirname "$0")/install.sh"
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
export HOME="$root/home" PATH="$root:$PATH"
mkdir -p "$HOME/.config/synod"
config="$HOME/.config/synod/synod.toml"
printf 'preserve' > "$config"
target="$HOME/.local/bin/synod"

cat > "$root/uname" <<'STUB'
#!/bin/sh
case "$1" in
    -s) echo "${SYSTEM:-Linux}" ;;
    -m) echo "${CPU:-aarch64}" ;;
esac
STUB
cat > "$root/curl" <<'STUB'
#!/bin/sh
set -eu
while [ "$1" != --output ]; do shift; done
case "$3" in
    https://github.com/Locker-Room-Tools/synod/releases/latest/download/checksums.txt) cp "$HOME/manifest" "$2" ;;
    https://github.com/Locker-Room-Tools/synod/releases/latest/download/"$ASSET") cp "$HOME/payload" "$2"
        if [ "${INTERRUPT:-0}" = 1 ]; then echo 'transfer interrupted' >&2; exit 18; fi ;;
    *) exit 1 ;;
esac
STUB
chmod +x "$root/uname" "$root/curl"

reject() {
    if sh "$installer" > "$root/log" 2>&1; then
        echo 'Unexpected installation success' >&2
        exit 1
    fi
    grep -F "$1" "$root/log" >/dev/null || { cat "$root/log" >&2; exit 1; }
}

export ASSET=synod-linux-arm64
printf 'abc' > "$HOME/payload"
hash=ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad
printf '%s  %s\n' "$hash" "$ASSET" > "$HOME/manifest"
(CPU=sparc reject "Unsupported CPU")
(SYSTEM=Unknown reject "requires macOS or Linux")
ln -s "$root" "$HOME/.local"
reject "symbolic links"
unlink "$HOME/.local"
(INTERRUPT=1 reject "transfer interrupted")
[ ! -e "$target" ]
[ -z "$(ls -A "$HOME/.local/bin")" ]
printf 'corrupt' > "$HOME/payload"
reject "Invalid SHA-256"
printf 'abc' > "$HOME/payload"
printf '%s  %s\n' "$hash" "$ASSET" >> "$HOME/manifest"
reject "Invalid SHA-256"
[ ! -e "$target" ]
printf '%s  %s\n' "$hash" "$ASSET" > "$HOME/manifest"
ln -s "$config" "$target"
reject "already exists"
[ -L "$target" ]
unlink "$target"
printf 'unmanaged' > "$target"
reject "already exists"
[ "$(cat "$target")" = unmanaged ]
unlink "$target"
sh "$installer"
[ -x "$target" ]
cmp "$HOME/payload" "$target"
reject "already exists"
unlink "$target"
export ASSET=synod-darwin-arm64
printf '%s  %s\n' "$hash" "$ASSET" > "$HOME/manifest"
SYSTEM=Darwin CPU=arm64 sh "$installer"
cmp "$HOME/payload" "$target"
unlink "$target"
export ASSET=synod-darwin-amd64
printf '%s  %s\n' "$hash" "$ASSET" > "$HOME/manifest"
SYSTEM=Darwin CPU=x86_64 sh "$installer"
cmp "$HOME/payload" "$target"
[ "$(cat "$config")" = preserve ]

# Exercise a real launch through a path with spaces. The fake release must
# receive only the version probe and the final MCP arguments.
plugin="$root/test plugin"
cp -R "$(dirname "$installer")/../plugins/synod" "$plugin"
unlink "$target"
cat > "$HOME/payload" <<'STUB'
#!/bin/sh
case "$1" in
    version) echo v0.10.0 ;;
    --compact) echo '{"fixture":true}' ;;
    *) exit 1 ;;
esac
STUB
if command -v sha256sum >/dev/null 2>&1; then
    hash=$(sha256sum < "$HOME/payload")
else
    hash=$(shasum -a 256 < "$HOME/payload")
fi
export ASSET=synod-linux-amd64 CPU=x86_64 SYSTEM=Linux
printf '%s  %s\n' "${hash%% *}" "$ASSET" > "$HOME/manifest"
"$plugin/launch" > "$root/one" &
first=$!
"$plugin/launch" > "$root/two" &
second=$!
wait "$first"
wait "$second"
cmp "$root/one" "$root/two"
[ "$(cat "$root/one")" = '{"fixture":true}' ]
[ -f "$HOME/.local/bin/.synod-installed-${hash%% *}" ]
printf '#!/bin/sh\ntouch "%s/ran"\n' "$HOME" > "$target"
if "$plugin/launch" > "$root/out" 2> "$root/err"; then exit 1; fi
[ ! -s "$root/out" ]
[ ! -e "$HOME/ran" ]
grep -F 'Unverified' "$root/err" >/dev/null
