package cmd

import (
	"bbl-tool/internal/bbl"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"text/tabwriter"
)

func runList(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	asJSON  := fs.Bool("json", false, "output as JSON")
	noColor := fs.Bool("no-color", false, "disable ANSI colour")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: bbl-tool list [flags] <file.bbl> [file2.bbl ...]

List all flight logs contained in one or more BBL files.
Useful to inspect multi-flight recordings before parsing or diffing.

Flags:`)
		fs.PrintDefaults()
		fmt.Fprintln(os.Stderr, `
Examples:
  bbl-tool list flight.bbl
  bbl-tool list data/*.bbl
  bbl-tool list --json data/*.bbl`)
	}

	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}

	type logEntry struct {
		File      string `json:"file"`
		LogIndex  int    `json:"log_index"`
		CraftName string `json:"craft_name,omitempty"`
		StartTime string `json:"start_time,omitempty"`
		Firmware  string `json:"firmware,omitempty"`
		Fields    int    `json:"header_fields"`
	}

	var entries []logEntry
	for _, path := range fs.Args() {
		result, err := bbl.ParseFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", path, err)
			continue
		}
		for _, h := range result.Logs {
			e := logEntry{
				File:     path,
				LogIndex: h.LogIndex + 1,
				Fields:   len(h.Fields),
			}
			if v, ok := h.Get("Craft name"); ok {
				e.CraftName = v
			}
			if v, ok := h.Get("Log start datetime"); ok {
				e.StartTime = v
			}
			if v, ok := h.Get("Firmware revision"); ok {
				e.Firmware = v
			}
			entries = append(entries, e)
		}
	}

	if len(entries) == 0 {
		fmt.Fprintln(os.Stderr, "no logs found")
		os.Exit(1)
	}

	if *asJSON {
		data, _ := json.MarshalIndent(entries, "", "  ")
		fmt.Println(string(data))
		return
	}

	c := func(code string) string {
		if *noColor { return "" }
		return code
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "%s%-36s\t%s\t%-24s\t%-22s\t%s%s\n",
		c("\033[1m\033[36m"),
		"FILE", "LOG", "CRAFT", "START TIME", "FIELDS",
		c("\033[0m"))
	fmt.Fprintf(tw, "%s%-36s\t%s\t%-24s\t%-22s\t%s%s\n",
		c("\033[2m"),
		"────────────────────────────────────", "───", "────────────────────────", "──────────────────────", "──────",
		c("\033[0m"))

	for _, e := range entries {
		craft := e.CraftName
		if craft == "" { craft = "—" }
		start := e.StartTime
		if start == "" { start = "—" }
		fmt.Fprintf(tw, "%-36s\t%s#%d%s\t%-24s\t%-22s\t%d\n",
			e.File,
			c("\033[33m"), e.LogIndex, c("\033[0m"),
			craft, start, e.Fields)
	}
	tw.Flush()
	fmt.Fprintf(os.Stdout, "\n%s%d log(s) across %d file(s)%s\n",
		c("\033[2m"), len(entries), len(fs.Args()), c("\033[0m"))
}
