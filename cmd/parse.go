package cmd

import (
	"bbl-tool/internal/bbl"
	"flag"
	"fmt"
	"os"
)

func runParse(args []string) {
	fs := flag.NewFlagSet("parse", flag.ExitOnError)
	logIdx  := fs.Int("log", 0, "which log to display (1-based; 0 = all)")
	noColor := fs.Bool("no-color", false, "disable ANSI colour output")
	maxVal  := fs.Int("max-value", 80, "truncate values longer than N chars (0 = unlimited)")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: bbl-tool parse [flags] <file.bbl>

Parse and display BBL header fields. Files may contain multiple flight logs.

Flags:`)
		fs.PrintDefaults()
		fmt.Fprintln(os.Stderr, `
Examples:
  bbl-tool parse flight.bbl           (all logs)
  bbl-tool parse --log 2 flight.bbl   (only log #2)
  bbl-tool parse --no-color flight.bbl | less`)
	}

	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}
	filePath := fs.Arg(0)

	result, err := bbl.ParseFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if len(result.Logs) == 0 {
		fmt.Fprintln(os.Stderr, "no BBL headers found in file")
		os.Exit(1)
	}

	opts := bbl.DisplayOptions{NoColor: *noColor, MaxValLen: *maxVal}

	// Print file-level summary when showing all logs
	if *logIdx == 0 && len(result.Logs) > 1 {
		bbl.PrintFileSummary(os.Stdout, result, opts)
	}

	switch {
	case *logIdx == 0:
		for _, h := range result.Logs {
			bbl.PrintHeader(os.Stdout, h, filePath, opts)
		}
	default:
		idx := *logIdx - 1
		if idx < 0 || idx >= len(result.Logs) {
			fmt.Fprintf(os.Stderr, "log %d not found; file contains %d log(s)\n",
				*logIdx, len(result.Logs))
			os.Exit(1)
		}
		bbl.PrintHeader(os.Stdout, result.Logs[idx], filePath, opts)
	}
}
