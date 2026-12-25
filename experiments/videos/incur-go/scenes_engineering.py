"""Video 3: one MCP tools/call traced through incur-go at the pinned commit.

EXCERPTS are short quotations of the project's own source (MIT). check.py compares every line with
a checkout. An entry of "..." marks lines left out.
"""
import json
import pathlib

from engine import BG, BLUE, INK, LEFT, MUTED, PALE, RIGHT, RUST, Scene

HERE = pathlib.Path(__file__).resolve().parent
RUN = json.loads((HERE / "data/transcript.json").read_text())
BENCH = json.loads((HERE / "data/bench.json").read_text())["doors"]
GREY = "#9FB2BE"

EXCERPTS = {
    "route": ("mcp.go", [
        'tool, ok := toolMap[params.Name]',
        'if !ok {',
        '    rpcErr = map[string]any{"code": -32602, "message": "unknown tool: " + params.Name}',
        '    break',
        '}']),
    "call": ("mcp.go", [
        'result, err := Execute(tool.Def, ExecuteOptions{',
        '    Mode:        ParseModeFlat,',
        '    Params:      params,',
        '...',
        '    Agent:       true,',
        '    Command:     tool.Command,']),
    "split": ("command.go", [
        'if _, ok := argKeys[key]; ok {',
        '    args[key] = coerceToSchema(value, propertySchema(cmd.ArgsSchema, key), coerceModeArgv)',
        '    continue',
        '}']),
    "refuse": ("command.go", [
        'parsed, err = parseCommandInput(cmd, opts)',
        'if err != nil {',
        '    return resultFromError(err), nil',
        '}']),
    "envelope": ("command.go", [
        'if result.OK && !full {',
        '    return result.Data',
        '}']),
    "buffer": ("mcp.go", ['scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)']),
}


def quote(c, key, x, y, x1, size=20, lh=32, a=1.0, hot=()):
    """A panel holding one excerpt, labelled with its file."""
    file, lines = EXCERPTS[key]
    c.panel(x, y, x1, y + 28 + lh * len(lines), a)
    if a > .5:
        c.code(x + 24, y + 16, lines, size, lh, hot=hot)
    c.text(x1, y + 36 + lh * len(lines), file, 19, MUTED, "mono", a, anchor="r")


def node(c, x, y, w, name, sub, a=1.0, on=False):
    c.box(x, y, x + w, y + 76, fill=PALE if on else BG, outline=BLUE if on else GREY, a=a)
    bg = PALE if on else BG
    c.text(x + w / 2, y + 11, name, 23, INK, "bold", a, bg, "m")
    c.text(x + w / 2, y + 44, sub, 18, MUTED, "mono", a, bg, "m")


def intro(c):
    c.text(LEFT, 140, "One tools/call,", 84, INK, "display")
    c.text(LEFT, 236, "start to finish", 84, INK, "display")
    c.panel(LEFT, 392, RIGHT, 482, c.p(.8))
    if c.p(.8) > .9:
        c.code(LEFT + 28, 422, ['tools/call  {"name": "check", "arguments": {"sku": "bolt", "min": 5}}'], 23)
    c.text(LEFT, 506, "The request an agent sends to the stock example", 25, MUTED, a=c.p(1.2))


def trace(c):
    """The request as a dot; nodes are painted over it."""
    if c.p(6.0, 1.8) > 0:
        g = c.p(6.0, 1.8)
        pts = [(LEFT + 140, 484), (LEFT + 410, 484), (LEFT + 560, 360), (LEFT + 800, 344), (LEFT + 930, 344)]
        legs = [((b[0] - a[0]) ** 2 + (b[1] - a[1]) ** 2) ** .5 for a, b in zip(pts, pts[1:])]
        d = sum(legs) * g
        for (p, q), leg in zip(zip(pts, pts[1:]), legs):
            if d <= leg or q == pts[-1]:
                k = min(1, d / leg)
                c.dot(p[0] + (q[0] - p[0]) * k, p[1] + (q[1] - p[1]) * k, 9, RUST)
                break
            d -= leg


def doors(c):
    rows = [("Terminal", "ServeWithOptions", "incur.go", 166), ("HTTP", "Handler", "fetch.go", 306),
            ("MCP", "ServeMCP, callTool", "mcp.go", 446)]
    trace(c)
    for i, (label, fn, file, y) in enumerate(rows):
        a = c.p(.4 + i * .8)
        c.text(LEFT, y + 22, label, 26, INK, "bold", a)
        node(c, LEFT + 140, y, 270, fn, file, a, on=(i == 2 and c.p(6.0, .01) == 1))
        c.arrow(LEFT + 418, y + 38, LEFT + 548, 344 + (i - 1) * 16, BLUE, c.p(3.2 + i * .25, .6))
    node(c, LEFT + 560, 306, 240, "Execute", "command.go", c.p(3.6), True)
    c.arrow(LEFT + 808, 344, LEFT + 900, 344, BLUE, c.p(4.4, .5))
    node(c, LEFT + 912, 306, 240, "check", "example/main.go", c.p(4.7))


