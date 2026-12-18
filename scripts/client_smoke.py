#!/usr/bin/env python3
"""Exercise the local marketplace with installed clients and probe their cached MCP commands."""

import hashlib
import json
import os
import queue
import shutil
import subprocess
import sys
import tempfile
import threading
import time
from collections.abc import Iterator
from contextlib import contextmanager
from functools import partial
from http.server import HTTPServer, SimpleHTTPRequestHandler
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parents[1]
PLUGIN = "synod@synod-local"
ROLE = "проверка"
DESCRIPTION = "確認"
MODEL = "unit/one"
CATALOG = f"[roles.'{ROLE}']\ndescription = '{DESCRIPTION}'\npreferences = [{{model='{MODEL}'}}]\n"
CLIENT = {"name": f"Synod smoke {ROLE}", "version": "1.0"}
TIMEOUT = 45
WINDOWS = os.name == "nt"


def check(condition: object, message: str) -> None:
    if not condition:
        raise RuntimeError(message)


def run(command: list[str], cwd: Path, env: dict[str, str] | None = None,
        timeout: int = TIMEOUT) -> str:
    return subprocess.run(command, cwd=cwd, env=env, stdin=subprocess.DEVNULL, capture_output=True,
                          encoding="utf-8", errors="replace", timeout=timeout, check=True).stdout


class Rpc:
    def __init__(self, process: subprocess.Popen[bytes]) -> None:
        assert process.stdin is not None and process.stdout is not None
        self.stdin = process.stdin
        self.lines: queue.Queue[bytes] = queue.Queue()
        self.next_id = 1

        def read() -> None:
            assert process.stdout is not None
            while line := process.stdout.readline():
                self.lines.put(line)
            self.lines.put(b"")

        threading.Thread(target=read, daemon=True).start()

    def send(self, message: dict[str, Any]) -> None:
        self.stdin.write((json.dumps(message, ensure_ascii=False) + "\n").encode("utf-8"))
        self.stdin.flush()

    def request(self, method: str, params: dict[str, Any]) -> dict[str, Any]:
        request_id = self.next_id
        self.next_id += 1
        self.send({"jsonrpc": "2.0", "id": request_id, "method": method, "params": params})
        deadline = time.monotonic() + TIMEOUT
        while True:
            try:
                line = self.lines.get(timeout=max(0, deadline - time.monotonic()))
            except queue.Empty as error:
                raise RuntimeError(f"Timed out waiting for {method}") from error
            check(line, f"Process closed stdout during {method}")
            message = json.loads(line)
            if message.get("id") == request_id:
                check("result" in message, f"{method} failed: {message}")
                return message["result"]


@contextmanager
def session(command: list[str], cwd: Path, env: dict[str, str]) -> Iterator[Rpc]:
    with tempfile.TemporaryFile() as stderr, subprocess.Popen(
        command, cwd=cwd, env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=stderr,
    ) as process:
        rpc = Rpc(process)
        try:
            yield rpc
            rpc.stdin.close()
            check(process.wait(timeout=TIMEOUT) == 0, f"Exit status: {process.returncode}")
            while line := rpc.lines.get(timeout=TIMEOUT):
                json.loads(line)
        except Exception as error:
            if process.poll() is None:
                process.kill()
            process.wait(timeout=TIMEOUT)
            stderr.seek(0)
            raise RuntimeError(f"{command}: {error}\n{stderr.read().decode('utf-8', errors='replace')}") from error


