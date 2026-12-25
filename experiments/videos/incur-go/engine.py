"""Small frame engine: scenes in, H.264 and WebVTT out. Pillow and ffmpeg only."""
import os
import pathlib
import re
import subprocess
from dataclasses import dataclass, field
from functools import lru_cache
from typing import Callable

from PIL import Image, ImageDraw, ImageFont

W, H, FPS, SS = 1280, 720, 30, 2       # SS: draw at 2x, then downsample
LEFT, RIGHT = 64, 1216                 # content margins
TOP, BOTTOM = 128, 612                 # content band between title and captions
CAPTION_Y = 634
FADE = 0.3

BG, INK, MUTED, RULE = "#F3F6F8", "#13212C", "#51616E", "#C9D3DA"
BLUE, PALE, RUST, PANEL = "#00718F", "#D5E8EE", "#B5400F", "#13212C"
ON_PANEL, DIM_PANEL = "#EAF1F4", "#93A7B3"
SYNTAX = {"kw": "#7FD1E6", "str": "#F2B78B", "com": "#93A7B3"}

INTER = os.environ.get("INTER_DIR", "/usr/share/fonts/opentype/inter")
DEJAVU = os.environ.get("DEJAVU_DIR", "/usr/share/fonts/truetype/dejavu")
FILES = {
    "regular": f"{INTER}/Inter-Regular.otf",
    "medium": f"{INTER}/Inter-Medium.otf",
    "bold": f"{INTER}/Inter-SemiBold.otf",
    "display": f"{INTER}/InterDisplay-SemiBold.otf",
    "mono": f"{DEJAVU}/DejaVuSansMono.ttf",
    "monobold": f"{DEJAVU}/DejaVuSansMono-Bold.ttf",
}


@lru_cache(None)
def font(name, size):
    return ImageFont.truetype(FILES[name], round(size * SS))


def width(text, name, size):
    return font(name, size).getlength(text) / SS


def rgb(c):
    return c if isinstance(c, tuple) else tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


def mix(a, b, t):
    return tuple(round(x + (y - x) * t) for x, y in zip(rgb(a), rgb(b)))


def ease(x):
    x = min(1.0, max(0.0, x))
    return x * x * (3 - 2 * x)


@dataclass
class Scene:
    title: str
    dur: float
    draw: Callable
    captions: list                      # [(seconds from scene start, text), ...]