def route(c):
    quote(c, "route", LEFT, 142, RIGHT, 20, 34, hot=(0,))
    a = c.p(1.6)
    c.text(LEFT, 398, "toolMap", 26, INK, "bold", a)
    c.text(LEFT, 434, "built from the CLI when the server starts", 22, MUTED, a=a)
    b = c.p(3.4)
    c.text(LEFT, 508, '"check"', 30, BLUE, "mono", b)
    c.arrow(LEFT + 150, 527, LEFT + 290, 527, BLUE, c.p(3.8, .6))
    d = c.p(4.4)
    c.box(LEFT + 310, 490, LEFT + 900, 562, fill=PALE, a=d)
    c.text(LEFT + 334, 508, "schemas, middleware, handler", 28, INK, "medium", d, PALE)


def call(c):
    quote(c, "call", LEFT, 142, 800, 21, 36, hot=(1,) if c.p(3.8, .01) < 1 else (4,))
    a, b = c.p(.6), c.p(3.9)
    c.text(840, 170, "ParseModeFlat", 27, INK, "bold", a)
    c.text(840, 208, "arguments and options arrive", 22, MUTED, a=a)
    c.text(840, 238, "together in one JSON object", 22, MUTED, a=a)
    c.text(840, 316, "Agent: true", 27, INK, "bold", b)
    c.text(840, 354, "the handler can tell that no", 22, MUTED, a=b)
    c.text(840, 384, "person is at a terminal", 22, MUTED, a=b)


def split(c):
    c.text(LEFT, 142, "params", 24, MUTED, "medium")
    c.text(LEFT + 440, 142, "sorted by schema", 24, MUTED, "medium")
    slots = [("ArgsSchema", 184), ("OptionsSchema", 284)]
    c.box(LEFT, 184, LEFT + 280, 360, outline=GREY)
    for i, (name, y) in enumerate(slots):
        c.box(LEFT + 440, y, RIGHT, y + 76, outline=GREY)
        c.text(RIGHT - 24, y + 22, name, 25, INK, "medium", anchor="r")
    for i, (label, y0, y1) in enumerate((('sku: "bolt"', 204, 200), ("min: 5", 286, 300))):
        g = c.p(1.4 + i * 1.8, 1.1)
        x, y = LEFT + 24 + 440 * g, y0 + (y1 - y0) * g
        if g > .6:
            c.text(LEFT + 129, y0 + 8, label, 23, GREY, "mono", (g - .6) / .4, anchor="m")
        c.box(x, y, x + 210, y + 44, fill=PALE, r=6)
        c.text(x + 105, y + 8, label, 23, BLUE, "monobold", bg=PALE, anchor="m")
    quote(c, "split", LEFT, 396, RIGHT, 19, 30, c.p(5.2))
    c.text(LEFT, 556, "splitParams, first branch", 21, MUTED, a=c.p(5.2))


def refuse(c):
    c.text(LEFT, 153, "min: 5", 26, BLUE, "monobold")
    c.text(LEFT, 246, 'min: "lots"', 26, RUST, "monobold", c.p(1.8))
    c.box(LEFT + 380, 134, LEFT + 640, 294, outline=INK)
    c.text(LEFT + 510, 180, "validate", 27, INK, "bold", anchor="m")
    c.text(LEFT + 510, 218, "against schema", 21, MUTED, anchor="m")
    c.box(LEFT + 892, 134, RIGHT, 206, outline=GREY)
    c.text((LEFT + 892 + RIGHT) / 2, 152, "handler", 27, INK, "bold", anchor="m")
    c.arrow(LEFT + 220, 170, LEFT + 372, 170, BLUE, c.p(.4, .6))
    c.arrow(LEFT + 648, 170, LEFT + 884, 170, BLUE, c.p(1.0, .7))
    c.arrow(LEFT + 220, 264, LEFT + 372, 264, RUST, c.p(2.2, .6))
    a = c.p(2.9)
    c.text(LEFT + 664, 246, "stops here, isError: true", 25, RUST, "medium", a)
    quote(c, "refuse", LEFT, 336, 800, 21, 34, c.p(3.8), hot=(2,))
    c.text(840, 356, "Reply text", 23, MUTED, "medium", c.p(5.4))
    msg = json.loads(RUN["mcp_bad"]["stdout"])["result"]["content"][0]["text"]
    head, tail = msg.split(": ", 1)
    one, two = tail.split(", ", 1)
    for i, s in enumerate((head + ":", one + ",", two)):
        c.text(840, 392 + i * 34, s, 21, INK, "medium", c.p(5.4))


