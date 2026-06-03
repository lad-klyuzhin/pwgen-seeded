package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usageText = `pwgen generates reproducible passwords from a seed.

Usage:
  pwgen [flags]

Flags:
  --length int    password length (default 20)
  --count int     number of passwords (default 1)
  --seed int      deterministic seed (default 0)
  --charset str   safe, all, lower, digits, symbols or a literal set
  --json          emit a JSON document instead of one line per password

Examples:
  pwgen --length 20 --seed 3
  pwgen --length 32 --count 5 --charset all --json
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pwgen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usageText) }

	length := fs.Int("length", 20, "password length")
	count := fs.Int("count", 1, "number of passwords")
	seed := fs.Int64("seed", 0, "deterministic seed")
	charset := fs.String("charset", "safe", "charset preset or literal set")
	asJSON := fs.Bool("json", false, "emit a JSON document")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "unexpected argument: %s\n", fs.Arg(0))
		return 2
	}

	opts := Options{
		Length:  *length,
		Count:   *count,
		Seed:    *seed,
		Charset: ResolveCharset(*charset),
	}
	res, err := Generate(opts)
	if err != nil {
		fmt.Fprintf(stderr, "pwgen: %v\n", err)
		return 2
	}

	if *asJSON {
		if err := WriteJSON(stdout, res); err != nil {
			fmt.Fprintf(stderr, "pwgen: %v\n", err)
			return 1
		}
		return 0
	}
	for _, pw := range res.Passwords {
		fmt.Fprintln(stdout, pw)
	}
	return 0
}

// ResolveCharset maps a preset name to its characters and passes any other
// value through unchanged so literal sets work.
func ResolveCharset(name string) string {
	switch strings.ToLower(name) {
	case "safe":
		return CharsetSafe
	case "all":
		return CharsetAll
	case "lower":
		return CharsetLower
	case "digits":
		return CharsetDigits
	case "symbols":
		return CharsetSymbols
	default:
		return name
	}
}
