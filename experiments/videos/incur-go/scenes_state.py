"""Video 1: where the Go port stands, from dated public sources. Figures: data/state.json."""
import json
import pathlib

from engine import BLUE, INK, LEFT, MUTED, PALE, RIGHT, RULE, RUST, Scene

D = json.loads((pathlib.Path(__file__).parent / "data/state.json").read_text())
ORANGE = "#C96A2B"


def source(c, s):
    c.text(LEFT, 588, "Source: " + s, 18, MUTED)


def intro(c):
    c.text(LEFT, 150, "incur for Go", 92, INK, "display")
    c.text(LEFT, 268, "Where the port stands on 25 December 2026", 32, MUTED)
    a = c.p(1.0)
    c.box(LEFT, 392, LEFT + 420, 492, outline=MUTED, a=a)
    c.text(LEFT + 24, 410, "wevm/incur", 28, INK, "bold", a)
    c.text(LEFT + 24, 450, "TypeScript, the original", 22, MUTED, a=a)
    c.arrow(LEFT + 436, 442, LEFT + 556, 442, BLUE, c.p(1.6, .7))
    b = c.p(2.1)
    c.box(LEFT + 572, 392, LEFT + 1000, 492, fill=PALE, a=b)
    c.text(LEFT + 596, 410, "smithersai/incur", 28, INK, "bold", b, PALE)
    c.text(LEFT + 596, 450, "Go, a third-party port", 22, MUTED, a=b, bg=PALE)


def uses(c):
    a = c.p(.4)
    c.box(LEFT, 278, LEFT + 300, 398, fill=PALE, a=a)
    c.text(LEFT + 150, 300, "CommandDef", 30, INK, "bold", a, PALE, "m")
    c.text(LEFT + 150, 344, "schema + handler", 22, MUTED, a=a, bg=PALE, anchor="m")
    rows = [("Terminal", "a person or script runs the binary"),
            ("HTTP", "the same command answers a web request"),
            ("MCP", "an agent calls it as a tool"),
            ("Skill files", "an agent reads how to use it")]
    for i, (head, sub) in enumerate(rows):
        y, t = 156 + i * 96, 1.2 + i * .9
        mid = y + 32
        c.arrow(LEFT + 312, 338, LEFT + 452, mid, BLUE, c.p(t, .5))
        b = c.p(t + .3)
        c.text(LEFT + 476, y - 2, head, 28, INK, "bold", b)
        c.text(LEFT + 476, y + 34, sub, 22, MUTED, a=b)
    source(c, "project README at 05cce2a. Observed usage of each route: not published.")


def commits(c):
    x0, base, top, peak = 130, 512, 190, 100
    for v in (0, 50, 100):
        y = base - (base - top) * v / peak
        c.line([(x0, y), (RIGHT, y)], RULE, 1.5)
        c.text(x0 - 14, y - 12, str(v), 20, MUTED, anchor="r")
    step = (RIGHT - x0) / 11
    for i, m in enumerate(D["months"]):
        x = x0 + step * i + step / 2
        c.text(x, base + 10, m, 20, MUTED, anchor="m")
        g = c.p(.5 + i * .12, .6)
        for v, dx, col, start in ((D["upstream_commits"][i], -31, "#9FB2BE", g),
                                  (D["go_commits"][i], 2, BLUE, c.p(3.6 + i * .06, .6))):
            if v:
                y = base - (base - top) * v / peak * start
                c.box(x + dx, y, x + dx + 29, base, fill=col, r=2, a=1 if start > 0 else 0)
                c.text(x + dx + 14.5, y - 26, str(v), 19, INK, "medium", a=max(0, start * 3 - 2), anchor="m")
    c.box(LEFT + 66, 140, LEFT + 84, 158, fill="#9FB2BE", r=3)
    c.text(LEFT + 94, 136, "wevm/incur commits", 21, INK)
    a = c.p(3.6)
    c.box(LEFT + 346, 140, LEFT + 364, 158, fill=BLUE, r=3, a=a)
    c.text(LEFT + 374, 136, "commits only in the Go port", 21, INK, a=a)
    source(c, "git history of both main branches, author dates, February to 25 December 2026.")


def drift(c):
    rows = [("27 April", "the port's parity ledger", D["tests_at_ledger"], BLUE, .5),
            ("21 December", "upstream main", D["tests_at_upstream_head"], ORANGE, 2.6)]
    for i, (when, what, n, col, t) in enumerate(rows):
        y = 162 + i * 128
        a, g = c.p(t), c.p(t + .2, 1.1)
        c.text(LEFT, y, when, 26, INK, "bold", a)
        c.text(LEFT, y + 34, what, 21, MUTED, a=a)
        x1 = LEFT + 290 + (n / 1401) * 740 * g
        c.box(LEFT + 290, y, x1, y + 62, fill=col, r=4, a=a)
        c.text(x1 + 16, y + 10, f"{n:,}", 32, INK, "bold", c.p(t + 1.0))
    a = c.p(5.0)
    c.text(LEFT, 436, "170 upstream commits", 40, INK, "display", a)
    c.text(LEFT, 490, "since the baseline the port was checked against", 26, MUTED, a=a)
    source(c, "test and it calls, counted by the port's own verify-test-parity.mjs, run 25 December.")


