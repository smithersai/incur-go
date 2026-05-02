# incur (Go) — unofficial slop fork

> [!WARNING]
> This is a **third-party, unaffiliated Go port** of [wevm/incur](https://github.com/wevm/incur),
> a TypeScript framework for building agent-friendly CLIs.
>
> It was rewritten from TypeScript to Go by an LLM with minimal human curation.
> Treat it as **slop**: experimental, partially tested, API may drift from the upstream
> TypeScript project at any time, and bugs are likely.
>
> If you want the real, supported, hand-crafted version, use the original:
> **→ https://github.com/wevm/incur**

## What this is

A line-for-line(-ish) Go translation of [wevm/incur](https://github.com/wevm/incur). All the
ideas, design, naming, and API shape are theirs — credit goes entirely upstream. This repo just
exists because someone wanted to use those ideas from a Go program without depending on Node.

The original incur is the source of truth. If something here disagrees with it, the upstream
TypeScript version is correct.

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

## What's (probably) here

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

## What's (probably) missing or wrong

- Type ergonomics: Go has no Zod equivalent, so schemas are hand-rolled `JSONSchema` structs
  instead of inferred from generics. The types are looser than the TypeScript version.
- Edge-case behavior may differ from upstream. Tests cover the happy paths; corners may rot.
- API stability: zero. Expect breaking changes whenever upstream changes or whenever the next
  rewrite pass happens.
- No published releases yet. Pin a commit if you depend on it.

## Contributing

Probably don't. Open issues on the upstream [wevm/incur](https://github.com/wevm/incur) for
anything design-related — those are the people who actually thought about this. PRs here are
welcome for clear bugs in the Go translation, but feature requests should go upstream first.

## Credits

Everything good about this library is from [wevm/incur](https://github.com/wevm/incur) and its
authors. Everything bad is from the rewrite.

## License

MIT, matching upstream. See [LICENSE](./LICENSE).
