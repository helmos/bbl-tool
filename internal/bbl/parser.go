// Package bbl provides parsing and analysis utilities for Betaflight Blackbox Log (BBL) files.
//
// BBL binary format notes:
//   - Header lines are ASCII: "H key:value\n"
//   - "H Product:..." marks the start of a new log segment
//   - Binary frame data follows headers with NO guaranteed newline before
//     the next log's "H Product:" line
//
// Strategy: scan for the literal byte sequence "H Product:" to locate log
// boundaries, then parse each segment's header lines normally.
package bbl

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// Field is a single key→value header entry, preserving declaration order.
type Field struct {
	Key   string
	Value string
}

// LogHeader holds all header fields for one log segment.
type LogHeader struct {
	LogIndex int
	Fields   []Field
	index    map[string]int
}

func newLogHeader(idx int) *LogHeader {
	return &LogHeader{LogIndex: idx, index: make(map[string]int)}
}

// Set inserts or updates a field value.
func (h *LogHeader) Set(key, value string) {
	if i, ok := h.index[key]; ok {
		h.Fields[i].Value = value
		return
	}
	h.index[key] = len(h.Fields)
	h.Fields = append(h.Fields, Field{key, value})
}

// Get returns the value for key and whether it was found.
func (h *LogHeader) Get(key string) (string, bool) {
	if i, ok := h.index[key]; ok {
		return h.Fields[i].Value, true
	}
	return "", false
}

// ParseResult is the outcome of parsing a single BBL file.
type ParseResult struct {
	FilePath string
	Logs     []*LogHeader
}

// ParseFile reads and parses all log headers from a BBL file on disk.
func ParseFile(path string) (*ParseResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening %q: %w", path, err)
	}
	defer f.Close()
	return parseReader(f, path)
}

// needle is the byte sequence that marks the start of every BBL log segment.
var needle = []byte("H Product:")

// parseReader splits the stream into log segments by scanning for "H Product:"
// regardless of newline boundaries (handles binary frame data between logs).
func parseReader(r io.Reader, path string) (*ParseResult, error) {
	// Read the full file; BBL header sections are tiny (a few KB each),
	// binary frame data may be large but we still need to scan through it.
	// For very large files, a chunked implementation would be needed, but
	// typical flight logs are well under 100 MB.
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading %q: %w", path, err)
	}

	result := &ParseResult{FilePath: path}

	// Find all offsets where "H Product:" occurs.
	var starts []int
	remaining := data
	offset := 0
	for {
		idx := bytes.Index(remaining, needle)
		if idx < 0 {
			break
		}
		starts = append(starts, offset+idx)
		remaining = remaining[idx+len(needle):]
		offset += idx + len(needle)
	}

	if len(starts) == 0 {
		return result, nil
	}

	// Each segment runs from starts[i] to starts[i+1] (exclusive).
	for i, start := range starts {
		var segEnd int
		if i+1 < len(starts) {
			segEnd = starts[i+1]
		} else {
			segEnd = len(data)
		}
		seg := data[start:segEnd]

		h := parseSegment(seg, i)
		if h != nil && len(h.Fields) > 0 {
			result.Logs = append(result.Logs, h)
		}
	}

	return result, nil
}

// parseSegment parses all "H key:value" lines from a single log segment's bytes.
// The segment starts at "H Product:" so is guaranteed to begin with a header line.
func parseSegment(seg []byte, logIdx int) *LogHeader {
	h := newLogHeader(logIdx)
	br := bufio.NewReader(bytes.NewReader(seg))

	for {
		line, err := br.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")

		if strings.HasPrefix(line, "H ") {
			content := line[2:]
			if ci := strings.Index(content, ":"); ci >= 0 {
				h.Set(content[:ci], content[ci+1:])
			}
		} else if line != "" && !strings.HasPrefix(line, "H ") {
			// First non-header, non-empty line signals end of header block.
			// (Binary frame data starts here.)
			break
		}

		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
	}

	return h
}
