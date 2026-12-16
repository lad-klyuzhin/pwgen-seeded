package main

import "testing"

func TestNormalizeCharsetPreservesOrder(t *testing.T) {
	got, err := NormalizeCharset("cbaabc")
	if err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	if got != "cba" {
		t.Fatalf("want cba, got %q", got)
	}
}

func TestNormalizeCharsetStripsWhitespace(t *testing.T) {
	got, err := NormalizeCharset("a b\tc\n")
	if err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	if got != "abc" {
		t.Fatalf("want abc, got %q", got)
	}
}

func TestNormalizeCharsetNeedsTwoDistinct(t *testing.T) {
	if _, err := NormalizeCharset("zzz"); err != ErrCharset {
		t.Fatalf("want ErrCharset, got %v", err)
	}
}
