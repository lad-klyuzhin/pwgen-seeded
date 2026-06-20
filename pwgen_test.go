package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestGenerateIsDeterministic(t *testing.T) {
	opts := Options{Length: 20, Count: 3, Seed: 3, Charset: CharsetSafe}
	first, err := Generate(opts)
	if err != nil {
		t.Fatalf("first run failed: %v", err)
	}
	second, err := Generate(opts)
	if err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if strings.Join(first.Passwords, ",") != strings.Join(second.Passwords, ",") {
		t.Fatalf("same seed produced different output: %v vs %v", first.Passwords, second.Passwords)
	}
}

func TestGenerateRespectsLengthAndCharset(t *testing.T) {
	res, err := Generate(Options{Length: 24, Count: 4, Seed: 11, Charset: CharsetLower})
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}
	if len(res.Passwords) != 4 {
		t.Fatalf("want 4 passwords, got %d", len(res.Passwords))
	}
	for _, pw := range res.Passwords {
		if len(pw) != 24 {
			t.Fatalf("want length 24, got %d (%q)", len(pw), pw)
		}
		for _, r := range pw {
			if !strings.ContainsRune(CharsetLower, r) {
				t.Fatalf("character %q outside charset", r)
			}
		}
	}
}

func TestSeedChangesOutput(t *testing.T) {
	a, err := Generate(Options{Length: 16, Count: 1, Seed: 1, Charset: CharsetSafe})
	if err != nil {
		t.Fatalf("seed 1 failed: %v", err)
	}
	b, err := Generate(Options{Length: 16, Count: 1, Seed: 2, Charset: CharsetSafe})
	if err != nil {
		t.Fatalf("seed 2 failed: %v", err)
	}
	if a.Passwords[0] == b.Passwords[0] {
		t.Fatalf("different seeds produced %q twice", a.Passwords[0])
	}
}

func TestGenerateRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		opts Options
	}{
		{"short", Options{Length: 2, Count: 1, Charset: CharsetSafe}},
		{"long", Options{Length: 300, Count: 1, Charset: CharsetSafe}},
		{"count", Options{Length: 16, Count: 0, Charset: CharsetSafe}},
		{"charset", Options{Length: 16, Count: 1, Charset: "aaaa"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Generate(tc.opts); err == nil {
				t.Fatalf("expected an error for %s", tc.name)
			}
		})
	}
}

func TestNormalizeCharsetDropsDuplicates(t *testing.T) {
	got, err := NormalizeCharset("aabbcc")
	if err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	if got != "abc" {
		t.Fatalf("want abc, got %q", got)
	}
}

func TestWriteJSONRoundTrip(t *testing.T) {
	res := Result{Seed: 5, Length: 8, Charset: "ab", Passwords: []string{"abababab"}}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, res); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	var decoded Result
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if decoded.Seed != 5 || decoded.Length != 8 || len(decoded.Passwords) != 1 {
		t.Fatalf("unexpected round trip: %+v", decoded)
	}
}

func TestRunPrintsPasswords(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--length", "10", "--count", "2", "--seed", "4"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("want exit 0, got %d (%s)", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || len(lines[0]) != 10 {
		t.Fatalf("unexpected output %q", out.String())
	}
}

func TestRunRejectsUnknownFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--nope"}, &out, &errOut); code != 2 {
		t.Fatalf("want exit 2, got %d", code)
	}
}
