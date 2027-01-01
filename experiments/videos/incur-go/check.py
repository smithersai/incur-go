"""Checks for the bundle. Exits non-zero if anything fails.

    python3 check.py                        # layout, captions, data
    python3 check.py --src PATH             # also compare code excerpts with an incur-go checkout
    python3 check.py --videos build         # also probe rendered MP4s
"""
import argparse
import json
import pathlib
import subprocess

import engine
import scenes_engineering
import scenes_state
from render import VIDEOS

HERE = pathlib.Path(__file__).resolve().parent
problems = []
count = 0


def need(ok, message):
    global count
    count += 1
    if not ok:
        problems.append(message)


def overlap(a, b, slack=1.0):
    return min(a[2], b[2]) - max(a[0], b[0]) > slack and min(a[3], b[3]) - max(a[1], b[1]) > slack


def layout(name, scenes):
    """Every half second: text inside the margins, no text on text, no text across a box edge."""
    for t0, scene in engine.timeline(scenes):
        steps = int(scene.dur * 2)
        for k in [i / 2 for i in range(steps)] + [scene.dur - 0.01]:
            c = engine.paint(scene, k)
            at = f"{name} {t0 + k:.1f}s"
            for box in c.texts:
                x0, y0, x1, y1, s = box
                need(x0 >= engine.LEFT - 6 and x1 <= engine.RIGHT + 6 and y0 >= 40 and y1 <= engine.CAPTION_Y - 10,
                     f"{at}: outside margins: {s!r} {box[:4]}")
                for b in c.boxes:
                    inside = x0 >= b[0] and x1 <= b[2] and y0 >= b[1] and y1 <= b[3]
                    need(inside or not overlap(box, b), f"{at}: crosses a box edge: {s!r}")
            for i, a in enumerate(c.texts):
                for b in c.texts[i + 1:]:
                    need(not overlap(a, b), f"{at}: overlap: {a[4]!r} / {b[4]!r}")


def caption_rules(name, scenes):
    cues, end = engine.captions(scenes), engine.total(scenes)
    need(45 <= end <= 90, f"{name}: length {end}")
    need(cues[0][0] == 0 and abs(cues[-1][1] - end) < 1e-6, f"{name}: captions do not span the video")
    for a, b in zip(cues, cues[1:]):
        need(abs(a[1] - b[0]) < 1e-6, f"{name}: caption gap at {a[1]}")
    for a, b, text in cues:
        need(b - a >= 1.5, f"{name}: cue under 1.5s: {text!r}")
        need(len(text) / (b - a) <= 21, f"{name}: {len(text) / (b - a):.1f} characters/s: {text!r}")
        need(len(engine.caption_lines(text)) <= 2, f"{name}: caption over two lines: {text!r}")
    need((HERE / f"captions/{name}.vtt").read_text() == engine.vtt(scenes), f"{name}: VTT is stale")


def data_rules():
    d = scenes_state.D
    need(sum(d["go_commits"]) == 56 and sum(d["go_commits"][2:4]) == 54, "state: port commit totals")
    need(len(d["months"]) == len(d["go_commits"]) == len(d["upstream_commits"]), "state: month columns")
    run = scenes_engineering.RUN
    need([run[k]["exit"] for k in ("ok", "json", "bad")] == [0, 0, 1], "transcript: exit codes")
    need(run["tests"]["exit"] == 0 and len(run["tests"]["passed"]) == 3 and not run["tests"]["failed"],
         "transcript: tests")
    text = json.loads(run["mcp_ok"]["stdout"])["result"]["content"][0]["text"]
    need(json.loads(text) == {"low": True, "onHand": 3, "sku": "bolt"}, "transcript: MCP reply")
    need(json.loads(run["mcp_bad"]["stdout"])["result"]["isError"] is True, "transcript: MCP error")
    need(0.88 < 65536 / scenes_engineering.BENCH["mcp"]["bytes"] < 0.92, "bench: 'about 90 percent'")


def excerpts(src):
    """Each run of quoted lines must appear, in order and unbroken, in the named source file."""
    for key, (file, lines) in scenes_engineering.EXCERPTS.items():
        have = [" ".join(s.split()) for s in (pathlib.Path(src) / file).read_text().splitlines()]
        part = []
        for s in [*lines, "..."]:
            if s != "...":
                part.append(" ".join(s.split()))
                continue
            found = any(have[i:i + len(part)] == part for i in range(len(have)))
            need(found, f"excerpt {key}: not in {file}: {part[0]!r}")
            part = []


def probe(name, scenes, folder):
    path = pathlib.Path(folder) / f"{name}.mp4"
    raw = subprocess.run(["ffprobe", "-v", "error", "-show_streams", "-show_format", "-of", "json", path],
                         capture_output=True, text=True, check=True).stdout
    info = json.loads(raw)
    kinds = [s["codec_type"] for s in info["streams"]]
    video = next(s for s in info["streams"] if s["codec_type"] == "video")
    seconds = float(video["duration"])
    need(kinds == ["video", "subtitle"], f"{name}: streams are {kinds}")
    need((video["width"], video["height"], video["r_frame_rate"]) == (1280, 720, "30/1"), f"{name}: format")
    need(abs(seconds - engine.total(scenes)) < 0.05, f"{name}: {seconds}s, expected {engine.total(scenes)}")
    subs = subprocess.run(["ffmpeg", "-v", "error", "-i", path, "-map", "0:s", "-f", "webvtt", "-"],
                          capture_output=True, text=True, check=True).stdout
    for _, _, text in engine.captions(scenes):
        need(text in subs, f"{name}: caption missing from the embedded track: {text!r}")
    print(f"{path}  {seconds:.3f}s  {video['nb_frames']} frames  streams={kinds}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--src")
    ap.add_argument("--videos")
    a = ap.parse_args()
    data_rules()
    for name, scenes in VIDEOS.items():
        layout(name, scenes)
        caption_rules(name, scenes)
        if a.videos:
            probe(name, scenes, a.videos)
    if a.src:
        excerpts(a.src)
    for p in dict.fromkeys(problems):
        print("FAIL", p)
    print(f"{count} checks, {len(problems)} failed" + ("" if a.src else " (excerpts not checked: no --src)"))
    raise SystemExit(bool(problems))


if __name__ == "__main__":
    main()