def adoption(c):
    rows = [("Known importing packages", "0", "pkg.go.dev", INK),
            ("Tagged releases", "0", "Go module proxy", INK),
            ("Download count", "Unavailable", "Go publishes none per module", MUTED),
            ("GitHub stars", "Unavailable", "API not reachable for this check", MUTED),
            ("Users", "Unavailable", "project publishes no figure", MUTED)]
    for i, (k, v, why, col) in enumerate(rows):
        y, a = 146 + i * 84, c.p(.4 + i * .7)
        c.text(LEFT, y, k, 28, INK, "medium", a)
        c.text(LEFT + 500, y - 4, v, 32, col, "bold", a)
        c.text(LEFT + 760, y + 3, why, 22, MUTED, a=a)
        if i:
            c.line([(LEFT, y - 22), (RIGHT, y - 22)], RULE, 1.5, a)
    source(c, "pkg.go.dev and proxy.golang.org for github.com/smithersai/incur, 25 December 2026.")


def field(c):
    peak = D["importing_packages"]["spf13/cobra"]
    for i, (k, n) in enumerate(D["importing_packages"].items()):
        y, a, g = 158 + i * 92, c.p(.4 + i * .8), c.p(.6 + i * .8, 1.0)
        ours = k.startswith("smithersai")
        c.text(LEFT, y + 6, k, 26, INK, "bold" if ours else "medium", a)
        x1 = LEFT + 290 + max(3, 690 * n / peak) * g if n else LEFT + 290
        c.box(LEFT + 290, y, x1, y + 48, fill=BLUE if ours else "#9FB2BE", r=2, a=a)
        c.text(x1 + 14, y + 5, f"{n:,}", 29, RUST if ours else INK, "bold", c.p(1.2 + i * .8))
    c.text(LEFT, 530, "Reach only. The other three are general CLI libraries, and cli counts v3 alone.",
           22, MUTED, a=c.p(4.6))
    source(c, "“Imported by” package counts on pkg.go.dev, 25 December 2026.")


def health(c):
    g = D["go_test"]
    cells = [(g["packages_ok"], "packages pass"), (g["top_level_pass"], "top-level tests pass"),
             (g["subtests_pass"], "subtests pass"), (g["skipped"], "subtests skipped"), (g["failed"], "failures")]
    c.panel(LEFT, 142, RIGHT, 216, c.p(.2))
    a = c.p(.5)
    if a > .5:
        c.code(LEFT + 24, 164, ["$ go test ./...        # at 05cce2a, Go 1.27.5, Linux"], 22, comment=None)
    for i, (n, label) in enumerate(cells):
        x, a = LEFT + i * 232, c.p(1.0 + i * .5)
        c.text(x, 290, str(n), 72, INK if i != 3 else MUTED, "display", a)
        c.text(x, 384, label, 21, MUTED, a=a)
    c.text(LEFT, 474, "The Go source itself last changed on 3 May. Both December commits only", 25, INK, a=c.p(4.6))
    c.text(LEFT, 508, "touched the .smithers workflow files.", 25, INK, a=c.p(4.6))
    source(c, "test run and git history, 25 December 2026.")


def close(c):
    rows = [("Working", "its tests pass on the current commit", BLUE),
            ("Unproven", "no known public package imports it", RUST),
            ("To watch", "170 upstream commits since its last parity check", ORANGE)]
    for i, (k, v, col) in enumerate(rows):
        y, a = 176 + i * 116, c.p(.3 + i * .9)
        c.text(LEFT, y, k, 40, col, "display", a)
        c.text(LEFT + 260, y + 8, v, 30, INK, a=a)
    c.text(LEFT, 540, "github.com/smithersai/incur-go", 24, MUTED, "medium", c.p(3.2))


SCENES = [
    Scene("", 8, intro, [
        (0, "incur for Go is an unofficial Go port of a TypeScript framework for command-line tools."),
        (4.4, "This is what public sources show about it today.")]),
    Scene("One definition, several ways in", 10, uses, [
        (0, "A developer describes a command once, as a schema and a handler."),
        (4.2, "The README documents four ways to reach it. How often each is used is not published.")]),
    Scene("The port arrived in two bursts", 11, commits, [
        (0, "Upstream has had commits in every month since February."),
        (3.6, "Of the port's own 56 commits, 54 came in April and early May."),
        (7.6, "Two more followed in December.")]),
    Scene("Upstream kept growing after the last check", 10.5, drift, [
        (0, "The port maps 939 upstream tests, as they stood on 27 April."),
        (4.4, "Upstream now has 1,401. The gap shows what is unchecked, not what is broken.")]),
    Scene("Adoption cannot be shown yet", 10, adoption, [
        (0, "The Go package index knows of no public package that imports it."),
        (4.4, "There are no tagged releases, and the other usual measures are unavailable.")]),
    Scene("Go developers already have popular choices", 10, field, [
        (0, "Cobra is imported by almost 196,000 packages. Two others are in the thousands."),
        (4.8, "The port's case is built-in agent support, which these counts do not measure.")]),
    Scene("The code that is there passes its tests", 9.5, health, [
        (0, "A fresh run on the current commit passed in all five packages."),
        (4.6, "The code it tests has been unchanged since May.")]),
    Scene("Where that leaves it", 8, close, [
        (0, "The port works at the commit tested, but public use is unproven."),
        (4.2, "Pin a commit, and check upstream changes before relying on parity.")]),
]
