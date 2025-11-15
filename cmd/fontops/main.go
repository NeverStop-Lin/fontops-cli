package main

import (
	"fontops/internal/cli"
	"fontops/internal/font"
	"flag"
	"fmt"
	"os"
)

const usage = `fontops - Font file operations CLI tool

Usage:
  fontops list <font-file>              List all characters in a font file
  fontops subset <input> <output> [options]  Create a subset font file

Commands:
  list                                  List characters in font file
    <font-file>                         Path to the font file (TTF/OTF)

  subset                                Create a subset font file
    <input>                             Input font file path
    <output>                            Output font file path
    --chars <string>                    Characters to keep (e.g., "ABC123")
    --codepoints <list>                 Unicode codepoints to keep (e.g., "65,66,67")
    --remove-chars <string>             Characters to remove
    --remove-codepoints <list>          Unicode codepoints to remove
    --no-notdef                         Don't keep .notdef glyph

Examples:
  fontops list font.ttf
  fontops subset input.ttf output.ttf --chars "ABCDEFG"
  fontops subset input.ttf output.ttf --codepoints "65,66,67,68"
  fontops subset input.ttf output.ttf --remove-chars "xyz"
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "list":
		handleListCommand()
	case "subset":
		handleSubsetCommand()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}
}

func handleListCommand() {
	if len(os.Args) < 3 {
		fmt.Fprint(os.Stderr, "Error: font file path required\n")
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	fontPath := os.Args[2]
	if err := cli.ListCommand(fontPath); err != nil {
		cli.FatalError(err)
	}
}

func handleSubsetCommand() {
	if len(os.Args) < 4 {
		fmt.Fprint(os.Stderr, "Error: input and output file paths required\n")
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	fs := flag.NewFlagSet("subset", flag.ExitOnError)
	chars := fs.String("chars", "", "Characters to keep")
	codepoints := fs.String("codepoints", "", "Unicode codepoints to keep (comma-separated)")
	removeChars := fs.String("remove-chars", "", "Characters to remove")
	removeCodepoints := fs.String("remove-codepoints", "", "Unicode codepoints to remove")
	noNotdef := fs.Bool("no-notdef", false, "Don't keep .notdef glyph")

	if err := fs.Parse(os.Args[4:]); err != nil {
		cli.FatalError(fmt.Errorf("failed to parse flags: %w", err))
	}

	inputPath := os.Args[2]
	outputPath := os.Args[3]

	options := font.SubsetOptions{
		KeepNotDef: !*noNotdef,
	}

	// Parse characters to keep
	if *chars != "" {
		options.KeepChars = font.ParseCharsFromString(*chars)
	} else if *codepoints != "" {
		cps, err := font.ParseCodepoints(*codepoints)
		if err != nil {
			cli.FatalError(fmt.Errorf("invalid codepoints: %w", err))
		}
		options.KeepChars = cps
	}

	// Parse characters to remove
	if *removeChars != "" {
		options.RemoveChars = font.ParseCharsFromString(*removeChars)
	} else if *removeCodepoints != "" {
		cps, err := font.ParseCodepoints(*removeCodepoints)
		if err != nil {
			cli.FatalError(fmt.Errorf("invalid remove codepoints: %w", err))
		}
		options.RemoveChars = cps
	}

	// Validate options
	if len(options.KeepChars) == 0 && len(options.RemoveChars) == 0 {
		cli.FatalError(fmt.Errorf("either --chars/--codepoints or --remove-chars/--remove-codepoints must be specified"))
	}

	if err := cli.SubsetCommand(inputPath, outputPath, options); err != nil {
		cli.FatalError(err)
	}
}

