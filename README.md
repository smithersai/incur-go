# incur (Go) — slop fork

This is a third-party, unaffiliated Go fork of [wevm/incur](https://github.com/wevm/incur),
the TypeScript framework for building agent-friendly CLIs.

It was rewritten from TypeScript to Go by an LLM, so the label is honest: this is a slop fork.
It is also maintained as production software for real use. The upstream TypeScript tests are
being ported across, with parity tracked in [`TEST_PARITY.md`](./TEST_PARITY.md) and
[`TEST_PARITY_CASES.md`](./TEST_PARITY_CASES.md). The goal is to keep the spirit, shape, and
ergonomics of incur available to Go programs without depending on Node.

If you want the original TypeScript project, use upstream:
https://github.com/wevm/incur

## What this is

A line-for-line(-ish) Go translation of [wevm/incur](https://github.com/wevm/incur). All the
ideas, design, naming, and API shape are theirs — credit goes entirely upstream. This repo just
exists because someone wanted to use those ideas from a Go program without depending on Node.

The original incur is the design reference. This fork aims to stay close where that makes sense
for Go, while making pragmatic Go-specific choices where the languages differ.

## Install

```sh
go get github.com/smithersai/incur
```

```sh
go install github.com/smithersai/incur/cmd/incur@latest
```

## Quick example

```go
package main

import (
    "os"

    "github.com/smithersai/incur"
)

func main() {
    cli := incur.New("greet",
        incur.WithDescription("A greeting CLI"),
    )
    cli.Command("hello", &incur.CommandDef{
        Description: "Greet someone",
        ArgsSchema: &incur.JSONSchema{
            Type: "object",
            Properties: map[string]*incur.JSONSchema{
                "name": {Type: "string", Description: "Name to greet"},
            },
            Required: []string{"name"},
        },
        Handler: func(ctx *incur.CommandContext) (any, error) {
            return map[string]any{"message": "hello " + ctx.Args["name"].(string)}, nil
        },
    })
    os.Exit(cli.Serve(os.Args[1:]))
}
```

A more complete example lives in [`examples/basic`](./examples/basic/main.go).

## What's here

The same surface as upstream incur, translated:

- CLI parsing with typed args/options/env schemas
- HTTP fetch handler (`cli.Fetch(req)`)
- MCP server (`/mcp` route, stdio mode)
- TOON / JSON / YAML / Markdown / JSONL output
- Token counting, `--token-limit`, `--token-offset`
- Shell completions (bash, zsh, fish, nushell)
- Skill file generation, `skills add`, `mcp add`
- OpenAPI spec import
- `--llms` manifest

For what each of these *means* and how they're meant to be used, **read the upstream README**:
https://github.com/wevm/incur

## Current status

- Type ergonomics: Go has no Zod equivalent, so schemas are hand-rolled `JSONSchema` structs
  instead of inferred from generics. The types are looser than the TypeScript version.
- Behavior is intended to track upstream incur, with Go-specific differences where necessary.
- Test coverage is being ported from upstream instead of treated as a loose smoke-test suite.
- This is new software, so normal early-project caveats apply and APIs may evolve before stable
  releases.
- No published releases yet. Pin a commit if you need reproducible builds.

## Contributing

PRs are welcome for bugs, parity gaps, docs, tests, and Go-specific improvements. For broad
product or API design changes, check the upstream [wevm/incur](https://github.com/wevm/incur)
direction first so this fork stays recognizable.

## Credits

Everything good about this library is from [wevm/incur](https://github.com/wevm/incur) and its
authors. This fork exists to make those ideas usable from Go.

## License

MIT, matching upstream. See [LICENSE](./LICENSE).
