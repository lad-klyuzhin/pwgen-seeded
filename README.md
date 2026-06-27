# pwgen-seeded

Seeded password generator. Give it a seed, a length and a charset and it prints
the same passwords on every run, which is handy for fixtures, demo log archives
and anything else that needs stable throwaway credentials.

```sh
go run . --length 20 --seed 3
```

```text
V7bQ2mKp9tRx4cLd1sWz
```

## How it works

The seed is mixed with the charset through a SHA-256 digest, and the digest
feeds math/rand. The same flags therefore always produce the same list, while
changing the charset changes the output even when the seed stays put. This is
reproducible filler, not a password manager.

## Charset presets

| Name      | Contents                       |
|-----------|--------------------------------|
| `safe`    | lowercase, uppercase, digits   |
| `all`     | safe plus `!@#$%^&*()-_=+[]{}` |
| `lower`   | `a-z`                          |
| `digits`  | `0-9`                          |
| `symbols` | punctuation only               |

Any other value is used literally after duplicates are dropped, so
`--charset abcabc` behaves like `--charset abc`. A set with fewer than two
distinct characters is rejected.

## Flags

| Flag        | Default | Notes                                |
|-------------|---------|--------------------------------------|
| `--length`  | `20`    | 4 to 256                             |
| `--count`   | `1`     | 1 to 64                              |
| `--seed`    | `0`     | any signed 64-bit integer            |
| `--charset` | `safe`  | preset name or literal character set |
| `--json`    | off     | print one JSON document              |

Exit code `0` means success, `2` means the flags or the charset were rejected,
and `1` means writing to stdout failed.

## JSON output

```sh
go run . --length 12 --count 2 --seed 7 --json
```

```json
{
  "seed": 7,
  "length": 12,
  "charset": "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789",
  "passwords": [
    "kQ4mTz8pLd2R",
    "bN7xWs3vHc9J"
  ]
}
```

## Project layout

| Path            | Purpose                              |
|-----------------|--------------------------------------|
| `main.go`       | flag parsing, presets, output        |
| `pwgen.go`      | charset normalisation and generation |
| `pwgen_test.go` | determinism, bounds and JSON tests   |

## Development & Tests

```sh
gofmt -l .
go vet ./...
go test ./...
```

Only the standard library is used; `go.mod` has no external requirements.

## Limitations

Output is reproducible on purpose, so the seed is not a secret. Do not use
these strings for real accounts.
