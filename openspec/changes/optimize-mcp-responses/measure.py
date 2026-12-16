"""Measure complete Synod catalog responses over stdio with a cached tokenizer."""

import argparse
import hashlib
import json
from importlib.metadata import version
import os
from pathlib import Path
import select
import subprocess
import tempfile
import tomllib
from typing import Any

import tiktoken

JsonObject = dict[str, Any]
Choice = tuple[str, ...]
DIR = Path(__file__).resolve().parent
REPO = DIR.parents[2]
GUIDE = (
    "Read ordered role preferences. For rows use role_fields and preference_fields. "
    "choice_indices index choices from zero. Missing trailing fields are absent."
)
MODEL_CALL = {"name": "synod_roles", "arguments": {}}
MARGIN_BYTES = 64


def json_text(value: Any) -> str:
    # Go's json.Marshal also escapes HTML characters and the two Unicode separators.
    return json.dumps(value, ensure_ascii=False, separators=(",", ":")).translate(
        str.maketrans({char: f"\\u{ord(char):04x}" for char in "<>&\u2028\u2029"})
    )


def capture(binary: Path, fixture: Path, compact: bool) -> tuple[JsonObject, JsonObject]:
    commands: list[tuple[str, JsonObject]] = [
        ("initialize", {
            "protocolVersion": "2024-11-05",
            "capabilities": {},
            "clientInfo": {"name": "synod-measure", "version": "1"},
        }),
        ("notifications/initialized", {}),
        ("tools/list", {}),
        ("tools/call", MODEL_CALL),
    ]
    args = [str(binary.resolve()), "--config", str(fixture.resolve())]
    with subprocess.Popen(
        args + (["--compact"] if compact else []),
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, encoding="utf-8",
    ) as process:
        assert process.stdin is not None and process.stdout is not None
        results: list[JsonObject] = []
        try:
            for index, (method, params) in enumerate(commands):
                message = {"jsonrpc": "2.0", "method": method, "params": params}
                notification = method.startswith("notifications/")
                if not notification:
                    message["id"] = index
                process.stdin.write(json_text(message) + "\n")
                process.stdin.flush()
                if not notification:
                    if not select.select([process.stdout], [], [], 5)[0]:
                        raise TimeoutError(f"{fixture}: {method}")
                    reply = json.loads(process.stdout.readline())
                    assert reply.get("id") == index and "result" in reply, reply
                    results.append(reply["result"])
            process.stdin.close()
            assert process.wait(timeout=5) == 0
            assert process.stdout.read() == ""
        finally:
            if process.poll() is None:
                process.kill()
    _, listing, result = results
    tool, = listing["tools"]
    assert tool["name"] == MODEL_CALL["name"] and tool["annotations"]["readOnlyHint"]
    assert tool["inputSchema"] == {"type": "object", "additionalProperties": False}
    content, = result["content"]
    assert content["type"] == "text" and "structuredContent" not in result
    assert not result.get("isError")
    return listing, result


def variants(roles: list[JsonObject], indexed: bool) -> JsonObject:
    has_description = any("description" in role for role in roles)
    has_effort = any("effort" in pref for role in roles for pref in role["preferences"])
    choices: dict[Choice, int] = {}
    rows = []
    for role in roles:
        preferences: list[Choice | int] = []
        for pref in role["preferences"]:
            choice = (pref["model"], pref["effort"]) if "effort" in pref else (pref["model"],)
            preferences.append(choices.setdefault(choice, len(choices)) if indexed else choice)
        row = [role["name"], preferences]
        if "description" in role:
            row.append(role["description"])
        rows.append(row)
    result: JsonObject = {
        "role_fields": ["name", "choice_indices" if indexed else "preferences"]
        + (["description"] if has_description else []),
        "preference_fields": ["model"] + (["effort"] if has_effort else []),
    }
    if indexed:
        result["choices"] = list(choices)
    result["roles"] = rows
    return result


def decode(text: str) -> JsonObject:
    data = json.loads(text)
    if "role_fields" not in data:
        return data
    roles = []
    for row in data["roles"]:
        role = dict(zip(data["role_fields"], row))
        preferences = role.pop("choice_indices", None)
        if preferences is not None:
            role["preferences"] = [data["choices"][index] for index in preferences]
        role["preferences"] = [
            dict(zip(data["preference_fields"], value)) for value in role["preferences"]
        ]
        roles.append(role)
    return {"roles": roles}


