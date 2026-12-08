package main

import (
	"fmt"
	"log"

	"github.com/mattn/go-colorable"
	"github.com/spf13/cobra"
)

const (
	readFromStdin = "-"
)

type ccatCmd struct {
	BG             string
	Color          string
	ColorCodes     mapValue
	HTML           bool
	ShowPalette    bool
	ShowVersion    bool
	ShowCompletion bool
}

func (c *ccatCmd) Run(cmd *cobra.Command, args []string) {
	stdout := colorable.NewColorableStdout()

	if c.ShowVersion {
		displayVersion(stdout)
		return
	}
	if c.ShowCompletion {
		if err := cmd.Root().GenBashCompletionV2(stdout, true); err != nil {
			log.Fatal(err)
		}
		return
	}

	var colorPalettes ColorPalettes
	if c.BG == "dark" {
		colorPalettes = DarkColorPalettes
	} else {
		colorPalettes = LightColorPalettes
	}

	// override color codes
	for k, v := range c.ColorCodes {
		ok := colorPalettes.Set(k, v)
		if !ok {
			log.Fatal(fmt.Errorf("unknown color code: %s", k))
		}
	}

	if c.ShowPalette {
		fmt.Fprintf(stdout, `Applied color codes:

%s

Color code is in the format of:

  color       normal color
  *color*     bold color
  _color_     underlined color
  +color+     blinking color

Value of color can be %s
`, colorPalettes, colorCodes)
		return
	}

	legacyPalette := len(c.ColorCodes) > 0
	if bgFlag := cmd.Flags().Lookup("bg"); bgFlag != nil && bgFlag.Changed {
		legacyPalette = true
	}

	var printer CCatPrinter
	if c.HTML {
		printer = HtmlPrinter{colorPalettes}
	} else if c.Color == "never" {
		printer = PlainTextPrinter{}
	} else if c.Color == "always" && legacyPalette {
		printer = ColorPrinter{colorPalettes}
	} else if c.Color == "always" {
		printer = ChromaPrinter{}
	} else if legacyPalette {
		printer = AutoColorPrinter{colorPalettes}
	} else {
		printer = ChromaAutoColorPrinter{}
	}

	// if there's no args, read from stdin
	if len(args) == 0 {
		args = []string{readFromStdin}
	}

	for _, arg := range args {
		err := CCat(arg, printer, stdout)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func main() {
	log.SetFlags(0)
	ccatCmd := &ccatCmd{
		ColorCodes: make(mapValue),
	}
	rootCmd := &cobra.Command{
		Use:  "ccat [OPTION]... [FILE]...",
		Long: colorizeHelp("Colorize FILE(s), or standard input, to standard output.", "1;36"),
		Example: `$ ccat FILE1 FILE2 ...
	  $ ccat --bg=dark FILE1 FILE2 ... # dark background
	  $ ccat --html # output html
  $ ccat -G String="_darkblue_" -G Plaintext="darkred" FILE # set color codes
  $ ccat --palette # show palette
  $ ccat # read from standard input
  $ curl https://raw.githubusercontent.com/PhateValleyman/ccat/master/main.go | ccat`,
		Run: ccatCmd.Run,
	}

	usageTempl := `{{ $cmd := . }}
{{ccatColor "Usage:" "1;36"}}
  {{ccatColor .UseLine "1;32"}}

{{ccatColor "Flags:" "1;36"}}
{{ccatColor .LocalFlags.FlagUsages "37"}}
{{ccatColor "Using color is auto both by default and with --color=auto. Chroma's built-in" "37"}}
{{ccatColor "Monokai style is used for colored output. Explicit --bg or -G selects ccat's" "37"}}
{{ccatColor "legacy palette; --html also uses the legacy highlighter. List its colors with" "37"}}
{{ccatColor "--palette." "37"}}

{{ccatColor "Examples:" "1;36"}}
  {{ccatColor .Example "32"}}
`
	rootCmd.SetUsageTemplate(usageTempl)
	rootCmd.SetOut(colorable.NewColorableStdout())
	rootCmd.SetErr(colorable.NewColorableStderr())

	rootCmd.PersistentFlags().StringVarP(&ccatCmd.BG, "bg", "", "light", `set to "light" or "dark" depending on the terminal's background`)
	rootCmd.PersistentFlags().StringVarP(&ccatCmd.Color, "color", "C", "auto", `colorize the output; value can be "never", "always" or "auto"`)
	rootCmd.PersistentFlags().VarP(&ccatCmd.ColorCodes, "color-code", "G", `set color codes`)
	rootCmd.PersistentFlags().BoolVarP(&ccatCmd.HTML, "html", "", false, `output html`)
	rootCmd.PersistentFlags().BoolVarP(&ccatCmd.ShowPalette, "palette", "", false, `show color palettes`)
	rootCmd.PersistentFlags().BoolVarP(&ccatCmd.ShowVersion, "version", "v", false, `show version`)
	rootCmd.PersistentFlags().BoolVarP(&ccatCmd.ShowCompletion, "completion", "c", false, `print Bash completion script`)

	rootCmd.Execute()
}
