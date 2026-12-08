package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

var ansiSGR = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func TestChromaPrinterUsesFilenameLexerAndPreservesText(t *testing.T) {
	input := "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"hello\") }\n"
	var output bytes.Buffer
	if err := (ChromaPrinter{}).PrintFile("example.go", strings.NewReader(input), &output); err != nil {
		t.Fatalf("ChromaPrinter.PrintFile() error: %v", err)
	}

	colored := output.String()
	if !strings.Contains(colored, "\x1b[") {
		t.Fatalf("Chroma output contains no ANSI color codes: %q", colored)
	}
	if plain := ansiSGR.ReplaceAllString(colored, ""); plain != input {
		t.Fatalf("stripping ANSI codes changed source text:\n got: %q\nwant: %q", plain, input)
	}
}

func TestChromaPrinterHandlesUnrecognizedStdin(t *testing.T) {
	input := "plain words with no recognizable programming syntax\n"
	var output bytes.Buffer
	if err := (ChromaPrinter{}).Print(strings.NewReader(input), &output); err != nil {
		t.Fatalf("ChromaPrinter.Print() error: %v", err)
	}
	if plain := ansiSGR.ReplaceAllString(output.String(), ""); plain != input {
		t.Fatalf("stdin text changed:\n got: %q\nwant: %q", plain, input)
	}
}
