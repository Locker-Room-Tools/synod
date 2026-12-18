"""Check OpenCode registration and the registered Synod command without a model."""

import base64
import http.client
import json
import re
import secrets
import subprocess
import tempfile
import time
from pathlib import Path

from client_smoke import CLIENT, ROOT, TIMEOUT, Rpc, check, client_environment, run, session


def check_servers(cwd: Path, env: dict[str, str], expected: dict[str, str]) -> None:
    password = secrets.token_hex()
    token = base64.b64encode(f"opencode:{password}".encode()).decode()
    log = cwd / "server.log"
    with log.open("wb") as output, subprocess.Popen(
        ["opencode", "serve", "--hostname", "127.0.0.1", "--port", "0"],
        cwd=cwd, env={**env, "OPENCODE_PASSWORD": password}, stdin=subprocess.DEVNULL,
        stdout=output, stderr=subprocess.STDOUT,
    ) as server:
        try:
            deadline = time.monotonic() + TIMEOUT
            statuses: dict[str, str] = {}
            while time.monotonic() < deadline and server.poll() is None:
                time.sleep(0.2)
                port = re.search(rb"http://127\.0\.0\.1:(\d+)", log.read_bytes())
                if not port:
                    continue
                client = http.client.HTTPConnection("127.0.0.1", int(port[1]), timeout=5)
                try:
                    client.request("GET", "/api/mcp", headers={"Authorization": f"Basic {token}"})
                    response = client.getresponse()
                    check(response.status == 200, f"OpenCode MCP status returned HTTP {response.status}")
                    rows = json.load(response)["data"]
                finally:
                    client.close()
                statuses = {row["name"]: row["status"]["status"] for row in rows}
                if statuses == expected:
                    return
            raise RuntimeError(f"Expected {expected}, got {statuses}. {log.read_text()}")
        finally:
            server.terminate()
            try:
                server.wait(timeout=5)
            except subprocess.TimeoutExpired:
                server.kill()


def check_review(rpc: Rpc, model: str) -> None:
    result = rpc.request("tools/call", {"name": "synod_roles", "arguments": {}})
    roles = json.loads(result["content"][0]["text"])["roles"]
    review = next(role for role in roles if role["name"] == "review")
    check(review["preferences"] == [{"model": model, "effort": "xhigh"}, {"model": "local/reviewer"}],
          f"Unexpected review preferences: {review}")


def main() -> None:
    with tempfile.TemporaryDirectory(prefix="synod opencode ") as tmp:
        root = Path(tmp).resolve()
        cwd = root / "unrelated"
        cwd.mkdir()
        env = client_environment(root)
        env.update(OPENCODE_DISABLE_AUTOUPDATE="1", OPENCODE_DISABLE_MODELS_FETCH="1",
                   XDG_STATE_HOME=str(root / "state"), NO_PROXY="127.0.0.1,localhost")
        binary = root / "synod"
        run(["go", "build", "-o", str(binary), "./cmd/synod"], ROOT, timeout=300)
        catalog = Path(env["HOME"]) / ".config/synod/synod.toml"
        catalog.parent.mkdir(parents=True)
        example = (ROOT / "synod.example.toml").read_text(encoding="utf-8")
        catalog.write_text(example, encoding="utf-8")

        # A cold OpenCode service can return an empty list before loading its configuration.
        config = Path(env["XDG_CONFIG_HOME"]) / "opencode/opencode.json"
        config.parent.mkdir()
        other = {"type": "local", "command": ["unused"], "disabled": True}
        original = {"mcp": {"servers": {"other": other}}}
        config.write_text(json.dumps(original), encoding="utf-8")
        run(["opencode", "mcp", "add", "synod", "--global", "--", str(binary)], root, env)
        settings = json.loads(config.read_text(encoding="utf-8"))
        command = settings["mcp"]["servers"]["synod"]["command"]
        check(command == [str(binary)], f"Unexpected server command: {command}")
        check_servers(cwd, env, {"synod": "connected", "other": "disabled"})
        print("OpenCode: registered Synod and connected from another directory")

        with session(command, cwd, env) as rpc:
            rpc.request("initialize", {"protocolVersion": "2025-11-25", "capabilities": {}, "clientInfo": CLIENT})
            rpc.send({"jsonrpc": "2.0", "method": "notifications/initialized"})
            tools = rpc.request("tools/list", {})["tools"]
            check(any(tool["name"] == "synod_roles" for tool in tools), "Missing synod_roles")
            check_review(rpc, "primary/reasoner")
            updated = example.replace("primary/reasoner", "primary/updated")
            catalog.write_text(updated, encoding="utf-8")
            check_review(rpc, "primary/reasoner")
            run([*command, "reload"], cwd, env)
            check_review(rpc, "primary/updated")
        print("Direct MCP: discovery, review fallback order, filtering, omitted effort and reload passed")

        del settings["mcp"]["servers"]["synod"]
        check(settings == original, "Registration changed unrelated settings")
        config.write_text(json.dumps(settings), encoding="utf-8")
        check_servers(cwd, env, {"other": "disabled"})
        check(catalog.read_text(encoding="utf-8") == updated, "Removal changed the catalog")
        print("OpenCode: removed only Synod and preserved the catalog")


if __name__ == "__main__":
    main()
