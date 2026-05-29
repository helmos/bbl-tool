// Package bbl provides parsing and analysis utilities for Betaflight Blackbox Log (BBL) files.
//
// BBL file format notes:
//   - Header lines are ASCII text prefixed with "H "  (e.g. "H rollPID:40,40,30")
//   - A "H Product:..." line marks the start of a new log segment within a file
//   - After the header block the remainder is binary frame data; we skip it safely
//     by discarding lines longer than maxLineBytes (binary rarely has newlines
//     every ≤8 KB, and when it does the line simply won't start with "H ")
package bbl

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

const maxLineBytes = 8192

// Field is a single key→value header entry, preserving declaration order.
type Field struct {
	Key   string
	Value string
}

// LogHeader holds all header fields for one log segment.
type LogHeader struct {
	LogIndex int
	Fields   []Field
	index    map[string]int // key → position in Fields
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

// ParseFile reads and parses the headers from a BBL file on disk.
func ParseFile(path string) (*ParseResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening %q: %w", path, err)
	}
	defer f.Close()
	return parseReader(f, path)
}

func parseReader(r io.Reader, path string) (*ParseResult, error) {
	result := &ParseResult{FilePath: path}
	br := bufio.NewReaderSize(r, 1<<20) // 1 MB read buffer

	var cur *LogHeader
	logIdx := 0

	for {
		line, err := readLimitedLine(br)
		if line != "" {
			if key, value, ok := splitHeaderLine(line); ok {
				if key == "Product" {
					// New log segment boundary
					if cur != nil {
						result.Logs = append(result.Logs, cur)
						logIdx++
					}
					cur = newLogHeader(logIdx)
				}
				if cur == nil {
					cur = newLogHeader(logIdx)
				}
				cur.Set(key, value)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading %q: %w", path, err)
		}
	}

	if cur != nil && len(cur.Fields) > 0 {
		result.Logs = append(result.Logs, cur)
	}
	return result, nil
}

// readLimitedLine reads up to maxLineBytes until '\n'.
// Lines longer than the limit are silently discarded (binary frame data).
func readLimitedLine(r *bufio.Reader) (string, error) {
	var buf [maxLineBytes]byte
	n := 0

	for {
		b, err := r.ReadByte()
		if err != nil {
			line := strings.TrimRight(string(buf[:n]), "\r")
			return line, err
		}
		if b == '\n' {
			return strings.TrimRight(string(buf[:n]), "\r"), nil
		}
		if n < maxLineBytes {
			buf[n] = b
			n++
		}
		// If we overflow, keep consuming until '\n' then return empty
		if n == maxLineBytes {
			for {
				b2, err2 := r.ReadByte()
				if err2 != nil {
					return "", err2
				}
				if b2 == '\n' {
					return "", nil
				}
			}
		}
	}
}

// splitHeaderLine parses "H key:value" → key, value, true.
func splitHeaderLine(line string) (key, value string, ok bool) {
	if !strings.HasPrefix(line, "H ") {
		return "", "", false
	}
	content := line[2:]
	ci := strings.Index(content, ":")
	if ci < 0 {
		return "", "", false
	}
	return content[:ci], content[ci+1:], true
}
