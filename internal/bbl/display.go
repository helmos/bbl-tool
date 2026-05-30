package bbl

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"text/tabwriter"
)

// ANSI colour codes
const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiDim    = "\033[2m"
	ansiRed    = "\033[31m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiBlue   = "\033[34m"
	ansiCyan   = "\033[36m"
	ansiWhite  = "\033[37m"
)

// DisplayOptions controls terminal output formatting.
type DisplayOptions struct {
	NoColor    bool
	HideEqual  bool // diff only: suppress equal entries
	MaxValLen  int  // truncate long values (0 = no limit)
}

func (o *DisplayOptions) c(code string) string {
	if o.NoColor {
		return ""
	}
	return code
}

// ─── Parse display ────────────────────────────────────────────────────────────

// PrintHeader renders a parsed log header as a human-readable table.
func PrintHeader(w io.Writer, h *LogHeader, filePath string, opts DisplayOptions) {
	base := filepath.Base(filePath)

	// Title bar
	title := fmt.Sprintf(" Betaflight BBL  ▸  %s  ▸  Log #%d", base, h.LogIndex+1)
	bar := strings.Repeat("─", 72)

	fmt.Fprintf(w, "\n%s%s%s\n", opts.c(ansiBold+ansiCyan), bar, opts.c(ansiReset))
	fmt.Fprintf(w, "%s%s%s\n", opts.c(ansiBold+ansiWhite), title, opts.c(ansiReset))
	fmt.Fprintf(w, "%s%s%s\n\n", opts.c(ansiCyan), bar, opts.c(ansiReset))

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "%s%-32s  %s%s\n",
		opts.c(ansiBold+ansiBlue), "KEY",
		"VALUE", opts.c(ansiReset))
	fmt.Fprintf(tw, "%s%-32s  %s%s\n",
		opts.c(ansiDim), strings.Repeat("─", 32),
		strings.Repeat("─", 38), opts.c(ansiReset))

	for _, field := range h.Fields {
		val := field.Value
		if opts.MaxValLen > 0 && len(val) > opts.MaxValLen {
			val = val[:opts.MaxValLen-3] + "..."
		}
		keyColor := opts.c(ansiWhite)
		valColor := opts.c(ansiReset)
		// Highlight known interesting keys
		switch categorise(field.Key) {
		case "pid":
			keyColor = opts.c(ansiYellow)
		case "filter":
			keyColor = opts.c(ansiCyan)
		case "rate":
			keyColor = opts.c(ansiGreen)
		}
		fmt.Fprintf(tw, "%s%-32s%s  %s%s%s\n",
			keyColor, field.Key, opts.c(ansiReset),
			valColor, val, opts.c(ansiReset))
	}
	tw.Flush()

	fmt.Fprintf(w, "\n%s%d fields%s\n\n",
		opts.c(ansiDim), len(h.Fields), opts.c(ansiReset))
}

// ─── Diff display ─────────────────────────────────────────────────────────────

