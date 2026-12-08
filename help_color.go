package main

import (
	"os"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

func init() {
	cobra.AddTemplateFunc("ccatColor", colorizeHelp)
}

func colorizeHelp(text, code string) string {
	if _, disabled := os.LookupEnv("NO_COLOR"); disabled || !isatty.IsTerminal(os.Stdout.Fd()) {
		return text
	}
	return ansiColor(text, code, true)
}

func ansiColor(text, code string, enabled bool) string {
	if !enabled {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}
