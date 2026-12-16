"""Prepare and check the package version shared by both Synod plugins."""

import argparse
import json
from pathlib import Path
import re
import subprocess


PLUGIN = Path("plugins/synod")
MANIFESTS = [PLUGIN / f".{client}-plugin/plugin.json" for client in ("claude", "codex")]
MINIMUM = PLUGIN / "minimum-version"
PACKAGE_PATHS = (PLUGIN.as_posix(), ".agents/plugins/marketplace.json", ".claude-plugin/marketplace.json")
STABLE_VERSION = r"(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)"
RELEASE_ASSETS = {
    f"synod-{os}-{arch}{suffix}"
    for os, suffix in (("darwin", ""), ("linux", ""), ("windows", ".exe"))
    for arch in ("amd64", "arm64")
} | {"checksums.txt"}
Version = tuple[int, int, int]


def git(*args: str) -> str:
    return subprocess.run(
        ["git", *args], capture_output=True, encoding="utf-8", check=True
    ).stdout


def read_object(contents: str, source: str) -> dict[str, object]:
    value = json.loads(contents)
    if not isinstance(value, dict):
        raise ValueError(f"{source} must be a JSON object")
    return value


def parse_version(value: object, source: str, prefix: str = "") -> Version:
    if not isinstance(value, str) or not re.fullmatch(prefix + STABLE_VERSION, value):
        raise ValueError(f"{source} must be a stable {prefix}MAJOR.MINOR.PATCH version")
    major, minor, patch = value[len(prefix):].split(".")
    return int(major), int(minor), int(patch)


def common_version(versions: list[Version], source: str) -> Version:
    if len(set(versions)) != 1:
        raise ValueError(f"{source} plugin manifest versions differ")
    return versions[0]


def read_minimum() -> str:
    minimum = MINIMUM.read_bytes().decode("utf-8").rstrip("\n")
    parse_version(minimum, str(MINIMUM), "v")
    return minimum


def prepare(base: Version, manifests: list[dict[str, object]], current: list[Version],
            version: str | None, minimum: str | None) -> None:
    current_version = max(current)
    if version is None:
        major, minor, patch = base
        if (major, minor, patch + 1) < current_version:
            raise ValueError("The next patch would lower the current plugin version. Pass --version.")
        version = f"{major}.{minor}.{patch + 1}"
    else:
        selected = parse_version(version, "Plugin version")
        if selected <= base or selected < current_version:
            raise ValueError("Plugin version must exceed the base version and cannot lower the current version")
    if minimum is None:
        read_minimum()
    else:
        parse_version(minimum, "Minimum Synod version", "v")

    for path, manifest in zip(MANIFESTS, manifests):
        if manifest["version"] != version:
            manifest["version"] = version
            path.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n",
                            encoding="utf-8", newline="\n")
    if minimum is not None:
        MINIMUM.write_text(minimum + "\n", encoding="utf-8", newline="\n")


def check_release(minimum: str, release_json: Path) -> None:
    release = read_object(release_json.read_text(encoding="utf-8"), str(release_json))
    published_at = release.get("published_at")
    if (release.get("tag_name") != minimum or release.get("draft") is not False
            or release.get("prerelease") is not False
            or not isinstance(published_at, str) or not published_at.strip()):
        raise ValueError(f"Minimum Synod version {minimum} must be a published stable release")

    assets = release.get("assets")
    if not isinstance(assets, list):
        raise ValueError(f"Minimum release {minimum} must have an assets list")
    uploaded = set()
    for asset in assets:
        if isinstance(asset, dict):
            name, size = asset.get("name"), asset.get("size")
            if isinstance(name, str) and type(size) is int and size > 0 and asset.get("state") == "uploaded":
                uploaded.add(name)
    missing = RELEASE_ASSETS - uploaded
    if missing:
        raise ValueError(f"Minimum release {minimum} lacks uploaded, nonempty assets ({', '.join(sorted(missing))})")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    prepare_command = commands.add_parser("prepare")
    prepare_command.add_argument("--base", required=True)
    prepare_command.add_argument("--version")
    prepare_command.add_argument("--minimum")
    check_command = commands.add_parser("check")
    check_command.add_argument("--base", required=True)
    check_command.add_argument("--release-json", required=True, type=Path)
    args = parser.parse_args()

    try:
        base_commit = git("rev-parse", "--verify", "--end-of-options", f"{args.base}^{{commit}}").strip()
        base = common_version([
            parse_version(read_object(git("show", f"{base_commit}:{path.as_posix()}"), str(path)).get("version"),
                          f"Base {path}")
            for path in MANIFESTS
        ], "Base")
        manifests = [read_object(path.read_text(encoding="utf-8"), str(path)) for path in MANIFESTS]
        current = [parse_version(manifest.get("version"), str(path)) for path, manifest in zip(MANIFESTS, manifests)]

        if args.command == "prepare":
            prepare(base, manifests, current, args.version, args.minimum)
        else:
            version = common_version(current, "Current")
            if version <= base and (
                git("diff", "--no-ext-diff", "--name-only", base_commit, "--", *PACKAGE_PATHS)
                or git("ls-files", "--others", "--exclude-standard", "--", *PACKAGE_PATHS)
            ):
                raise ValueError("The plugin package changed without a version higher than the base")
            check_release(read_minimum(), args.release_json)
    except subprocess.CalledProcessError as error:
        parser.exit(1, f"{parser.prog}: {error.stderr.strip()}\n")
    except (OSError, ValueError) as error:
        parser.exit(1, f"{parser.prog}: {error}\n")


if __name__ == "__main__":
    main()
