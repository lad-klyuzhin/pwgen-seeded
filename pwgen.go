package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"strings"
)

// Building blocks used by the charset presets.
const (
	CharsetLower   = "abcdefghijklmnopqrstuvwxyz"
	CharsetUpper   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	CharsetDigits  = "0123456789"
	CharsetSymbols = "!@#$%^&*()-_=+[]{}"
	CharsetSafe    = CharsetLower + CharsetUpper + CharsetDigits
	CharsetAll     = CharsetSafe + CharsetSymbols
)

// Generation bounds. They keep terminal output readable and stop accidental
// multi-megabyte password lists.
const (
	MinLength = 4
	MaxLength = 256
	MinCount  = 1
	MaxCount  = 64
)

// Errors reported by Generate and NormalizeCharset.
var (
	ErrLength  = errors.New("length must be between 4 and 256")
	ErrCount   = errors.New("count must be between 1 and 64")
	ErrCharset = errors.New("charset must contain at least two distinct characters")
)

// Options describes one generation request.
type Options struct {
	Length  int    `json:"length"`
	Count   int    `json:"count"`
	Seed    int64  `json:"seed"`
	Charset string `json:"charset"`
}

// Result is the document printed by --json.
type Result struct {
	Seed      int64    `json:"seed"`
	Length    int      `json:"length"`
	Charset   string   `json:"charset"`
	Passwords []string `json:"passwords"`
}

// NormalizeCharset removes duplicates and whitespace while keeping the order
// of first appearance. At least two distinct characters must remain.
func NormalizeCharset(raw string) (string, error) {
	seen := make(map[rune]struct{}, len(raw))
	var b strings.Builder
	for _, r := range raw {
		switch r {
		case ' ', '\t', '\n', '\r':
			continue
		}
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		b.WriteRune(r)
	}
	out := b.String()
	if len([]rune(out)) < 2 {
		return "", ErrCharset
	}
	return out, nil
}

// deriveSeed folds the charset into the seed so two runs with different
// charsets never share a stream of random numbers.
func deriveSeed(seed int64, charset string) int64 {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", seed, charset)))
	var v int64
	for i := 0; i < 8; i++ {
		v = v<<8 | int64(sum[i])
	}
	return v
}

// Generate produces Count passwords of Length characters drawn from Charset.
func Generate(opts Options) (Result, error) {
	charset, err := NormalizeCharset(opts.Charset)
	if err != nil {
		return Result{}, err
	}
	if opts.Length < MinLength || opts.Length > MaxLength {
		return Result{}, ErrLength
	}
	if opts.Count < MinCount || opts.Count > MaxCount {
		return Result{}, ErrCount
	}
	runes := []rune(charset)
	rng := rand.New(rand.NewSource(deriveSeed(opts.Seed, charset)))
	passwords := make([]string, opts.Count)
	var b strings.Builder
	for i := range passwords {
		b.Reset()
		for j := 0; j < opts.Length; j++ {
			b.WriteRune(runes[rng.Intn(len(runes))])
		}
		passwords[i] = b.String()
	}
	return Result{
		Seed:      opts.Seed,
		Length:    opts.Length,
		Charset:   charset,
		Passwords: passwords,
	}, nil
}

// WriteJSON encodes a result with two-space indentation.
func WriteJSON(w io.Writer, res Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}
