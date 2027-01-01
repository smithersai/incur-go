"""Render entry point.

    python3 render.py state|product|engineering|all [--out build]
    python3 render.py state --frame 12.5 --out build     # one PNG, no ffmpeg
    python3 render.py all --captions                     # rewrite captions/*.vtt only
"""
import argparse
import pathlib

import engine
import scenes_engineering
import scenes_product
import scenes_state

HERE = pathlib.Path(__file__).resolve().parent
VIDEOS = {
    "state": scenes_state.SCENES,
    "product": scenes_product.SCENES,
    "engineering": scenes_engineering.SCENES,
}


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("video", choices=[*VIDEOS, "all"])
    ap.add_argument("--out", default=str(HERE / "build"))
    ap.add_argument("--frame", type=float, action="append")
    ap.add_argument("--captions", action="store_true")
    a = ap.parse_args()
    for name in VIDEOS if a.video == "all" else [a.video]:
        scenes = VIDEOS[name]
        if a.frame:
            pathlib.Path(a.out).mkdir(parents=True, exist_ok=True)
            for t in a.frame:
                engine.finish(engine.frame_at(scenes, t), 0).save(f"{a.out}/{name}-{t:05.1f}.png")
            continue
        (HERE / "captions").mkdir(exist_ok=True)
        (HERE / f"captions/{name}.vtt").write_text(engine.vtt(scenes))
        if not a.captions:
            print(engine.render(name, scenes, a.out), f"{engine.total(scenes):.1f}s")


if __name__ == "__main__":
    main()