def stack(c):
    where = {"ServeMCP": "reads the line", "callTool": "maps params to a run",
             "Execute": "parses, then runs", "ComposeMiddlewareWithContext": "outermost first",
             "runCommandHandler": "picks the handler"}
    rows = []
    for item in reversed(RUN["stacks"]["mcp"]):
        fn, file = item.split()
        fn = fn.removeprefix("incur.").split(".func")[0]
        if fn not in [r[0] for r in rows]:
            rows.append((fn, file))
    for i, (fn, file) in enumerate(rows):
        y, x, a = 140 + i * 72, LEFT + i * 44, c.p(.4 + i * .75)
        c.box(x, y, x + 580, y + 58, fill=PALE, r=6, a=a)
        c.text(x + 20, y + 14, fn, 25, INK, "bold", a, PALE)
        c.text(x + 596, y + 4, file, 20, INK, "mono", a)
        c.text(x + 596, y + 30, where[fn], 20, MUTED, a=a)
    a = c.p(4.6)
    x, y = LEFT + len(rows) * 44, 140 + len(rows) * 72
    c.box(x, y, x + 580, y + 58, fill=BLUE, r=6, a=a)
    c.text(x + 20, y + 14, "check", 25, "#FFFFFF", "bold", a, BLUE)
    c.text(x + 596, y + 16, "our handler", 20, MUTED, a=a)
    c.text(LEFT, 580, "Recorded inside the handler during the example's test run.", 20, MUTED, a=c.p(5.2))


def reply(c):
    quote(c, "envelope", LEFT, 142, 640, 23, 38, hot=(1,))
    c.text(700, 166, "Success returns the data alone.", 27, INK, "medium", c.p(.8))
    c.text(700, 206, "No status wrapper for the agent to unpack.", 22, MUTED, a=c.p(.8))
    raw = RUN["mcp_ok"]["stdout"].strip()
    i, j = raw.index('"result"'), raw.index('"text":"{')
    c.text(LEFT, 340, "The line written back", 24, MUTED, "medium", c.p(2.6))
    c.panel(LEFT, 376, RIGHT, 510, c.p(2.6))
    if c.p(2.6) > .9:
        c.code(LEFT + 28, 394, [raw[:i], raw[i:j], raw[j:]], 22, 34, hot=(2,), comment=None)
    c.text(LEFT, 530, "One line on the wire, wrapped here to fit.", 21, MUTED, a=c.p(2.6))


def memory(c):
    names = [("http", "HTTP"), ("argv", "Terminal"), ("mcp", "MCP")]
    peak, x0, span = 73000, LEFT + 150, 800
    for i, (key, label) in enumerate(names):
        y, t = 142 + i * 82, .4 + i * .6
        size = BENCH[key]["bytes"]
        c.text(LEFT, y + 9, label, 26, INK, "bold", c.p(t))
        g = c.p(t + .1, .9)
        x1 = x0 + span * size / peak * g
        c.box(x0, y, x1, y + 50, fill=GREY, r=3)
        c.text(x1 + 14, y + 9, f"{size / 1000:.1f} kB", 26, INK, "bold", c.p(t + .8))
        if key == "mcp":
            b = c.p(4.0, .8)
            c.box(x0, y, x0 + span * 65536 / peak * b, y + 50, fill=BLUE, r=3)
            c.text(x0 + 18, y + 11, "65.5 kB scan buffer, allocated at server start", 23, "#FFFFFF", "medium",
                   c.p(4.6), BLUE)
    quote(c, "buffer", LEFT, 408, 900, 21, 32, c.p(5.2))
    c.text(LEFT, 516, "The test starts a server for every call. A running server pays for the buffer once.",
           24, INK, a=c.p(7.0))
    c.text(LEFT, 566, "Bytes allocated per call, measured in-process with Go 1.27.5, request and decoding included.",
           19, MUTED, a=c.p(1))


SCENES = [
    Scene("", 7.5, intro, [
        (0, "An agent asks the stock example about bolts."),
        (3.2, "We will follow that one request through incur-go's source.")]),
    Scene("Three ways in, one engine", 10.5, doors, [
        (0, "A command can be reached from a terminal, over HTTP, or over MCP."),
        (3.4, "All three call the same function, Execute."),
        (6.2, "Our request takes the MCP path.")]),
    Scene("ServeMCP finds the tool", 9, route, [
        (0, "ServeMCP reads one line of JSON and looks up the tool by name."),
        (4.0, "The name leads to everything declared for that command.")]),
    Scene("callTool sets up the run", 8.5, call, [
        (0, "callTool hands the parameters to Execute in flat mode."),
        (3.8, "It also marks the caller as an agent.")]),
    Scene("The schema sorts the inputs", 10, split, [
        (0, "MCP sends one flat object, but the command expects arguments and options."),
        (5.0, "Each key goes to the schema that declares it, and is converted to its type.")]),
    Scene("A bad value stops early", 10, refuse, [
        (0, "Valid input goes on to the handler."),
        (2.0, "A word in place of a number does not."),
        (5.0, "Execute returns the error first, so the handler never sees bad data.")]),
    Scene("The path it actually took", 9, stack, [
        (0, "This is the call stack recorded while the handler was running."),
        (4.6, "Each layer calls the next, down to our own function.")]),
    Scene("Only the data goes back", 8.5, reply, [
        (0, "On success, the result is reduced to the data the handler returned."),
        (4.2, "It travels back to the agent as text inside the MCP reply.")]),
    Scene("Where the MCP memory goes", 12, memory, [
        (0, "In this test, a call through MCP allocates the most memory."),
        (4.0, "About 90 percent of it is one buffer for reading input."),
        (7.6, "So keep the server running between calls, and that cost is paid once.")]),
]
