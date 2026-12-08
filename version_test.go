package main

import (
	"bytes"
	"testing"
)

func TestDisplayVersion(t *testing.T) {
	var got bytes.Buffer
	displayVersion(&got)

	want := "ccat v1.2.0\nby PhateValleyman\nJonas.Ned@outlook.com\n"
	if got.String() != want {
		t.Fatalf("displayVersion() = %q, want %q", got.String(), want)
	}
}

func TestColorizeHelp(t *testing.T) {
	want := "\x1b[1;36mUsage:\x1b[0m"
	if got := ansiColor("Usage:", "1;36", true); got != want {
		t.Fatalf("ansiColor() = %q, want %q", got, want)
	}
	if plain := ansiColor("Usage:", "1;36", false); plain != "Usage:" {
		t.Fatalf("ansiColor() with colors disabled = %q, want %q", plain, "Usage:")
	}
}
