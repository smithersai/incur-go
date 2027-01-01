"""Video 2: build and check one small command. Output text comes from data/transcript.json."""
import json
import pathlib

from engine import BLUE, INK, LEFT, MUTED, PALE, RIGHT, RUST, Scene

HERE = pathlib.Path(__file__).resolve().parent
RUN = json.loads((HERE / "data/transcript.json").read_text())
MAIN = (HERE / "example/main.go").read_text().splitlines()


def excerpt(first, last):
    """Lines of example/main.go from the one containing `first` to the next containing `last`."""
    i = next(k for k, s in enumerate(MAIN) if first in s)
    j = next(k for k in range(i, len(MAIN)) if last in MAIN[k])
    lines = [s.replace("\t", "    ") for s in MAIN[i:j + 1]]
    cut = min(len(s) - len(s.lstrip()) for s in lines if s.strip())
    return [s[cut:] for s in lines]


def typed(c, x, y, cmd, start, size=23):
    """A shell line that types itself in."""
    n = round(len(cmd) * c.p(start, .8))
    c.code(x, y, ["$ " + cmd[:n]], size, comment=None)


def shown(c, x, y, lines, start, size=22, lh=32):
    a = c.p(start)
    c.code(x, y, lines, size, lh, a=lambda i: a, comment=None)


def intro(c):
    c.text(LEFT, 150, "A stock checker", 84, INK, "display")
    c.text(LEFT, 246, "an agent can call", 84, INK, "display")
    c.text(LEFT, 366, "One Go command, built with incur, run and tested for real", 30, MUTED, a=c.p(.6))
    c.panel(LEFT, 446, LEFT + 560, 530, c.p(1.4))
    if c.p(1.4) > .9:
        typed(c, LEFT + 28, 472, "stock check bolt", 2.0, 26)


def describe(c):
    lines = excerpt('cli.Command("check"', '"Reorder below this"')
    c.panel(LEFT, 130, 880, 606)
    stage = 0 if c.p(3.6, .01) < 1 else 1 if c.p(6.8, .01) < 1 else 2
    hot = {0: (1,), 1: tuple(range(2, 9)), 2: tuple(range(9, 15))}[stage]
    c.code(LEFT + 24, 146, lines, 18, 30, hot=hot)
    notes = [("Description", "shown in help and to agents", .5), ("sku", "a required argument", 3.7),
             ("--min", "an integer option, default 5", 6.9)]
    for k, (head, sub, t) in enumerate(notes):
        a = c.p(t)
        c.text(912, 160 + k * 124, head, 28, BLUE if k == stage else INK, "bold", a)
        c.text(912, 198 + k * 124, sub, 21, MUTED, a=a)


def handler(c):
    lines = excerpt("func check(", "return map[string]any")
    c.panel(LEFT, 140, RIGHT, 500)
    stage = 0 if c.p(4.6, .01) < 1 else 1
    c.code(LEFT + 28, 162, lines, 20, 32, hot=(3, 4, 5, 6) if stage == 0 else (8, 9))
    a, b = c.p(.5), c.p(4.7)
    c.text(LEFT, 532, "Unknown item: return a coded error.", 25, INK if stage else BLUE, "medium", a)
    c.text(LEFT + 560, 532, "Known item: return plain data.", 25, BLUE, "medium", b)


def build(c):
    c.panel(LEFT, 150, RIGHT, 400)
    typed(c, LEFT + 28, 180, "go mod init example.com/stock", .5)
    typed(c, LEFT + 28, 232, "go get github.com/smithersai/incur@05cce2a61e34", 1.9)
    typed(c, LEFT + 28, 284, "go mod tidy", 3.3)
    typed(c, LEFT + 28, 336, "go build -o stock .", 4.5)
    c.text(LEFT, 440, "Pin the commit.", 30, INK, "bold", c.p(5.4))
    c.text(LEFT, 482, "The module has no tagged releases, so this keeps the build repeatable.", 25, MUTED, a=c.p(5.4))
    c.text(LEFT, 518, "It needs Go 1.25 or newer.", 25, MUTED, a=c.p(5.4))


def run_ok(c):
    out = RUN["ok"]["stdout"].splitlines()
    c.panel(LEFT, 150, 640, 420)
    typed(c, LEFT + 28, 178, "stock check bolt", .5, 25)
    shown(c, LEFT + 28, 238, out, 1.8, 25, 42)
    a = c.p(3.4)
    c.text(700, 164, "3 on hand", 44, INK, "display", a)
    c.text(700, 222, "is below the default minimum of 5", 26, MUTED, a=a)
    b = c.p(4.6)
    c.arrow(720, 276, 720, 334, BLUE, b)
    c.text(700, 350, "low: true", 44, BLUE, "display", b)
    c.text(LEFT, 470, "The default output is TOON, a compact text format.", 26, INK, a=c.p(5.6))


def run_json(c):
    out = RUN["json"]["stdout"].splitlines()
    c.panel(LEFT, 150, 640, 450)
    typed(c, LEFT + 28, 178, "stock check nut --json", .4, 25)
    shown(c, LEFT + 28, 238, out, 1.7, 25, 38)
    a = c.p(3.0)
    c.text(700, 164, "40 on hand", 44, INK, "display", a)
    c.text(700, 222, "is enough, so low is false", 26, MUTED, a=a)
    c.text(700, 330, "Also: yaml, md, jsonl", 26, INK, "medium", c.p(4.4))
    c.text(700, 368, "with --format", 26, MUTED, a=c.p(4.4))


