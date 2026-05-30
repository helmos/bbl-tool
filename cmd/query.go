package cmd

import (
	"bbl-tool/internal/bbl"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

type queryRow struct {
	File   string
	Values map[string]string
}

func runQuery(args []string) {
	fs := flag.NewFlagSet("query", flag.ExitOnError)
	fields := fs.String("field", "", "comma-separated field name(s) to extract (required)")
	logIdx := fs.Int("log", 1, "log index to read from each file (1-based)")
	asJSON := fs.Bool("json", false, "output as JSON array instead of table")
	noColor := fs.Bool("no-color", false, "disable ANSI colour in table output")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: bbl-tool query --field <key>[,key2,...] [flags] <file1.bbl> [file2.bbl ...]

Extract one or more header fields from multiple BBL files and display them
as an aligned table or JSON array.  Replaces the repetitive parse | grep pattern.

Flags:`)
		fs.PrintDefaults()
		fmt.Fprintln(os.Stderr, `
Examples:
  bbl-tool query --field gyro_lpf2_static_hz data/*.bbl
  bbl-tool query --field rollPID,pitchPID,yawPID data/*.bbl
  bbl-tool query --field gyro_lpf2_static_hz --json data/*.bbl
  bbl-tool query --field dterm_lpf_hz --log 2 multi.bbl`)
	}

	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	if *fields == "" {
		fmt.Fprintln(os.Stderr, "error: --field is required")
		fs.Usage()
		os.Exit(1)
	}
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}

	fieldNames := splitCSV(*fields)
	files := fs.Args()

	var rows []queryRow
	for _, path := range files {
		result, err := bbl.ParseFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", path, err)
			continue
		}
		if len(result.Logs) == 0 {
			fmt.Fprintf(os.Stderr, "warning: no headers in %s\n", path)
			continue
		}

		h, ok := pickLog(result, *logIdx, path)
		if !ok {
			continue
		}

		r := queryRow{File: path, Values: make(map[string]string, len(fieldNames))}
		for _, f := range fieldNames {
			if v, found := h.Get(f); found {
				r.Values[f] = v
			} else {
				r.Values[f] = "—"
			}
		}
		rows = append(rows, r)
	}

	if len(rows) == 0 {
		fmt.Fprintln(os.Stderr, "no results")
		os.Exit(1)
	}

	if *asJSON {
		printQueryJSON(rows, fieldNames)
	} else {
		printQueryTable(rows, fieldNames, *noColor)
	}
}

func printQueryTable(rows []queryRow, fieldNames []string, noColor bool) {
	c := func(code string) string {
		if noColor {
			return ""
		}
		return code
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	// Header row
	fmt.Fprintf(tw, "%s%-40s", c("\033[1m\033[36m"), "FILE")
	for _, f := range fieldNames {
		fmt.Fprintf(tw, "\t%-24s", strings.ToUpper(f))
	}
	fmt.Fprintf(tw, "%s\n", c("\033[0m"))

	// Separator
	fmt.Fprintf(tw, "%s%-40s", c("\033[2m"), strings.Repeat("─", 40))
	for range fieldNames {
		fmt.Fprintf(tw, "\t%-24s", strings.Repeat("─", 24))
	}
	fmt.Fprintf(tw, "%s\n", c("\033[0m"))

	// Data rows
	for _, r := range rows {
		fmt.Fprintf(tw, "%-40s", r.File)
		for _, f := range fieldNames {
			v := r.Values[f]
			valColor := ""
			if !noColor && v != "—" && v != "0" {
				valColor = "\033[33m" // yellow for non-zero values
			}
			fmt.Fprintf(tw, "\t%s%-24s%s", valColor, v, c("\033[0m"))
		}
		fmt.Fprintln(tw)
	}
	tw.Flush()
}

func printQueryJSON(rows []queryRow, fieldNames []string) {
	type entry map[string]string
	out := make([]entry, 0, len(rows))
	for _, r := range rows {
		e := entry{"file": r.File}
		for _, f := range fieldNames {
			e[f] = r.Values[f]
		}
		out = append(out, e)
	}
	data, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(data))
}
