# PORT-4039: ask a large result instead of reading it

**Decision: EXPERIMENT for MCP clients, STAY for agents with a shell.**
Nothing in the shipped package changes.

## Who and what

The end user of a CLI built with incur is an AI agent, on behalf of a person who
wants a correct answer. The job that fails today is getting that answer out of a
result larger than the context window.

- Over MCP, `tools/call` returns the whole result. There is no limit, page or filter.
- On the command line, `--token-limit` and `--token-offset` run the command again
  for every page, cut rows in half, and label no columns after the first page.
- Without network access on first use, the tokenizer falls back to counting
  whitespace-separated words, so `--token-limit` no longer limits.

## What this adds

`incur-answers` sits in front of any unmodified MCP stdio server:

```sh
go build -o /tmp/p4039/ ./experiments/PORT-4039/cmd/...
/tmp/p4039/incur-answers -- /tmp/p4039/ledger --mcp
```

A result over 8,192 bytes is kept as a frozen columnar snapshot. The model gets
a handle, the row count and a description of every column, plus one extra tool,
`result_query`: filter, group, sum, sort and page. Every reply the proxy writes is
at most 8,192 bytes of text (before JSON-RPC escaping) unless the model raises `max_bytes`. A byte-level token covers
at least one byte, so that is also a token limit, with no tokenizer involved.

It is built to refuse rather than mislead:

- Small results, errors, prose and shapes it cannot represent pass through byte for byte.
- Sums are exact decimals. Numbers keep their source spelling.
- A wrong column, type or field name is an error, never an empty answer.
- Skipped nulls are counted in the reply.
- Nothing is withheld from a client that has not been offered the tool.

## Results

Linux, 4 shared vCPUs, Go 1.27.5, base 05cce2a. Synthetic charges; four questions (top regions by
failed amount, one record by ID, distinct customers, every failure over 990).

#### Four questions, one result

| Design | Rows | Tokens in context | Calls | Command executions | Correct | Note |
| --- | --- | --- | --- | --- | --- | --- |
| MCP today: whole result | 20 | 1198 | 1 | 1 | 4/4 |  |
| Proxy: small result | 20 | 1514 | 1 | 1 | 4/4 | byte-identical pass-through |
| MCP today: whole result | 2000 | 113602 | 1 | 1 | 4/4 |  |
| Improved paging: frozen whole-row pages | 2000 | 89760 | 25 | 1 | 4/4 |  |
| Queryable snapshot | 2000 | 1017 | 5 | 1 | 4/4 | largest reply 965 bytes |
| MCP today: whole result | 100000 | 5673312 | 1 | 1 | 4/4 |  |
| Improved paging: frozen whole-row pages | 100000 | 4450413 | 1178 | 1 | 4/4 |  |
| Queryable snapshot | 100000 | 1614 | 5 | 1 | 4/4 | largest reply 1492 bytes |
| CLI today: --token-limit pages | 2000 | 90240 | 23 | 23 | 4/4 | quiet data |
| CLI today: --token-limit pages | 2000 | 93366 | 24 | 24 | 2/4 | 3 new rows per run: 55 duplicated, 0 of the original rows lost, 14 damaged lines |
| CLI today: --filter-output projection | 2000 | 46634 | 1 | 1 | 4/4 |  |
| Shell agent today: --json piped to jq | 2000 | 217 | 4 | 4 | 3/4 | after rounding to cents: 4/4 |

#### Latency (median)

| Rows | Today: call | Proxy: call and summary | Proxy: one question | Proxy: slowest question | Proxy: peak memory, one result |
| --- | --- | --- | --- | --- | --- |
| 2000 | 8.7 ms | 16.0 ms | 0.2 ms | 0.6 ms | 7 MiB |
| 100000 | 433.2 ms | 792.7 ms | 2.3 ms | 23.4 ms | 110 MiB |

#### --token-limit 500: tokens actually returned

| Format | Tokenizer | Asked for | Got |
| --- | --- | --- | --- |
| toon | tokenizer cached | 500 | 500 |
| toon | no network | 500 | 11168 |
| json | tokenizer cached | 500 | 500 |
| json | no network | 500 | 2403 |
| jsonl | tokenizer cached | 500 | 500 |
| jsonl | no network | 500 | 14443 |

Tokens are cl100k_base and include the tool list, every request and every reply.
"Today" is the original package at the base commit, run as a real subprocess.
"Improved paging" is this proxy used only to page whole rows, so it models the
best paging the current design could offer; it is not an existing feature.

### Reading them

- Over MCP, tokens stop growing with the result. That is a new capability: a
  100,000-row result cannot fit a context window today.
- Better paging fixes repeats and drift but still needs every row in context.
- **An agent with a shell already does better with `--json | jq`.** It used fewer
  tokens than the proxy. Its script knew the column names in advance, it ran the
  command once per question, and its sums carried float noise until rounded. Saving
  the output to a file removes the re-runs. This is why the decision is STAY there.
- Costs: one extra tool in every session, and a slower first call.

## Unmeasured

- **Whether a language model writes the right query.** The agent here is a script
  that asks well-formed questions. This is the main open risk.
- Results above 100,000 rows, other tokenizers, MCP over HTTP, and Windows and macOS.
- Real CLIs. The data is synthetic.

Not supported: OR across columns, joins, and querying arrays nested inside a row
(they are returned as JSON text). Snapshots last as long as the process.

## Threshold

Adopt it in `--mcp` only if a real model, on at least 30 unseen questions over
three real CLIs, meets all of these:

1. At least 95% exact answers within two queries per question.
2. At most 10% of today's tokens on results over 25,000 tokens.
3. No loss of accuracy on results under the 8,192-byte limit.

Drop it if any one fails, or if a plain `--json | jq` agent is available to most
MCP users and is at least as accurate.

## Reproduce

```sh
go test -race ./experiments/PORT-4039/...
go build -o /tmp/p4039/ ./experiments/PORT-4039/cmd/...
/tmp/p4039/bench -bin /tmp/p4039
```

The benchmark needs the cl100k_base ranks: either network access on first run or
`TIKTOKEN_CACHE_DIR` pointing at a cached copy. It stops rather than report
fallback counts. `jq` is optional; without it that row is skipped.
