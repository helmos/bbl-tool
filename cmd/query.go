package cmd

import (
	"bbl-tool/internal/bbl"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

type queryRow struct {
	File     string
	LogIndex int
	Values   map[string]string
}

func runQuery(args []string) {
	fs := flag.NewFlagSet("query", flag.ExitOnError)
	fields  := fs.String("field", "", "comma-separated field name(s) to extract (required)")
	logIdx  := fs.Int("log", 0, "log index to read (1-based; 0 = all logs in each file)")
	asJSON  := fs.Bool("json", false, "output as JSON array instead of table")
	noColor := fs.Bool("no-color", false, "disable ANSI colour in table output")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: bbl-tool query --field <key>[,key2,...] [flags] <file1.bbl> [file2.bbl ...]

Extract one or more header fields from multiple BBL files (and multiple logs
within each file) and display them as an aligned table or JSON array.

Flags:`)
		fs.PrintDefaults()
		fmt.Fprintln(os.Stderr, `
Examples:
  bbl-tool query --field gyro_lpf2_static_hz data/*.bbl
  bbl-tool query --field rollPID,pitchPID,yawPID data/*.bbl
  bbl-tool query --field dterm_lpf_hz --log 0 multi.bbl   (all logs in file)
  bbl-tool query --field gyro_lpf2_static_hz --json data/*.bbl`)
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

		var logs []*bbl.LogHeader
		if *logIdx == 0 {
			logs = result.Logs
		} else {
			h, ok := pickLog(result, *logIdx, path)
			if !ok {
				continue
			}
			logs = []*bbl.LogHeader{h}
		}

		for _, h := range logs {
			r := queryRow{
				File:     path,
				LogIndex: h.LogIndex + 1,
				Values:   make(map[string]string, len(fieldNames)),
			}
			for _, f := range fieldNames {
				if v, found := h.Get(f); found {
					r.Values[f] = v
				} else {
					r.Values[f] = "—"
				}
			}
			rows = append(rows, r)
		}
	}

	if len(rows) == 0 {
		fmt.Fprintln(os.Stderr, "no results")
		os.Exit(1)
	}

	// Only show the log# column when there's more than one log in play
	multiLog := false
	for i := 1; i < len(rows); i++ {
		if rows[i].File != rows[0].File || rows[i].LogIndex != rows[0].LogIndex {
			multiLog = true
			break
		}
	}
	if len(rows) > 1 {
		multiLog = true
	}

	if *asJSON {
		printQueryJSON(rows, fieldNames, multiLog)
	} else {
		printQueryTable(rows, fieldNames, multiLog, *noColor)
	}
}

func printQueryTable(rows []queryRow, fieldNames []string, showLog bool, noColor bool) {
	c := func(code string) string {
		if noColor {
			return ""
		}
		return code
	}

	// ── compute column widths from actual content (not byte lengths) ──────
	fileW := len("FILE")
	for _, r := range rows {
		if len(r.File) > fileW {
			fileW = len(r.File)
		}
	}
	logW := 0
	if showLog {
		logW = len("LOG")
		for _, r := range rows {
			w := 1 + len(fmt.Sprintf("%d", r.LogIndex)) // "#N"
			if w > logW {
				logW = w
			}
		}
	}
	valW := make([]int, len(fieldNames))
	for i, f := range fieldNames {
		valW[i] = len(f) // header width
		for _, r := range rows {
			if len(r.Values[f]) > valW[i] {
				valW[i] = len(r.Values[f])
			}
		}
	}

	gap := 2 // spaces between columns

	// ── header row ────────────────────────────────────────────────────────
	fmt.Fprintf(os.Stdout, "%s%-*s%s", c("\033[1m\033[36m"), fileW, "FILE", c("\033[0m"))
	if showLog {
		fmt.Fprintf(os.Stdout, "%s%-*s%s", strings.Repeat(" ", gap), logW, "LOG", "")
	}
	for i, f := range fieldNames {
		fmt.Fprintf(os.Stdout, "%s%-*s", strings.Repeat(" ", gap), valW[i], strings.ToUpper(f))
	}
	fmt.Fprintln(os.Stdout)

	// ── separator (ASCII dashes — 1 byte = 1 char, tabwriter-safe) ───────
	fmt.Fprintf(os.Stdout, "%s%s%s", c("\033[2m"), strings.Repeat("-", fileW), c("\033[0m"))
	if showLog {
		fmt.Fprintf(os.Stdout, "%s%s", strings.Repeat(" ", gap), strings.Repeat("-", logW))
	}
	for i := range fieldNames {
		fmt.Fprintf(os.Stdout, "%s%s", strings.Repeat(" ", gap), strings.Repeat("-", valW[i]))
	}
	fmt.Fprintln(os.Stdout)

	// ── data rows ─────────────────────────────────────────────────────────
	prevFile := ""
	for _, r := range rows {
		file := r.File
		if file == prevFile {
			file = ""
		} else {
			prevFile = r.File
		}
		fmt.Fprintf(os.Stdout, "%-*s", fileW, file)
		if showLog {
			logStr := fmt.Sprintf("#%d", r.LogIndex)
			fmt.Fprintf(os.Stdout, "%s%s%-*s%s",
				strings.Repeat(" ", gap),
				c("\033[33m"), logW, logStr, c("\033[0m"))
		}
		for i, f := range fieldNames {
			v := r.Values[f]
			valColor := ""
			if !noColor && v != "—" && v != "0" {
				valColor = "\033[33m"
			}
			fmt.Fprintf(os.Stdout, "%s%s%-*s%s",
				strings.Repeat(" ", gap), valColor, valW[i], v, c("\033[0m"))
		}
		fmt.Fprintln(os.Stdout)
	}
}

func printQueryJSON(rows []queryRow, fieldNames []string, showLog bool) {
	type entry map[string]interface{}
	out := make([]entry, 0, len(rows))
	for _, r := range rows {
		e := entry{"file": r.File}
		if showLog {
			e["log_index"] = r.LogIndex
		}
		for _, f := range fieldNames {
			e[f] = r.Values[f]
		}
		out = append(out, e)
	}
	data, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(data))
}
