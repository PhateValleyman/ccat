package main

import (
	"io"
	"path/filepath"
	"syscall"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/mattn/go-isatty"
)

const chromaStyleName = "monokai"

// ChromaPrinter provides syntax highlighting using the Go-native Chroma
// library. Its lexer and theme are linked into the ccat executable.
type ChromaPrinter struct{}

func (ChromaPrinter) Print(r io.Reader, w io.Writer) error {
	return (ChromaPrinter{}).PrintFile(readFromStdin, r, w)
}

func (ChromaPrinter) PrintFile(fname string, r io.Reader, w io.Writer) error {
	content, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	text := string(content)
	lexer := chromaLexer(fname, text)
	iterator, err := chroma.Coalesce(lexer).Tokenise(nil, text)
	if err != nil {
		return err
	}

	return formatters.Get("terminal256").Format(w, styles.Get(chromaStyleName), iterator)
}

func chromaLexer(fname, text string) chroma.Lexer {
	if fname != readFromStdin {
		if lexer := lexers.Match(filepath.Base(fname)); lexer != nil && lexer.Config().Name != "fallback" {
			return lexer
		}
	}
	if lexer := lexers.Analyse(text); lexer != nil {
		return lexer
	}
	return lexers.Fallback
}

// ChromaAutoColorPrinter preserves ccat's existing auto behavior while using
// the embedded Chroma renderer only when stdout is connected to a terminal.
type ChromaAutoColorPrinter struct{}

func (ChromaAutoColorPrinter) Print(r io.Reader, w io.Writer) error {
	return (ChromaAutoColorPrinter{}).PrintFile(readFromStdin, r, w)
}

func (ChromaAutoColorPrinter) PrintFile(fname string, r io.Reader, w io.Writer) error {
	if isatty.IsTerminal(uintptr(syscall.Stdout)) {
		return (ChromaPrinter{}).PrintFile(fname, r, w)
	}
	return PlainTextPrinter{}.Print(r, w)
}