def client_environment(root: Path) -> dict[str, str]:
    env = {key: value for key, value in os.environ.items() if key.upper() in {
        "PATH", "LANG", "LC_ALL", "SYSTEMROOT", "WINDIR", "COMSPEC", "PATHEXT",
        "PROGRAMFILES", "PROGRAMFILES(X86)", "PROGRAMDATA", "SYSTEMDRIVE",
    }}
    for key in ("HOME", "USERPROFILE", "CODEX_HOME", "CLAUDE_CONFIG_DIR", "APPDATA", "LOCALAPPDATA",
                "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "TMPDIR", "TEMP", "TMP"):
        name = {"USERPROFILE": "HOME", "TMPDIR": "TMP", "TEMP": "TMP"}.get(key, key)
        path = root / name.lower().replace("_", " ")
        path.mkdir(exist_ok=True)
        env[key] = str(path)
    env.update(CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC="1", DISABLE_TELEMETRY="1",
               GIT_CONFIG_NOSYSTEM="1", GIT_TERMINAL_PROMPT="0", NO_PROXY="")
    for name in ("HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY"):
        env[name] = "http://127.0.0.1:1"
    (Path(env["CODEX_HOME"]) / "config.toml").write_text('cli_auth_credentials_store = "file"\n', encoding="utf-8")
    return env


def install_clients(marketplace: Path, cwd: Path, env: dict[str, str]) -> dict[str, Path]:
    for catalog in (".agents/plugins/marketplace.json", ".claude-plugin/marketplace.json"):
        target = marketplace / catalog
        target.parent.mkdir(parents=True)
        shutil.copy2(ROOT / catalog, target)
    shutil.copytree(ROOT / "plugins/synod", marketplace / "plugins/synod")

    run(["codex", "plugin", "marketplace", "add", str(marketplace)], cwd, env)
    codex = json.loads(run(["codex", "plugin", "add", "--json", PLUGIN], cwd, env))
    check(codex["pluginId"] == PLUGIN, f"Wrong Codex plugin installed: {codex}")

    run(["claude", "plugin", "marketplace", "add", str(marketplace)], cwd, env)
    run(["claude", "plugin", "install", PLUGIN], cwd, env)
    installed = json.loads(run(["claude", "plugin", "list", "--json"], cwd, env))
    claude = next((plugin for plugin in installed if plugin["id"] == PLUGIN and plugin["enabled"]), None)
    if claude is None:
        raise RuntimeError("Claude did not enable the Synod plugin")
    return {"Codex": Path(codex["installedPath"]), "Claude": Path(claude["installPath"])}


def manifest_command(client: str, installed: Path, cwd: Path) -> tuple[list[str], Path]:
    path = installed / (".codex-mcp.json" if client == "Codex" else ".mcp.json")
    manifest = json.loads(path.read_text(encoding="utf-8"))["mcpServers"]["synod"]
    launch_cwd = installed / manifest["cwd"] if "cwd" in manifest else cwd
    target = launch_cwd / manifest["command"].replace("${CLAUDE_PLUGIN_ROOT}", str(installed))
    args = manifest.get("args", [])
    if WINDOWS:
        # CMD resolves the extensionless launch name through PATHEXT.
        return [os.environ["COMSPEC"], "/d", "/c", "call", str(target), *args], launch_cwd
    return [str(target), *args], launch_cwd


def check_roles(result: dict[str, Any]) -> None:
    check(not result.get("isError"), f"Role lookup failed: {result}")
    rows = json.loads(result["content"][0]["text"])["roles"]
    check(rows == [{"name": ROLE, "description": DESCRIPTION, "preferences": [{"model": MODEL}]}],
          f"Unicode role lookup returned {rows}")


def probe_mcp(command: list[str], cwd: Path, env: dict[str, str], version: str) -> None:
    with session(command, cwd, env) as rpc:
        init = rpc.request("initialize", {"protocolVersion": "2025-11-25", "capabilities": {}, "clientInfo": CLIENT})
        check(init["serverInfo"]["name"] == "synod" and init["serverInfo"]["version"] == version,
              f"Unexpected MCP server: {init}")
        rpc.send({"jsonrpc": "2.0", "method": "notifications/initialized"})
        tools = rpc.request("tools/list", {})["tools"]
        check(any(tool["name"] == "synod_roles" and "choice_indices" in tool["description"] for tool in tools),
              f"Compact role tool missing: {tools}")
        check_roles(rpc.request("tools/call", {"name": "synod_roles", "arguments": {}}))


def probe_codex(cwd: Path, env: dict[str, str], version: str) -> None:
    codex = shutil.which("codex", path=env["PATH"])
    if codex is None:
        raise RuntimeError("Codex CLI missing from PATH")
    if WINDOWS:
        env = {**env, "PATH": os.pathsep.join((str(Path(codex).parent), str(Path(env["SYSTEMROOT"]) / "System32")))}
    with session([codex, "app-server"], cwd, env) as rpc:
        init = rpc.request("initialize", {"clientInfo": CLIENT})
        check(Path(init["codexHome"]).resolve() == Path(env["CODEX_HOME"]).resolve(), "Codex used another home")
        rpc.send({"method": "initialized"})
        thread = rpc.request("thread/start", {"cwd": str(cwd), "ephemeral": True})["thread"]
        servers = rpc.request("mcpServerStatus/list", {"serverName": "synod", "threadId": thread["id"]})["data"]
        check(any(server.get("pluginId") == PLUGIN and (server.get("serverInfo") or {}).get("version") == version
                  and "synod_roles" in server["tools"] for server in servers), f"Codex did not start Synod: {servers}")
        skills = rpc.request("skills/list", {"cwds": [str(cwd)]})["data"]
        check(any(skill.get("pluginId") == PLUGIN and skill["enabled"] and skill["name"] == "synod:delegate"
                  for entry in skills for skill in entry["skills"]), "Codex did not discover the delegation skill")
        check_roles(rpc.request("mcpServer/tool/call", {
            "threadId": thread["id"], "server": "synod", "tool": "synod_roles", "arguments": {},
        }))
    print("Codex client: installed, skill and MCP server discovered, Unicode role lookup passed")


def probe_claude(cwd: Path, env: dict[str, str]) -> None:
    try:
        result = run(["claude", "mcp", "list"], cwd, env)
    except subprocess.CalledProcessError as error:
        output = f"{error.stdout}{error.stderr}".lower()
        if any(message in output for message in ("not logged in", "please run /login", "login required")):
            print("::notice::Claude client: installed. UNVERIFIED discovery and launch (login required)")
            return
        raise
    entry = next((line for line in result.splitlines() if "plugin:synod:synod:" in line), "")
    if "not trusted" in entry.lower():
        print("::notice::Claude client: installed and MCP server discovered. UNVERIFIED client launch (folder not trusted)")
    elif entry.rpartition(" - ")[2].strip().lower() in ("connected", "✓ connected"):
        print("Claude client: installed, MCP server discovered and connected")
    else:
        raise RuntimeError(f"Claude MCP discovery failed: {result}")


@contextmanager
def local_release(package: Path, release: Path) -> Iterator[None]:
    # Only redirect the installer inside this disposable client cache.
    script = package / ("install.ps1" if WINDOWS else "install.sh")
    original = script.read_bytes()
    source = b"https://github.com/Locker-Room-Tools/synod/releases/latest/download"
    check(original.count(source) == 1, f"Unexpected download URL in {script}")
    handler = partial(SimpleHTTPRequestHandler, directory=str(release))
    with HTTPServer(("127.0.0.1", 0), handler) as server:
        url = f"http://127.0.0.1:{server.server_port}".encode()
        fixture = original.replace(source, url).replace(b"--proto '=https'", b"--proto '=http'")
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        try:
            script.write_bytes(fixture)
            yield
        finally:
            server.shutdown()
            thread.join()
            script.write_bytes(original)


def main() -> None:
    with tempfile.TemporaryDirectory(prefix="Synod client smoke ") as directory:
        root = Path(directory).resolve()
        cwd = root / "unrelated work"
        cwd.mkdir()
        env = client_environment(root)
        version = (ROOT / "plugins/synod/minimum-version").read_text(encoding="utf-8").strip()
        home = Path(env["HOME"])
        catalog = home / ".config/synod/synod.toml"
        catalog.parent.mkdir(parents=True)
        catalog.write_text(CATALOG, encoding="utf-8", newline="\n")
        binary = home / ".local/bin" / ("synod.exe" if WINDOWS else "synod")
        release = root / "release"
        release.mkdir()
        goos, arch = run(["go", "env", "GOOS", "GOARCH"], ROOT).split()
        asset = release / f"synod-{goos}-{arch}{binary.suffix}"
        run(["go", "build", "-ldflags", f"-X main.version={version}", "-o", str(asset), "./cmd/synod"], ROOT, timeout=300)
        digest = hashlib.sha256(asset.read_bytes()).hexdigest()
        receipt = binary.parent / f".synod-installed-{digest}"
        (release / "checksums.txt").write_text(f"{digest}  {asset.name}\n", encoding="ascii", newline="\n")

        installed = install_clients(root / "local marketplace", cwd, env)
        launcher_env = {**env, "PATH": str(Path(env["SYSTEMROOT"]) / "System32")} if WINDOWS else env
        for client, package in installed.items():
            check(package.resolve().is_relative_to(root), f"Unexpected cache location: {package}")
            command, launch_cwd = manifest_command(client, package, cwd)
            binary.unlink(missing_ok=True)
            receipt.unlink(missing_ok=True)
            with local_release(package, release):
                probe_mcp(command, launch_cwd, {**launcher_env, "NO_PROXY": "127.0.0.1"}, version)
            check(receipt.read_bytes() == b"" and hashlib.sha256(binary.read_bytes()).hexdigest() == digest,
                  f"{client} failed to install the verified fixture")
            probe_mcp(command, launch_cwd, launcher_env, version)
            print(f"{client} installed command: cold install, offline restart, Unicode roles and stdin shutdown")

        probe_claude(cwd, env)
        probe_codex(cwd, env, version)


if __name__ == "__main__":
    try:
        sys.stdout.reconfigure(line_buffering=True)
        main()
    except subprocess.CalledProcessError as error:
        sys.exit(f"{error}\n{error.stdout}{error.stderr}")
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as error:
        sys.exit(str(error))
