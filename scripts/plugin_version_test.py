"""Exercise the plugin version CLI against isolated Git and release fixtures."""

import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


SCRIPT = Path(__file__).with_name("plugin_version.py").resolve()
MANIFESTS = [
    f"plugins/synod/.{client}-plugin/plugin.json" for client in ("claude", "codex")
]
MINIMUM = "plugins/synod/minimum-version"
SKILL = "plugins/synod/skills/delegate/SKILL.md"
ASSETS = (
    "synod-darwin-amd64", "synod-darwin-arm64", "synod-linux-amd64", "synod-linux-arm64",
    "synod-windows-amd64.exe", "synod-windows-arm64.exe", "checksums.txt",
)


class PluginVersionTests(unittest.TestCase):
    def setUp(self) -> None:
        fixture = tempfile.TemporaryDirectory()
        self.addCleanup(fixture.cleanup)
        self.root = Path(fixture.name)
        self.git("init", "--quiet")
        self.set_versions("1.9.9")
        self.write(MINIMUM, "v0.0.2\n")
        self.write(SKILL, "Delegate using the role catalog.\n")
        self.write("cmd/synod/main.go", "package main\n")
        self.write(".agents/plugins/marketplace.json", "{}\n")
        self.base = self.commit()

    def write(self, name: str, contents: str) -> None:
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(contents, encoding="utf-8", newline="\n")

    def git(self, *args: str) -> str:
        return subprocess.run(
            ["git", "-c", "core.autocrlf=false", "-c", "user.name=Synod Tests",
             "-c", "user.email=synod-tests@example.com", "-c", "commit.gpgsign=false", *args],
            cwd=self.root, capture_output=True, encoding="utf-8", check=True
        ).stdout

    def commit(self) -> str:
        self.git("add", "--all")
        self.git("commit", "--quiet", "--message", "Fixture")
        return self.git("rev-parse", "HEAD").strip()

    def set_versions(self, version: str) -> None:
        for path in MANIFESTS:
            self.write(path, json.dumps({"name": "synod", "version": version}, indent=2) + "\n")

    def assert_versions(self, version: str) -> None:
        for path in MANIFESTS:
            manifest = json.loads((self.root / path).read_text(encoding="utf-8"))
            self.assertEqual(manifest, {"name": "synod", "version": version})

    def run_cli(self, command: str, *args: str, error: str | None = None) -> None:
        result = subprocess.run(
            [sys.executable, str(SCRIPT), command, "--base", self.base, *args],
            cwd=self.root, capture_output=True, encoding="utf-8"
        )
        if error is None:
            self.assertEqual(result.returncode, 0, result.stderr)
        else:
            self.assertNotEqual(result.returncode, 0, result.stderr)
            self.assertIn(error, result.stderr)

    def check_release(self, *, minimum: str = "v0.0.2", error: str | None = None,
                      asset_changes: dict[str, object] | None = None, **release_changes: object) -> None:
        assets = [{"name": name, "size": 20, "state": "uploaded"} for name in ASSETS]
        assets[-1].update(asset_changes or {})
        release = {
            "tag_name": minimum,
            "draft": False,
            "prerelease": False,
            "published_at": "2026-01-01T00:00:00Z",
            "assets": assets,
            **release_changes,
        }
        self.write("release.json", json.dumps(release))
        self.run_cli("check", "--release-json", "release.json", error=error)

    def test_patch_preparation_is_reproducible(self) -> None:
        self.write(SKILL, "Delegate using the updated role catalog.\n")
        self.run_cli("prepare")
        self.assert_versions("1.9.10")
        self.assertEqual((self.root / MINIMUM).read_bytes(), b"v0.0.2\n")
        patch = self.git("diff")
        self.run_cli("prepare")
        self.assertEqual(self.git("diff"), patch)
        self.check_release()

    def test_explicit_version_and_minimum(self) -> None:
        args = ("--version", "1.10.0", "--minimum", "v0.0.3")
        self.run_cli("prepare", *args)
        self.assert_versions("1.10.0")
        self.assertEqual((self.root / MINIMUM).read_bytes(), b"v0.0.3\n")
        patch = self.git("diff")
        self.run_cli("prepare", *args)
        self.assertEqual(self.git("diff"), patch)
        self.check_release(minimum="v0.0.3")

    def test_preparation_rejects_reuse_unstable_versions_and_downgrade(self) -> None:
        for option, value, error in (
            ("--version", "1.9.9", "must exceed the base"),
            ("--version", "1.9.8", "must exceed the base"),
            ("--version", "1.09.10", "must be a stable"),
            ("--version", "1.9.10-rc.1", "must be a stable"),
            ("--minimum", "0.0.3", "must be a stable"),
        ):
            with self.subTest(option=option, value=value):
                self.run_cli("prepare", option, value, error=error)
                self.assertEqual(self.git("diff"), "")
        self.set_versions("1.10.0")
        self.run_cli("prepare", error="Pass --version")
        self.run_cli("prepare", "--version", "1.9.10", error="cannot lower the current")
        self.assert_versions("1.10.0")

    def test_check_rejects_current_manifest_drift(self) -> None:
        self.write(MANIFESTS[0], '{"version": "1.10.0"}\n')
        self.check_release(error="Current plugin manifest versions differ")

    def test_check_rejects_package_changes_with_reused_or_lowered_versions(self) -> None:
        for path in (SKILL, ".agents/plugins/marketplace.json"):
            with self.subTest(path=path):
                original = (self.root / path).read_text(encoding="utf-8")
                self.write(path, "Edited\n")
                self.check_release(error="without a version higher")
                self.write(path, original)
        self.set_versions("1.9.8")
        self.check_release(error="without a version higher")

    def test_check_rejects_new_untracked_package_files(self) -> None:
        self.write("plugins/synod/skills/new-skill/SKILL.md", "New skill.\n")
        self.check_release(error="without a version higher")

    def test_check_accepts_binary_only_change(self) -> None:
        self.write("cmd/synod/main.go", "package main\n\nfunc main() {}\n")
        self.check_release()

    def test_check_accepts_base_without_a_minimum(self) -> None:
        (self.root / MINIMUM).unlink()
        self.base = self.commit()
        self.run_cli("prepare", "--minimum", "v0.0.2")
        self.check_release()

    def test_check_rejects_unpublished_release_and_wrong_tag(self) -> None:
        for changes in ({"draft": True}, {"prerelease": True}, {"published_at": None}, {"tag_name": "v0.0.3"}):
            with self.subTest(changes=changes):
                self.check_release(error="must be a published stable release", **changes)

    def test_check_rejects_incomplete_release(self) -> None:
        self.check_release(assets=[], error="synod-windows-arm64.exe")
        for changes in ({"name": "checksum.txt"}, {"size": 0}, {"size": True}, {"state": "new"}):
            with self.subTest(changes=changes):
                self.check_release(asset_changes=changes, error="checksums.txt")


if __name__ == "__main__":
    unittest.main()