def run_bad(c):
    raw = RUN["bad"]["stdout"].splitlines()
    keep = raw[raw.index("error:"):raw.index("meta:")] + [raw[-1]]
    c.panel(LEFT, 150, RIGHT, 400)
    typed(c, LEFT + 28, 178, "stock check bolt --min lots", .5, 23)
    shown(c, LEFT + 28, 234, keep, 1.9, 21, 38)
    a = c.p(4.6)
    c.text(LEFT, 432, f"Exit code {RUN['bad']['exit']}", 44, RUST, "display", a)
    c.text(LEFT + 280, 444, "so a script can tell it failed without reading the text", 26, INK, a=a)
    c.text(LEFT, 520, "Output trimmed: the full reply also lists each bad field.", 22, MUTED, a=c.p(1.9))


def split_json(s, cuts):
    """Break one JSON line for display only; joining the parts gives the original."""
    parts = []
    for cut in cuts:
        i = s.index(cut)
        parts.append(s[:i])
        s = s[i:]
    return parts + [s]


def agent(c):
    req = split_json(RUN["mcp_ok"]["stdin"], ['"params"', '"arguments"'])
    res = split_json(RUN["mcp_ok"]["stdout"].strip(), ['"result"', '"text":"{'])
    c.text(LEFT, 128, "Request on stdin of stock --mcp", 23, MUTED, "medium", c.p(.3))
    c.panel(LEFT, 162, RIGHT, 286)
    shown(c, LEFT + 28, 178, req, .5, 21, 32)
    c.arrow(LEFT + 60, 294, LEFT + 60, 340, BLUE, c.p(3.6, .6))
    c.text(LEFT + 90, 302, "Reply on stdout", 23, MUTED, "medium", c.p(3.8))
    c.panel(LEFT, 348, RIGHT, 472)
    shown(c, LEFT + 28, 364, res, 4.2, 21, 32)
    a = c.p(6.4)
    c.text(LEFT, 506, "Same command, same answer: bolt is low.", 30, INK, "bold", a)
    c.text(LEFT, 552, "Each message is one line; it is wrapped here to fit.", 21, MUTED, a=c.p(.5))


def verify(c):
    names = {"TestThreeDoorsAgree": "terminal, HTTP and MCP return the same data",
             "TestBadInputNeverReachesHandler": "a bad value is refused before the handler",
             "TestObservedStacks": "all three run the same engine code"}
    c.panel(LEFT, 146, RIGHT, 220)
    typed(c, LEFT + 28, 168, "go test -v .", .4, 24)
    for i, (n, why) in enumerate(names.items()):
        y, a = 256 + i * 88, c.p(1.6 + i * .9)
        ok = n in RUN["tests"]["passed"]
        c.box(LEFT, y, LEFT + 92, y + 44, fill=PALE, r=6, a=a)
        c.text(LEFT + 46, y + 8, "PASS" if ok else "FAIL", 22, BLUE if ok else RUST, "bold", a, PALE, "m")
        c.text(LEFT + 116, y - 6, why, 27, INK, "medium", a)
        c.text(LEFT + 116, y + 30, n, 20, MUTED, "mono", a)
    c.text(LEFT, 546, "Source and tests: example/ in this bundle", 23, MUTED, a=c.p(5))


SCENES = [
    Scene("", 7.5, intro, [
        (0, "We will build one small command and let an agent use it."),
        (3.8, "It answers one question: is this item running low?")]),
    Scene("Describe the command", 11, describe, [
        (0, "Start with a name and a description."),
        (3.6, "Then list the inputs. The item code, sku, is a required string."),
        (6.8, "The minimum is an optional integer. It is 5 unless the caller changes it.")]),
    Scene("Write the handler", 9.5, handler, [
        (0, "The handler gets checked inputs. An unknown item returns a clear error."),
        (4.6, "Otherwise it returns a map, and incur turns that into output.")]),
    Scene("Build it", 9, build, [
        (0, "Create a module, add incur at a fixed commit, and build the program."),
        (5.2, "Pinning matters because the project has no tagged releases yet.")]),
    Scene("Run it", 9, run_ok, [
        (0, "Ask about bolts. There are three in stock."),
        (4.4, "Three is below the default of five, so low is true.")]),
    Scene("Ask for JSON", 7.5, run_json, [
        (0, "Add --json when another program will read the answer."),
        (3.8, "The handler did not change. Only the output format did.")]),
    Scene("Give it a bad value", 9.5, run_bad, [
        (0, "Now pass a word where a number belongs."),
        (4.4, "The reply names the problem, and the exit code is 1.")]),
    Scene("Let an agent call it", 11, agent, [
        (0, "Started with --mcp, the same program becomes a tool server for agents."),
        (4.2, "The agent sends one request and gets the stock data back.")]),
    Scene("Check that it worked", 9, verify, [
        (0, "Three tests confirm the result. All three passed in this run."),
        (4.6, "Success means the right data, a refused bad value, and matching answers.")]),
]
