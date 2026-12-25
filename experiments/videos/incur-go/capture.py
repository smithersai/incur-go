"""Run the example for real and record what it printed.

The product and engineering videos read their terminal text from the files this
writes, so nothing shown as output is typed by hand.

    python3 capture.py            # needs Go 1.25+ and the Go module proxy
"""
import json
import os
import pathlib
import re
import statistics
import subprocess
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
EXAMPLE = HERE / "example"
CALL = ('{"jsonrpc":"2.0","id":2,"method":"tools/call",'
        '"params":{"name":"check","arguments":{"sku":"bolt","min":5}}}')
RUNS = {
    "ok": (["check", "bolt"], None),
    "json": (["check", "nut", "--json"], None),
    "bad": (["check", "bolt", "--min", "lots"], None),
    "llms": (["--llms"], None),
    "mcp_ok": (["--mcp"], CALL),
    "mcp_bad": (["--mcp"], CALL.replace('"min":5', '"min":"lots"')),
}


def run(cmd, **kw):
    return subprocess.run(cmd, text=True, capture_output=True, **kw)


def main():
    out = {}
    with tempfile.TemporaryDirectory() as tmp:
        binary = os.path.join(tmp, "stock")
        subprocess.run(["go", "build", "-o", binary, "."], cwd=EXAMPLE, check=True)
        for key, (argv, stdin) in RUNS.items():
            p = run([binary, *argv], input=(stdin + "\n") if stdin else "", cwd=tmp)
            out[key] = {"argv": argv, "stdin": stdin, "stdout": p.stdout, "exit": p.returncode}
    tests = run(["go", "test", "-count=1", "-v", "."], cwd=EXAMPLE)
    out["tests"] = {
        "exit": tests.returncode,
        "passed": re.findall(r"^--- PASS: (\w+)", tests.stdout, re.M),
        "failed": re.findall(r"^--- FAIL: (\w+)", tests.stdout, re.M),
    }
    stacks = {}
    for name, body in re.findall(r": (\w+), innermost first:\n((?: {8}\S.*\n)+)", tests.stdout):
        stacks[name] = [line.strip() for line in body.splitlines()]
    out["stacks"] = stacks
    (HERE / "data/transcript.json").write_text(json.dumps(out, indent=1) + "\n")

    bench = run(["go", "test", "-run", "x", "-bench", ".", "-count=5", "-cpu", "1", "."], cwd=EXAMPLE)
    rows = {}
    for name, ns, size, allocs in re.findall(
            r"^BenchmarkDoor/(\w+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op", bench.stdout, re.M):
        rows.setdefault(name, []).append((float(ns), int(size), int(allocs)))
    result = {
        "note": "In-process, one CPU. Includes building the request and decoding the reply. "
                "The mcp row starts a server for every call.",
        "go": run(["go", "version"]).stdout.split()[2],
        "runs": 5,
        "doors": {k: {"median_us": round(statistics.median(r[0] for r in v) / 1000, 1),
                      "min_us": round(min(r[0] for r in v) / 1000, 1),
                      "max_us": round(max(r[0] for r in v) / 1000, 1),
                      "bytes": v[0][1], "allocs": v[0][2]} for k, v in rows.items()},
    }
    (HERE / "data/bench.json").write_text(json.dumps(result, indent=1) + "\n")
    print("exit codes:", {k: v["exit"] for k, v in out.items() if "exit" in v})


if __name__ == "__main__":
    main()
