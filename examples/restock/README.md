# restock

`restock` reorders supplies for a cafe. It shows how to let an agent make a change
that must not go wrong: the agent plans an order, submits exactly that plan, and can
retry without ordering twice. The stock data is made up.

## Set up

You need Go 1.25 or newer. From the repository root:

```sh
export RESTOCK_DATA="$(mktemp -d)"
go build -o "$RESTOCK_DATA/bin/restock" ./examples/restock
export PATH="$RESTOCK_DATA/bin:$PATH"
```

The outputs below are what an agent or a pipe sees. A terminal shows the same data in
a slightly different layout, and shorter errors.

## Plan an order

```console
$ restock stock list --low
cta:
  commands[2]{command}:
    restock order plan calder-tea
    restock order plan alder-paper
  description: "Reorder low items:"
items[3]{name,onHand,onOrder,reorderPoint,sku,supplier}:
  Assam loose leaf 250 g,10,0,24,ASSAM-250,calder-tea
  Earl Grey 50 bags,18,0,30,EARL-GREY-50,calder-tea
  12 oz paper cups 50 pack,35,0,40,CUP-12OZ,alder-paper

$ restock order plan calder-tea
cta:
  commands[1]{command}:
    restock order submit calder-tea plan_dd39cc61b9e8
  description: "Place this order:"
lines[2]{costCents,quantity,sku}:
  38400,60,ASSAM-250
  29880,72,EARL-GREY-50
planId: plan_dd39cc61b9e8
supplier: calder-tea
totalCents: 68280
```

Planning changes nothing. The `planId` is a hash of the drafted order and the number
of orders already placed, so it stays valid only while planning again would give the
same `planId`. Placing an order with any supplier makes every other unsubmitted plan
stale, even if its stock has not changed. To order from several suppliers, plan and
submit one at a time.

## Recover from a stale plan

Before anyone submits the plan, a delivery of Assam turns up:

```console
$ restock stock receive ASSAM-250 60
onHand: 70
onOrder: 0
sku: ASSAM-250

$ restock order submit calder-tea plan_dd39cc61b9e8
error:
  code: STALE_PLAN
  message: "Plan plan_dd39cc61b9e8 does not match current calder-tea stock, so nothing was ordered. Run `order plan calder-tea` and submit the new planId."
meta:
  command: order submit
  cta:
    commands[1]{command}:
      restock order plan calder-tea
    description: "Plan again:"
  duration: 0ms
ok: false
```

Nothing was ordered, and the command exits with status 3. The old plan would have
bought 60 more units of a tea that is now well stocked. Follow the suggested command,
check the new plan, and submit that one:

```console
$ restock order plan calder-tea
cta:
  commands[1]{command}:
    restock order submit calder-tea plan_aef943b5c394
  description: "Place this order:"
lines[1]{costCents,quantity,sku}:
  29880,72,EARL-GREY-50
planId: plan_aef943b5c394
supplier: calder-tea
totalCents: 29880

$ restock order submit calder-tea plan_aef943b5c394
alreadySubmitted: false
lines[1]{costCents,quantity,sku}:
  29880,72,EARL-GREY-50
orderId: PO-1001
planId: plan_aef943b5c394
supplier: calder-tea
totalCents: 29880
```

## Retry after a lost reply

If the reply never arrives, send the same command again. You get the same order back,
with `alreadySubmitted: true`:

```console
$ restock order submit calder-tea plan_aef943b5c394
alreadySubmitted: true
lines[1]{costCents,quantity,sku}:
  29880,72,EARL-GREY-50
orderId: PO-1001
planId: plan_aef943b5c394
supplier: calder-tea
totalCents: 29880
```

## Use it over HTTP or MCP

The same commands are HTTP routes and MCP tools, so the same rules apply there. Run
`restock serve` for HTTP on `127.0.0.1:8080`, or `restock --mcp` for MCP on standard
input and output.

| | Command line | HTTP | MCP |
| --- | --- | --- | --- |
| Submit | `restock order submit <supplier> <planId>` | `POST /order/submit/<supplier>/<planId>` | `order_submit` with `supplier` and `planId` |
| Stale plan | Exit status 3 | Status 500 | `isError: true` |
| Error code | `error.code` | `error.code` | Not sent |
| Next step | Message and `meta.cta` | Message and `meta.cta` | Message only |

Keep these differences in mind for your own CLI:

- **MCP callers get only the error message.** Name the next step in the message itself,
  as `STALE_PLAN` does.
- **HTTP callers should check `error.code`, not the status.** Validation errors are 400
  and unknown commands are 404, but every other error is 500.
- **Any HTTP method runs a command, even `GET`.** Put your own login and method checks in
  front of `cli.Handler()` before other machines can reach it.

To see a stale plan over HTTP, start `restock serve` and run this in another terminal:

```sh
curl -s -X POST http://127.0.0.1:8080/order/submit/alder-paper/plan_000000000000
```

To see it over MCP:

```sh
echo '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"order_submit","arguments":{"supplier":"alder-paper","planId":"plan_000000000000"}}}' | restock --mcp
```

## Errors

| Code | Exit status | What to do |
| --- | --- | --- |
| `STALE_PLAN` | 3 | Plan again and submit the new `planId`. Repeating the same command cannot work. |
| `STORE_BUSY` | 75 | Another process is writing. Repeat the same command; the error is marked `retryable`. If nothing else is running, a crash left the lock file behind: delete the file named in the message. |
| `UNKNOWN_SUPPLIER` | 1 | Pick one of the suppliers listed in the message. |
| `UNKNOWN_SKU` | 1 | Run `restock stock list` to find the right item code. |
| `VALIDATION_ERROR` | 1 | Fix the field named in the message, or set `RESTOCK_DATA`. |

## Adapt it

`warehouse.go` holds the rules and a JSON file that stands in for your database. When
you replace the file, keep the plan check and the write in one transaction, as `update`
does with its lock file.

## Clean up

Delete `"$RESTOCK_DATA/warehouse.json"` to go back to the sample stock, or remove
everything:

```sh
rm -r "$RESTOCK_DATA"
```
