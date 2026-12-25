# Sources

All sources were read on 25 December 2026.

## State

| Figure | Source |
| --- | --- |
| Third-party port, ways to call a command | [README at 05cce2a](https://github.com/smithersai/incur-go/blob/05cce2a61e34c56c765b366848125ec15af0c134/README.md) |
| Port commits by month: 11 in April, 43 in May, 2 in December | `git log` of [smithersai/incur-go](https://github.com/smithersai/incur-go) main at `05cce2a`, leaving out the 156 commits it shares with upstream |
| Upstream commits by month | `git log` of [wevm/incur](https://github.com/wevm/incur) main at `771912d` (21 December 2026) |
| 170 upstream commits since the parity baseline | `git rev-list --count f13afdd..771912d` in wevm/incur |
| 939 and 1,401 upstream tests | `node scripts/verify-test-parity.mjs <checkout>` from this repository, run on wevm/incur at `f13afdd` (27 April 2026) and `771912d` |
| Last Go source change on 3 May | `git log -1 -- '*.go'` at `05cce2a` |
| December commits touch only `.smithers` | `git diff-tree -r --name-only dbeecf7 05cce2a` |
| No known importers | [pkg.go.dev, smithersai/incur](https://pkg.go.dev/github.com/smithersai/incur?tab=importedby). It shows "? modules, 0 packages", where "?" means the module count has not been computed |
| No tagged releases | [Go module proxy version list](https://proxy.golang.org/github.com/smithersai/incur/@v/list), which is empty, and `git tag` |
| 195,884 packages import cobra | [pkg.go.dev, spf13/cobra](https://pkg.go.dev/github.com/spf13/cobra) |
| 4,439 packages import cli v3 | [pkg.go.dev, urfave/cli/v3](https://pkg.go.dev/github.com/urfave/cli/v3) |
| 3,079 packages import kong | [pkg.go.dev, alecthomas/kong](https://pkg.go.dev/github.com/alecthomas/kong) |
| Test results | `go test -count=1 -v ./...` at `05cce2a`, Go 1.27.5, Linux amd64 |

The test count compares lines that call `test` or `it`. It shows that upstream has more tests than the port's
ledger covers. It does not show how many of them the port would fail.

Unavailable: GitHub stars, forks and issue counts (the GitHub API was not open to this check), npm downloads for
the upstream package (host not reachable), Go module downloads (not published per module), and user numbers (the
project publishes none).

## Product

Everything shown comes from `example/`, run by `capture.py`. The module is
[github.com/smithersai/incur](https://pkg.go.dev/github.com/smithersai/incur@v0.0.0-20261218200849-05cce2a61e34),
fetched through the Go module proxy.

## Engineering

Code excerpts are from `mcp.go` and `command.go` at `05cce2a`, MIT licensed, copyright the project's authors. The
call stack and allocation figures are in `data/transcript.json` and `data/bench.json`.

The 65.5 kB buffer is the `64*1024` byte slice that `ServeMCP` allocates when it starts. Its share of the MCP
total is worked out from that line of source and the measured 73.0 kB.
