# rlimit-go

Per-key token bucket limiter for log archive ingest jobs. The CLI reads JSON lines from stdin and prints a JSON report with allowed and rejected counts per key.

## Behavior

- Each distinct `key` gets an independent bucket.
- A bucket starts full at `--burst` tokens.
- Refill is continuous: `rate` tokens per second, capped at `--burst`.
- An event costs one token unless its `cost` field says otherwise.
- Rejected events do not consume tokens.
- Counts are reported per key and as a total.

Edge cases:

- Blank input lines are skipped.
- Unknown fields in an event are ignored.
- Missing `key` stops processing with an error.
- A negative or zero `cost` is treated as one token.
- A cost larger than the burst can never be allowed.
- Timestamps are not read from input; the limiter uses the process clock.

## Usage

```sh
go run . --rate 5 --burst 10 < events.jsonl
```

Example input:

```json
{"key":"archive-2024-01","cost":1}
{"key":"archive-2024-01","cost":4}
{"key":"archive-2024-02"}
```

Example output shape:

```json
{
  "rate": 5,
  "burst": 10,
  "keys": [{"key":"archive-2024-01","allowed":2,"rejected":0}],
  "rejected_total": 0
}
```

The report is indented JSON. Use a separate process or wrapper if you need a live metrics endpoint.

## Tests

```sh
go test ./...
```
