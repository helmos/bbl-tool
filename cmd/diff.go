package cmd

import (
	"bbl-tool/internal/bbl"
	"flag"
	"fmt"
	"os"
)

func runDiff(args []string) {
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	logA := fs.Int("log1", 1, "log index (1-based) to use from file A (0 = first)")
	logB := fs.Int("log2", 1, "log index (1-based) to use from file B (0 = first)")
	onlyChanges := fs.Bool("only-changes", false, "show only changed/added/removed fields")
	noColor := fs.Bool("no-color", false, "disable ANSI colour output")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: bbl-tool diff [flags] <file-a.bbl> <file-b.bbl>

Compare headers between two BBL files.

Legend:
  [=] field is identical in both files
  [~] field value has changed
  [+] field is new in file B
  [-] field was removed in file B

Flags:`)
		fs.PrintDefaults()
		fmt.Fprintln(os.Stderr, `
Examples:
  bbl-tool diff before.bbl after.bbl
  bbl-tool diff --only-changes tune1.bbl tune2.bbl
  bbl-tool diff --log1 1 --log2 2 multi.bbl multi.bbl`)
	}

	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	if fs.NArg() < 2 {
		fs.Usage()
		os.Exit(1)
	}
	fileA, fileB := fs.Arg(0), fs.Arg(1)

	resA, err := bbl.ParseFile(fileA)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", fileA, err)
		os.Exit(1)
	}
	resB, err := bbl.ParseFile(fileB)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", fileB, err)
		os.Exit(1)
	}

	headerA, ok := pickLog(resA, *logA, fileA)
	if !ok {
		os.Exit(1)
	}
	headerB, ok := pickLog(resB, *logB, fileB)
	if !ok {
		os.Exit(1)
	}

	diffResult := bbl.DiffHeaders(headerA, headerB, fileA, fileB)

	opts := bbl.DisplayOptions{
		NoColor:   *noColor,
		HideEqual: *onlyChanges,
	}
	bbl.PrintDiff(os.Stdout, diffResult, opts)
}

// pickLog fetches a log by 1-based index, printing an error and returning false
// if the index is out of range.
func pickLog(res *bbl.ParseResult, oneBasedIdx int, path string) (*bbl.LogHeader, bool) {
	idx := oneBasedIdx - 1
	if oneBasedIdx == 0 {
		idx = 0
	}
	if idx < 0 || idx >= len(res.Logs) {
		fmt.Fprintf(os.Stderr, "log %d not found in %s (file has %d log(s))\n",
			oneBasedIdx, path, len(res.Logs))
		return nil, false
	}
	return res.Logs[idx], true
}
