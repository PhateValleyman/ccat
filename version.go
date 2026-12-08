package main

import (
	"fmt"
	"io"
)

const Version = "1.2.0"

func displayVersion(w io.Writer) {
	fmt.Fprintf(w, "ccat v%s\nby PhateValleyman\nJonas.Ned@outlook.com\n", Version)
}