def generated_fixtures(example: Path) -> dict[str, str]:
    roles = tomllib.loads(example.read_text(encoding="utf-8"))["roles"]
    choices = (("primary/reasoner", "xhigh"), ("local/reviewer", "high"), ("primary/researcher",))

    def tables(entries: list[tuple[str, tuple[Choice, ...]]]) -> str:
        result = []
        for name, candidates in entries:
            description = roles.get(name, {}).get("description")
            result.append(f"[roles.{json.dumps(name, ensure_ascii=False)}]")
            if description is not None:
                result.append(f"description = {json.dumps(description, ensure_ascii=False)}")
            prefs = ", ".join(
                "{ " + ", ".join(f"{key} = {json.dumps(value, ensure_ascii=False)}"
                for key, value in zip(("model", "effort"), choice)) + " }"
                for choice in candidates
            )
            result.append(f"preferences = [{prefs}]")
        return "\n".join(result) + "\n"

    return {
        "design-shared": tables([(name, choices) for name in sorted(roles)]),
        "holdout-small": tables([("a", (("p/a",), ("p/b",), ("p/c",), ("p/d",)))]),
        "holdout-short-repeats": tables([
            ("a", (("p/a",), ("p/b",), ("p/a",))),
            ("b", (("p/b",), ("p/a",), ("p/b",))),
        ]),
        "holdout-unicode": tables([
            ("改訂", (("共同/日本語言語モデル",), ("共同/日本語言語モデル",))),
            ("校閲", (("共同/日本語言語モデル",), ("p/y",))),
        ]),
        "holdout-hyphens-96": tables([("r0", (("p/m" + "-" * 96,),) * 2)]),
        "holdout-hyphens-128": tables([("r0", (("p/m" + "-" * 128,),) * 2)]),
        "holdout-distinct": tables([
            (f"r{i}", ((f"online/deploy-v0123-{i:02}", "medium"),)) for i in range(10)
        ]),
    }


def offline_tokenizer() -> tiktoken.Encoding:
    cache = os.getenv("TIKTOKEN_CACHE_DIR", os.getenv("DATA_GYM_CACHE_DIR", ""))
    if not cache and not {"TIKTOKEN_CACHE_DIR", "DATA_GYM_CACHE_DIR"} & os.environ.keys():
        cache = str(Path(tempfile.gettempdir()) / "data-gym-cache")
    ranks = Path(cache) / "fb374d419588a4632f3f557e76b4b70aebbca790"
    expected = "446a9538cb6c348e3516120d7c08b09f57c36495e2acfffe59a5bf8b0cfb1a2d"
    if not cache or not ranks.is_file() or hashlib.sha256(ranks.read_bytes()).hexdigest() != expected:
        raise SystemExit("A verified o200k_base vocabulary is required in the tiktoken cache.")
    return tiktoken.get_encoding("o200k_base")


def main() -> None:
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("baseline", type=Path)
    cli.add_argument("output", type=Path)
    cli.add_argument("--adaptive", type=Path)
    args = cli.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    example = REPO / "synod.example.toml"
    tokenizer = offline_tokenizer()

    def count(value: str) -> int:
        return len(tokenizer.encode_ordinary(value))

    print(f"tiktoken {version('tiktoken')} {tokenizer.name}")
    print(f"Estimator: UTF-8 bytes / 4, margin > {MARGIN_BYTES / 4:g} estimated tokens")
    print("One tool definition, empty-argument call and single returned text per session")
    print("fixture             v1/in/idx tokens   v1/in/idx bytes  picked  v1/opt total  TOML SHA-256")
    totals = [0, 0]
    generated = generated_fixtures(example)
    for name, value in generated.items():
        (args.output / f"{name}.toml").write_text(value, encoding="utf-8")
    fixtures = [example, *sorted((REPO / "testdata/compact").glob("*.toml")),
                *(args.output / f"{name}.toml" for name in generated)]
    for fixture in fixtures:
        listing, result = capture(args.baseline, fixture, compact=False)
        v1 = result["content"][0]["text"]
        (args.output / f"{fixture.stem}.v1.json").write_text(
            json_text({"tools/list": listing, "tools/call": result}) + "\n", encoding="utf-8",
        )
        catalog = json.loads(v1)
        texts = [v1, *(json_text(variants(catalog["roles"], indexed)) for indexed in (False, True))]
        assert all(decode(text) == catalog for text in texts), fixture
        sizes = [len(text.encode("utf-8")) for text in texts]
        tokens = [count(text) for text in texts]
        selected = 1 if sizes[1] <= sizes[2] else 2
        if sizes[0] - sizes[selected] <= MARGIN_BYTES:
            selected = 0

        definitions = listing["tools"]
        v1_total = count(json_text(definitions)) + count(json_text(MODEL_CALL)) + tokens[0]
        if args.adaptive:
            adapted_list, adapted_result = capture(args.adaptive, fixture, compact=True)
            actual = adapted_result["content"][0]["text"]
            assert actual == texts[selected], (fixture, actual, texts[selected])
            assert decode(actual) == catalog, fixture
            definitions = adapted_list["tools"]
            assert definitions[0]["description"] == GUIDE
            assert capture(args.adaptive, fixture, compact=False) == (listing, result)
            (args.output / f"{fixture.stem}.adaptive.json").write_text(
                json_text({"tools/list": adapted_list, "tools/call": adapted_result}) + "\n",
                encoding="utf-8",
            )
        else:
            definitions = [{**definitions[0], "description": GUIDE}]
        opt_total = count(json_text(definitions)) + count(json_text(MODEL_CALL)) + tokens[selected]
        totals[0] += v1_total
        totals[1] += opt_total
        digest = hashlib.sha256(fixture.read_bytes()).hexdigest()
        picked = ("v1", "inline", "indexed")[selected]
        print(
            f"{fixture.stem:21} {str(tokens):18} {str(sizes):17}"
            f" {picked:8} {v1_total:4}/{opt_total:<4} {digest}"
        )
    print(f"Aggregate tool context {totals[0]} → {totals[1]} tokens")


if __name__ == "__main__":
    main()
