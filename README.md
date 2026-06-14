# pwgen-seeded

Seeded password generator. Give it a seed, a length and a charset and it prints
the same passwords on every run, which is handy for fixtures and demo data.

```sh
go run . --length 20 --seed 3
```

```text
V7bQ2mKp9tRx4cLd1sWz
```

## Flags

| Flag        | Default | Notes                                |
|-------------|---------|--------------------------------------|
| `--length`  | `20`    | 4 to 256                             |
| `--count`   | `1`     | 1 to 64                              |
| `--seed`    | `0`     | any signed 64-bit integer            |
| `--charset` | `safe`  | preset name or literal character set |
| `--json`    | off     | print one JSON document              |

Presets are `safe`, `all`, `lower`, `digits` and `symbols`. Any other value is
used literally after duplicate characters are dropped.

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

## Development & Tests

```sh
go test ./...
```

Only the standard library is used; `go.mod` has no external requirements.