@dataclass
class Canvas:
    t: float
    img: Image.Image = None
    texts: list = field(default_factory=list)    # (x0, y0, x1, y1, text)
    boxes: list = field(default_factory=list)    # filled boxes, for the layout check
    spans: list = field(default_factory=list)    # every animation interval asked for

    def __post_init__(self):
        self.img = Image.new("RGB", (W * SS, H * SS), rgb(BG))
        self.d = ImageDraw.Draw(self.img)

    def p(self, start, dur=0.45):
        """Eased 0..1 progress of an animation that starts at `start`."""
        self.spans.append((start, dur))
        return ease((self.t - start) / dur)

    def text(self, x, y, s, size=24, color=INK, f="regular", a=1.0, bg=BG, anchor="l"):
        """Draw text with its line box top at y. Returns the x where it ends."""
        w = width(s, f, size)
        x0 = {"l": x, "m": x - w / 2, "r": x - w}[anchor]
        if a > 0.01 and s:
            self.d.text((x0 * SS, y * SS), s, font=font(f, size), fill=mix(bg, color, a))
            b = font(f, size).getbbox(s)
            self.texts.append((x0 + b[0] / SS, y + b[1] / SS, x0 + b[2] / SS, y + b[3] / SS, s))
        return x0 + w

    def box(self, x0, y0, x1, y1, fill=None, outline=None, r=8, w=2, a=1.0, bg=BG):
        if a <= 0.01 or x1 <= x0 or y1 <= y0:
            return
        if fill:
            self.boxes.append((x0, y0, x1, y1))
        r = min(r, (x1 - x0) / 2, (y1 - y0) / 2)
        self.d.rounded_rectangle([x0 * SS, y0 * SS, x1 * SS, y1 * SS], r * SS,
                                 fill=mix(bg, fill, a) if fill else None,
                                 outline=mix(bg, outline, a) if outline else None, width=round(w * SS))

    def line(self, pts, color=INK, w=2.5, a=1.0, bg=BG):
        if a > 0.01:
            self.d.line([(x * SS, y * SS) for x, y in pts], fill=mix(bg, color, a),
                        width=round(w * SS), joint="curve")

    def dot(self, x, y, r=7, color=BLUE):
        self.d.ellipse([(x - r) * SS, (y - r) * SS, (x + r) * SS, (y + r) * SS], fill=rgb(color))

    def arrow(self, x0, y0, x1, y1, color=MUTED, prog=1.0, w=2.5):
        """Straight arrow that grows from its tail."""
        if prog <= 0.02:
            return
        dx, dy = x1 - x0, y1 - y0
        n = (dx * dx + dy * dy) ** 0.5
        ux, uy = dx / n, dy / n
        ex, ey = x0 + dx * prog, y0 + dy * prog
        self.line([(x0, y0), (ex - ux * 8, ey - uy * 8)], color, w)
        self.d.polygon([(ex * SS, ey * SS)] + [((ex - ux * 12 + s * uy * 6) * SS, (ey - uy * 12 - s * ux * 6) * SS)
                                              for s in (1, -1)], fill=rgb(color))

    def panel(self, x0, y0, x1, y1, a=1.0):
        self.box(x0, y0, x1, y1, fill=PANEL, r=10, a=a)

    def code(self, x, y, lines, size=20, lh=30, a=None, comment="//", hot=()):
        """Syntax-tinted lines on a panel. `a` is a per-line alpha function; `hot` lines get a wash."""
        for i, s in enumerate(lines):
            alpha = a(i) if a else 1.0
            if alpha <= 0.01:
                continue
            under = PANEL
            if i in hot:
                under = mix(PANEL, BLUE, 0.45)
                self.box(x - 10, y + i * lh - 3, x + max(width(l, "mono", size) for l in lines) + 10,
                         y + i * lh + lh - 3, fill=under, r=0, bg=PANEL)
            cx, y0 = x, y + i * lh
            for tok, kind in tokens(s, comment):
                self.d.text((cx * SS, y0 * SS), tok, font=font("mono", size),
                            fill=mix(under, SYNTAX.get(kind, ON_PANEL), alpha))
                cx += width(tok, "mono", size)
            lead = len(s) - len(s.lstrip())
            if s.strip():
                x_in = x + width(" " * lead, "mono", size)
                self.texts.append((x_in, y0 + size * .2, cx, y0 + size * 1.15, s.strip()))


KW = {"func", "return", "if", "else", "for", "range", "map", "string", "any", "error", "int", "case",
      "switch", "true", "false", "nil", "break", "var"}
TOKEN = re.compile(r'(?P<com>//.*$)|(?P<str>"(?:[^"\\]|\\.)*")|(?P<word>[A-Za-z_]\w*)|(?P<other>.)')


def tokens(s, comment="//"):
    if comment is None:
        return [(s, "")]
    out = []
    for m in TOKEN.finditer(s):
        kind = m.lastgroup
        out.append((m.group(), "kw" if kind == "word" and m.group() in KW else kind))
    return out


def wrap(s, name, size, maxw):
    lines, cur = [], ""
    for word in s.split():
        trial = f"{cur} {word}".strip()
        if cur and width(trial, name, size) > maxw:
            lines.append(cur)
            cur = word
        else:
            cur = trial
    return lines + [cur]


def timeline(scenes):
    t = 0.0
    for s in scenes:
        yield t, s
        t += s.dur


def total(scenes):
    return sum(s.dur for s in scenes)


def captions(scenes):
    """Contiguous absolute cues: each runs until the next one starts."""
    cues = []
    for t0, s in timeline(scenes):
        starts = [c[0] for c in s.captions] + [s.dur]
        for i, (at, text) in enumerate(s.captions):
            cues.append((t0 + at, t0 + starts[i + 1], text))
    return cues


