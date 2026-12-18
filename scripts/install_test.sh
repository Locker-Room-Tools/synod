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
if [ "$1" = -fsSL ]; then
    [ "$2" = "https://synod.lockertools.org/install.sh" ]
    cat "$HOME/install.sh"
    exit
fi
while [ "$1" != --output ]; do shift; done
case "$3" in
    https://github.com/Locker-Room-Tools/synod/releases/latest/download/checksums.txt) cp "$HOME/manifest" "$2" ;;
    https://github.com/Locker-Room-Tools/synod/releases/latest/download/"$ASSET")
        cp "$HOME/payload" "$2"
        if [ "${INTERRUPT:-0}" = 1 ]; then echo 'transfer interrupted' >&2; exit 18; fi
        if [ "${UNSAFE_TARGET:-0}" = 1 ]; then
            ln -s "$HOME/unrelated" "$HOME/.local/bin/synod"
        fi
        if [ -n "${CLIENT:-}" ]; then
            touch "$HOME/$CLIENT.ready"
            attempts=0
            until [ -f "$HOME/one.ready" ] && [ -f "$HOME/two.ready" ]; do
                [ "$attempts" -lt 10 ] || exit 1
                attempts=$((attempts + 1))
                sleep 1
            done
        fi ;;
    *) exit 1 ;;
esac
STUB
chmod +x "$root/uname" "$root/curl"

reject() {
    expected=$1
    shift
    if "$@" > "$root/out" 2> "$root/err"; then
        echo 'Unexpected installation success' >&2
        exit 1
    fi
    [ ! -s "$root/out" ]
    grep -F "$expected" "$root/err" >/dev/null || { cat "$root/err" >&2; exit 1; }
}

export ASSET=synod-linux-arm64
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
hash=${hash%% *}
printf '%s  %s\n' "$hash" "$ASSET" > "$HOME/manifest"
(CPU=sparc reject "Unsupported CPU" sh "$installer")
(SYSTEM=Unknown reject "requires macOS or Linux" sh "$installer")
ln -s "$root" "$HOME/.local"
reject "symbolic links" sh "$installer"
unlink "$HOME/.local"
(INTERRUPT=1 reject "transfer interrupted" sh "$installer")
[ ! -e "$target" ]
[ -z "$(ls -A "$HOME/.local/bin")" ]
mkdir "$HOME/unrelated"
(UNSAFE_TARGET=1 reject "already exists" sh "$installer")
[ -L "$target" ]
[ -z "$(ls -A "$HOME/unrelated")" ]
unlink "$target"
[ -z "$(ls -A "$HOME/.local/bin")" ]
receipt="$HOME/.local/bin/.synod-installed-$hash"
ln -s "$HOME/unrelated" "$receipt"
reject "Cannot record Synod installation" sh "$installer"
[ -L "$receipt" ]
[ -z "$(ls -A "$HOME/unrelated")" ]
[ ! -e "$target" ]
unlink "$receipt"

# A running Go maintenance job owns a directory. Another installer owns a file.
lock="$HOME/.local/bin/.synod-maintenance.lock"
printf '#!/bin/sh\nexit 0\n' > "$root/sleep"
chmod +x "$root/sleep"
mkdir "$lock"
reject "Cannot lock Synod installation" sh "$installer"
rmdir "$lock"
printf 'busy' > "$lock"
reject "Cannot lock Synod installation" sh "$installer"
[ "$(cat "$lock")" = busy ]
unlink "$lock"
unlink "$root/sleep"
[ ! -e "$target" ] && [ ! -e "$receipt" ] || exit 1

mv "$HOME/payload" "$HOME/valid"
printf 'corrupt' > "$HOME/payload"
reject "Invalid SHA-256" sh "$installer"
mv "$HOME/valid" "$HOME/payload"
printf '%s  %s\n' "$hash" "$ASSET" >> "$HOME/manifest"
reject "Invalid SHA-256" sh "$installer"
[ ! -e "$target" ]
printf '%s  %s\n' "$hash" "$ASSET" > "$HOME/manifest"
ln -s "$config" "$target"
reject "already exists" sh "$installer"
[ -L "$target" ]
unlink "$target"
printf 'unmanaged' > "$target"
reject "already exists" sh "$installer"
[ "$(cat "$target")" = unmanaged ]
unlink "$target"
# Run the documented command outside the checkout with only the downloaded script.
cp "$(dirname "$installer")/../plugins/synod/install.sh" "$HOME/install.sh"
(
    cd "$root"
    # Even losing just the closing brace must prevent all installer side effects.
    if sed '$d' "$HOME/install.sh" | sh 2> "$root/err"; then exit 1; fi
    [ -z "$(ls -A "$HOME/.local/bin")" ]
    (
        curl -fsSL https://synod.lockertools.org/install.sh | sh
    ) > "$root/out"
    grep -F 'Installed Synod v0.10.0' "$root/out"
    grep -F 'SHA-256 verified' "$root/out"
    grep -F 'export PATH="$HOME/.local/bin:$PATH"' "$root/out"
    grep -F "Configuration: $config" "$root/out"
)
[ -x "$target" ]
[ ! -L "$receipt" ] && [ -f "$receipt" ] && [ ! -s "$receipt" ]
cmp "$HOME/payload" "$target"
reject "already exists" sh "$installer"
unlink "$target"
export ASSET=synod-darwin-arm64
printf '%s  %s\n' "$hash" "$ASSET" > "$HOME/manifest"
PATH="$HOME/.local/bin:$PATH" SYSTEM=Darwin CPU=arm64 sh "$installer" > "$root/out"
grep -F 'Synod is available on PATH.' "$root/out"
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
export ASSET=synod-linux-amd64 CPU=x86_64 SYSTEM=Linux
printf '%s  %s\n' "${hash%% *}" "$ASSET" > "$HOME/manifest"
CLIENT=one "$plugin/launch" > "$root/one" &
first=$!
CLIENT=two "$plugin/launch" > "$root/two" &
second=$!
status=0
wait "$first" || status=$?
wait "$second" || status=$?
[ "$status" -eq 0 ]
[ ! -e "$lock" ]
cmp "$root/one" "$root/two"
[ "$(cat "$root/one")" = '{"fixture":true}' ]
[ -f "$HOME/.local/bin/.synod-installed-${hash%% *}" ]
printf '#!/bin/sh\ntouch "%s/ran"\n' "$HOME" > "$target"
reject 'Unverified Synod' "$plugin/launch"
[ ! -e "$HOME/ran" ]
mv "$target" "$target.legacy"
"$plugin/launch" > "$root/migrated"
cmp "$root/one" "$root/migrated"
cmp "$HOME/payload" "$target"
grep -F '/ran' "$target.legacy" >/dev/null
[ ! -e "$HOME/ran" ]
[ "$(cat "$config")" = preserve ]
