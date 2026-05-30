// Package cmd wires up the bbl-tool subcommands.
package cmd

import (
	"fmt"
	"os"
)

const version = "1.1.0"

const usage = `bbl-tool — Betaflight Blackbox Log (BBL) analyzer  v` + version + `

Usage:
  bbl-tool <command> [flags] [arguments]

Commands:
  parse   Parse and display BBL file header in human-readable form
  diff    Compare headers between two BBL files
  json    Export header fields as JSON (supports field filtering)
  query   Extract one or more fields across multiple BBL files

Run 'bbl-tool <command> --help' for command-specific help.

Examples:
  bbl-tool parse flight.bbl
  bbl-tool diff before.bbl after.bbl --only-changes
  bbl-tool json flight.bbl --prefix pid,dterm
  bbl-tool query --field gyro_lpf2_static_hz data/*.bbl
  bbl-tool query --field rollPID,pitchPID,yawPID --json data/*.bbl
`

// Execute is the main entry point.
func Execute() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	switch os.Args[1] {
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
