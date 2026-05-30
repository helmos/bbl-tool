package cmd

import (
	"bbl-tool/internal/bbl"
	"flag"
	"fmt"
	"os"
	"strings"
)

func runJSON(args []string) {
	fs := flag.NewFlagSet("json", flag.ExitOnError)
	logIdx     := fs.Int("log", 0, "log index to export (1-based; 0 = all logs)")
	include    := fs.String("include", "", "comma-separated keys to include")
	exclude    := fs.String("exclude", "", "comma-separated keys to exclude")
	prefix     := fs.String("prefix", "", "include keys starting with these comma-separated prefixes")
	filterFile := fs.String("filter-file", "", "path to a JSON filter file")
	outFile    := fs.String("out", "", "write output to file instead of stdout")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: bbl-tool json [flags] <file.bbl>

Export BBL log header fields as JSON. Files may contain multiple flight logs;
use --log 0 (default) to export all, or --log N to pick a specific one.

Filter file format (--filter-file filters.json):
  {
    "include": ["rollPID", "pitchPID"],
    "exclude": ["Field I name"],
    "prefix":  ["dterm_", "gyro_lowpass"]
  }

Flags:`)
		fs.PrintDefaults()
		fmt.Fprintln(os.Stderr, `
Examples:
  bbl-tool json flight.bbl                            (all logs)
  bbl-tool json --log 2 flight.bbl                    (only log #2)
  bbl-tool json --prefix pid,dterm flight.bbl
  bbl-tool json --filter-file filters.json --out out.json flight.bbl`)
	}

	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}
	filePath := fs.Arg(0)

	filter, err := buildFilter(*filterFile, *include, *exclude, *prefix)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	result, err := bbl.ParseFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if len(result.Logs) == 0 {
		fmt.Fprintln(os.Stderr, "no BBL headers found in file")
		os.Exit(1)
	}

	out := os.Stdout
	if *outFile != "" {
		f, err := os.Create(*outFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cannot create output file: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		out = f
	}

	var logs []*bbl.LogHeader
	if *logIdx == 0 {
		logs = result.Logs
	} else {
		h, ok := pickLog(result, *logIdx, filePath)
		if !ok {
			os.Exit(1)
		}
		logs = []*bbl.LogHeader{h}
	}

	if len(logs) == 1 {
		data, err := bbl.JSONHeader(logs[0], filePath, filter)
		if err != nil {
			fmt.Fprintf(os.Stderr, "json error: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(out, "%s\n", data)
		return
	}

	// Multiple logs → JSON array
	fmt.Fprintln(out, "[")
	for i, h := range logs {
		data, err := bbl.JSONHeader(h, filePath, filter)
		if err != nil {
			fmt.Fprintf(os.Stderr, "json error: %v\n", err)
			os.Exit(1)
		}
		if i < len(logs)-1 {
			fmt.Fprintf(out, "%s,\n", data)
		} else {
			fmt.Fprintf(out, "%s\n", data)
		}
	}
	fmt.Fprintln(out, "]")
}

// buildFilter merges a filter file with CLI flag overrides.
func buildFilter(filterFile, include, exclude, prefix string) (*bbl.Filter, error) {
	var filter *bbl.Filter
	if filterFile != "" {
		var err error
		filter, err = bbl.FilterFromFile(filterFile)
		if err != nil {
			return nil, err
		}
	}
	if include != "" || exclude != "" || prefix != "" {
		if filter == nil {
			filter = &bbl.Filter{}
		}
		if include != "" { filter.Include = append(filter.Include, splitCSV(include)...) }
		if exclude != "" { filter.Exclude = append(filter.Exclude, splitCSV(exclude)...) }
		if prefix  != "" { filter.Prefix  = append(filter.Prefix,  splitCSV(prefix)...)  }
	}
	return filter, nil
}

func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if t := strings.TrimSpace(part); t != "" {
			out = append(out, t)
		}
	}
	return out
}
