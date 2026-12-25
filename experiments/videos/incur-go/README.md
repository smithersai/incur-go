# incur-go videos

Three silent, captioned 1280x720 videos about this repository, drawn with Pillow and encoded with ffmpeg.

| Video | Length | What it covers |
| --- | --- | --- |
| `state` | 77 s | Where the port stands on 25 December 2026, from public sources |
| `product` | 83 s | Build, run and check one small command |
| `engineering` | 85 s | One MCP `tools/call` traced through the source |

The videos describe commit `05cce2a61e34c56c765b366848125ec15af0c134`.

## Run it

```sh
python3 -m pip install -r requirements.txt
python3 render.py all                  # writes build/*.mp4 and captions/*.vtt
python3 check.py --src ../../.. --videos build
```

`--src` is an incur-go checkout at the commit above. Use `../../..` when this folder sits in the repository.

Other useful commands:

```sh
python3 render.py product --frame 40   # one PNG in build/, no ffmpeg
python3 capture.py                     # rerun the example and benchmark, then rewrite data/
```

`capture.py` needs Go 1.25 or newer and the Go module proxy. Rendering needs neither, because the recorded
output is in `data/`. Benchmark times change from run to run. The bytes allocated barely change, and they are
the only benchmark figures shown.

## Files

- `render.py`: entry point
- `engine.py`: drawing, timing, captions and encoding
- `scenes_state.py`, `scenes_product.py`, `scenes_engineering.py`: the scenes and their caption text
- `captions/*.vtt`: generated from the scenes, for a future voiceover
- `data/state.json`: figures for the state video, with sources in `CITATIONS.md`
- `data/transcript.json`, `data/bench.json`: written by `capture.py`
- `example/`: the `stock` command used in the product and engineering videos, with its tests
- `check.py`: layout, caption, data, excerpt and MP4 checks

## Captions

The caption text appears in a band below the picture. The MP4 also carries it as a subtitle track, which is
off by default so that players do not show it twice. `captions/*.vtt` has the same cues.

## Versions used

Python 3.13.18, Pillow 13.0.0, ffmpeg 6.1.1 with libx264, Go 1.27.5, and the Inter and DejaVu Sans Mono fonts. The
fonts are not included. On Debian and Ubuntu they come from `fonts-inter` and `fonts-dejavu`. Set `INTER_DIR` and
`DEJAVU_DIR` if they are installed elsewhere.