def stamp(t, sep="."):
    ms = round(t * 1000)
    return f"{ms // 3600000:02}:{ms // 60000 % 60:02}:{ms // 1000 % 60:02}{sep}{ms % 1000:03}"


def vtt(scenes):
    body = "\n".join(f"{i}\n{stamp(a)} --> {stamp(b)}\n{t}\n" for i, (a, b, t) in enumerate(captions(scenes), 1))
    return "WEBVTT\n\n" + body


def srt(scenes):
    return "\n".join(f"{i}\n{stamp(a, ',')} --> {stamp(b, ',')}\n{t}\n"
                     for i, (a, b, t) in enumerate(captions(scenes), 1))


def paint(scene, t):
    """Draw one scene at local time t, without the caption."""
    c = Canvas(t)
    if scene.title:
        c.text(LEFT, 48, scene.title, 38, INK, "display")
    scene.draw(c)
    return c


def caption_lines(text):
    return wrap(text, "medium", 25, 1080)


def paint_caption(c, text):
    c.box(0, CAPTION_Y, W, H + 20, fill="#E3EAEE", r=0)
    lines = caption_lines(text)
    y = CAPTION_Y + (H - CAPTION_Y - 32 * len(lines)) / 2
    for i, s in enumerate(lines):
        c.text(W / 2, y + i * 32, s, 25, INK, "medium", bg="#E3EAEE", anchor="m")


def frame_at(scenes, t):
    """Canvas for absolute time t, plus a key that is equal for identical frames."""
    t = min(t, total(scenes) - 1e-6)
    t0, scene = [x for x in timeline(scenes) if x[0] <= t + 1e-9][-1]
    c = paint(scene, t - t0)
    text = next(x for a, b, x in captions(scenes) if a <= t + 1e-9 < b)
    paint_caption(c, text)
    return c


def finish(c, veil):
    img = c.img.resize((W, H), Image.LANCZOS)
    if veil > 0.001:
        band = img.crop((0, CAPTION_Y, W, H))
        img = Image.blend(img, Image.new("RGB", (W, H), rgb(BG)), veil)
        img.paste(band, (0, CAPTION_Y))
    return img


def frames(scenes):
    """Yield raw RGB frames. A frame whose inputs have not changed is reused, not redrawn."""
    cues = captions(scenes)
    n = 0
    for t0, scene in timeline(scenes):
        spans, key, raw = None, None, None
        for i in range(round(t0 * FPS), round((t0 + scene.dur) * FPS)):
            t = i / FPS
            local = t - t0
            veil = 1 - ease(min(local, scene.dur - local) / FADE) if min(local, scene.dur - local) < FADE else 0
            if spans is not None:
                cue = next(k for k, (a, b, _) in enumerate(cues) if a <= t + 1e-9 < b)
                new = (cue, round(veil, 4), tuple(round(min(1, max(0, (local - s) / d)), 4) for s, d in spans))
            else:
                new = object()
            if new != key:
                c = frame_at(scenes, t)
                spans = sorted(set(c.spans))
                raw = finish(c, veil).tobytes()
                key = new
            n += 1
            yield raw


def render(name, scenes, outdir):
    out = pathlib.Path(outdir)
    out.mkdir(parents=True, exist_ok=True)
    subs = out / f"{name}.srt"
    subs.write_text(srt(scenes))
    mp4 = out / f"{name}.mp4"
    cmd = ["ffmpeg", "-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "rgb24", "-s", f"{W}x{H}",
           "-r", str(FPS), "-i", "-", "-i", str(subs), "-map", "0:v", "-map", "1:s", "-an",
           "-vf", "scale=out_color_matrix=bt709:out_range=tv,format=yuv420p",
           "-c:v", "libx264", "-preset", "medium", "-crf", "18", "-threads", "1",
           "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709",
           "-c:s", "mov_text", "-metadata:s:s:0", "language=eng", "-disposition:s:0", "0",
           "-movflags", "+faststart", str(mp4)]
    p = subprocess.Popen(cmd, stdin=subprocess.PIPE)
    for raw in frames(scenes):
        p.stdin.write(raw)
    p.stdin.close()
    if p.wait():
        raise SystemExit(f"ffmpeg failed for {name}")
    return mp4