// PrintDiff renders a DiffResult to w.
func PrintDiff(w io.Writer, d *DiffResult, opts DisplayOptions) {
	baseA := filepath.Base(d.FileA)
	baseB := filepath.Base(d.FileB)

	bar := strings.Repeat("─", 72)
	fmt.Fprintf(w, "\n%s%s%s\n", opts.c(ansiBold+ansiCyan), bar, opts.c(ansiReset))
	fmt.Fprintf(w, "%s BBL Header Diff%s\n", opts.c(ansiBold+ansiWhite), opts.c(ansiReset))
	fmt.Fprintf(w, "   %sA:%s %s  (log #%d)\n", opts.c(ansiRed+ansiBold), opts.c(ansiReset), baseA, d.LogA+1)
	fmt.Fprintf(w, "   %sB:%s %s  (log #%d)\n", opts.c(ansiGreen+ansiBold), opts.c(ansiReset), baseB, d.LogB+1)
	fmt.Fprintf(w, "%s%s%s\n\n", opts.c(ansiCyan), bar, opts.c(ansiReset))

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, e := range d.Entries {
		if opts.HideEqual && e.Kind == DiffEqual {
			continue
		}

		var symbol, color string
		switch e.Kind {
		case DiffEqual:
			symbol = "="
			color = opts.c(ansiDim)
		case DiffAdded:
			symbol = "+"
			color = opts.c(ansiGreen + ansiBold)
		case DiffRemoved:
			symbol = "-"
			color = opts.c(ansiRed + ansiBold)
		case DiffChanged:
			symbol = "~"
			color = opts.c(ansiYellow + ansiBold)
		}

		switch e.Kind {
		case DiffEqual:
			fmt.Fprintf(tw, "%s[%s]%s\t%-36s\t%s%s\n",
				color, symbol, opts.c(ansiReset),
				e.Key, truncate(e.ValueA, 50), opts.c(ansiReset))
		case DiffAdded:
			fmt.Fprintf(tw, "%s[%s]%s\t%-36s\t%s%s\n",
				color, symbol, opts.c(ansiReset),
				e.Key, e.ValueB, opts.c(ansiReset))
		case DiffRemoved:
			fmt.Fprintf(tw, "%s[%s]%s\t%-36s\t%s%s\n",
				color, symbol, opts.c(ansiReset),
				e.Key, e.ValueA, opts.c(ansiReset))
		case DiffChanged:
			fmt.Fprintf(tw, "%s[%s]%s\t%-36s\t%s%s%s  →  %s%s%s\n",
				color, symbol, opts.c(ansiReset),
				e.Key,
				opts.c(ansiRed), e.ValueA, opts.c(ansiReset),
				opts.c(ansiGreen), e.ValueB, opts.c(ansiReset))
		}
	}
	tw.Flush()

	// Summary
	fmt.Fprintf(w, "\n%s%s%s\n", opts.c(ansiCyan), bar, opts.c(ansiReset))
	fmt.Fprintf(w, " %sSummary:%s  ", opts.c(ansiBold), opts.c(ansiReset))
	fmt.Fprintf(w, "%s%d equal%s  ", opts.c(ansiDim), d.Stats.Equal, opts.c(ansiReset))
	fmt.Fprintf(w, "%s%d changed%s  ", opts.c(ansiYellow), d.Stats.Changed, opts.c(ansiReset))
	fmt.Fprintf(w, "%s%d added%s  ", opts.c(ansiGreen), d.Stats.Added, opts.c(ansiReset))
	fmt.Fprintf(w, "%s%d removed%s\n", opts.c(ansiRed), d.Stats.Removed, opts.c(ansiReset))
	fmt.Fprintf(w, "%s%s%s\n\n", opts.c(ansiCyan), bar, opts.c(ansiReset))
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func categorise(key string) string {
	kl := strings.ToLower(key)
	switch {
	case strings.Contains(kl, "pid") || strings.HasSuffix(kl, "pid"):
		return "pid"
	case strings.HasPrefix(kl, "rc_") || strings.HasPrefix(kl, "rate"):
		return "rate"
	case strings.Contains(kl, "lpf") || strings.Contains(kl, "notch") || strings.Contains(kl, "filter"):
		return "filter"
	}
	return ""
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

// PrintFileSummary prints a brief overview of a multi-log BBL file.
func PrintFileSummary(w io.Writer, result *ParseResult, opts DisplayOptions) {
	bar := strings.Repeat("─", 72)
	fmt.Fprintf(w, "\n%s%s%s\n", opts.c(ansiBold+ansiCyan), bar, opts.c(ansiReset))
	fmt.Fprintf(w, "%s  %s  — %d flight log(s)%s\n",
		opts.c(ansiBold+ansiWhite), result.FilePath, len(result.Logs), opts.c(ansiReset))

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, h := range result.Logs {
		craft, _ := h.Get("Craft name")
		start, _ := h.Get("Log start datetime")
		if craft == "" { craft = "—" }
		if start == "" { start = "—" }
		fmt.Fprintf(tw, "  %s#%d%s\t%s\t%s\t%s(%d fields)%s\n",
			opts.c(ansiYellow), h.LogIndex+1, opts.c(ansiReset),
			craft, start,
			opts.c(ansiDim), len(h.Fields), opts.c(ansiReset))
	}
	tw.Flush()
	fmt.Fprintf(w, "%s%s%s\n\n", opts.c(ansiCyan), bar, opts.c(ansiReset))
}
