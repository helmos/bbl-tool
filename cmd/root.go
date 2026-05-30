// Package cmd wires up the bbl-tool subcommands.
package cmd

import (
	"fmt"
	"os"
)

const version = "1.2.0"

const usage = `bbl-tool — Betaflight Blackbox Log (BBL) analyzer  v` + version + `

Usage:
  bbl-tool <command> [flags] [arguments]

Commands:
  list    List all flight logs contained in one or more BBL files
  parse   Parse and display BBL header fields (supports multi-log files)
  diff    Compare headers between two BBL files (or two logs within one file)
  json    Export header fields as JSON (all logs by default)
  query   Extract specific fields across multiple files / logs

Run 'bbl-tool <command> --help' for command-specific help.

Examples:
  bbl-tool list data/*.bbl
  bbl-tool parse flight.bbl                          (all logs)
  bbl-tool parse --log 2 flight.bbl                  (only log #2)
  bbl-tool diff --log1 1 --log2 2 flight.bbl flight.bbl
  bbl-tool json flight.bbl --prefix pid,dterm
  bbl-tool query --field gyro_lpf2_static_hz data/*.bbl
  bbl-tool query --field rollPID,pitchPID --log 0 multi.bbl
`

// Execute is the main entry point.
func Execute() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "list":
		runList(os.Args[2:])
	case "parse":
		runParse(os.Args[2:])
	case "diff":
		runDiff(os.Args[2:])
	case "json":
		runJSON(os.Args[2:])
	case "query":
		runQuery(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Printf("bbl-tool version %s\n", version)
	case "help", "--help", "-h":
		fmt.Fprint(os.Stdout, usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}
}
