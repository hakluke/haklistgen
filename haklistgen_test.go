package main

import (
	"bytes"
	"io"
	"os"
	"regexp"
	"testing"
)

func tokenRegexp() *regexp.Regexp {
	return regexp.MustCompile(`[a-zA-Z0-9\.\-\_\/]+`)
}

func captureProcess(t *testing.T, input string, minLen, maxLen int) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	list := make(map[string]struct{})
	process(input, list, tokenRegexp(), minLen, maxLen)

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	os.Stdout = old

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestTokenRegexpDoesNotMatchEmptyStrings(t *testing.T) {
	matches := tokenRegexp().FindAllString("@@@", -1)
	if len(matches) != 0 {
		t.Fatalf("expected no matches in punctuation-only input, got %#v", matches)
	}
}

func TestSlashOnlyTokensDoNotPrintBlankLine(t *testing.T) {
	got := captureProcess(t, "/\n///", 0, 0)
	if got != "" {
		t.Fatalf("expected no output for slash-only tokens, got %q", got)
	}
}

func TestDefaultExtractionKeepsCurrentTokens(t *testing.T) {
	got := captureProcess(t, "api.example.com/foo/bar", 0, 0)
	want := "api\nexample\ncom/foo/bar\napi.example.com\nfoo\nbar\napi.example.com/foo/bar\n"
	if got != want {
		t.Fatalf("unexpected default output:\n got %q\nwant %q", got, want)
	}
}

func TestMinAndMaxLenFlags(t *testing.T) {
	got := captureProcess(t, "a bb ccc dddd", 2, 3)
	want := "bb\nccc\n"
	if got != want {
		t.Fatalf("unexpected filtered output:\n got %q\nwant %q", got, want)
	}
}

func TestLengthMeasuredAfterSlashStrip(t *testing.T) {
	got := captureProcess(t, "/abc", 3, 3)
	want := "abc\n"
	if got != want {
		t.Fatalf("unexpected slash-stripped output:\n got %q\nwant %q", got, want)
	}
}
