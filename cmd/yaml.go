package cmd

import (
	"bbl-tool/internal/bbl"
	"flag"
	"fmt"
	"os"
	"strings"
)

func runYAML(args []string) {
	fs := flag.NewFlagSet("yaml", flag.ExitOnError)
	logIdx := fs.Int("log", 1, "log index to export (1-based, 0 = all logs)")
	include := fs.String("include", "", "comma-separated list of keys to include (case-insensitive)")
	exclude := fs.String("exclude", "", "comma-separated list of keys to exclude")
	prefix := fs.String("prefix", "", "include keys starting with one of these comma-separated prefixes")
	filterFile := fs.String("filter-file", "", "path to a YAML filter definition file")
	outFile := fs.String("out", "", "write output to file instead of stdout")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: bbl-tool yaml [flags] <file.bbl>

Export BBL log header fields as YAML.

Filter file format (--filter-file):
  include:
    - rollPID
    - pitchPID
  exclude:
    - "Field I name"
    - "Field I signed"
  prefix:
    - pid
    - rate

Flags:`)
		fs.PrintDefaults()
		fmt.Fprintln(os.Stderr, `
Examples:
  bbl-tool yaml flight.bbl
  bbl-tool yaml --prefix pid,rate flight.bbl
  bbl-tool yaml --include rollPID,pitchPID,yawPID flight.bbl
  bbl-tool yaml --exclude "Field I name","Field I signed" flight.bbl
  bbl-tool yaml --filter-file my-filter.yaml flight.bbl > out.yaml
  bbl-tool yaml --log 0 flight.bbl  (export all logs)`)
	}

	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}
	filePath := fs.Arg(0)

	// Build filter
	var filter *bbl.Filter

	if *filterFile != "" {
		var err error
		filter, err = bbl.FilterFromFile(*filterFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error loading filter file: %v\n", err)
			os.Exit(1)
		}
	}

	// CLI flags override / extend file-based filter
	if *include != "" || *exclude != "" || *prefix != "" {
		if filter == nil {
			filter = &bbl.Filter{}
		}
		if *include != "" {
			filter.Include = append(filter.Include, splitCSV(*include)...)
		}
		if *exclude != "" {
			filter.Exclude = append(filter.Exclude, splitCSV(*exclude)...)
		}
		if *prefix != "" {
			filter.Prefix = append(filter.Prefix, splitCSV(*prefix)...)
		}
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

	// Choose destination writer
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

	// Output requested log(s)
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

	for i, h := range logs {
		if i > 0 {
			fmt.Fprintln(out, "---") // YAML document separator
		}
		fmt.Fprint(out, bbl.YAMLHeader(h, filePath, filter))
	}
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
