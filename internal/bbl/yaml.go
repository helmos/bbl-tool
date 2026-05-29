package bbl

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Filter controls which fields are emitted in YAML output.
type Filter struct {
	Include []string // exact key match (case-insensitive); empty = include all
	Exclude []string // exact key match (case-insensitive); always applied
	Prefix  []string // include keys whose lowercase value starts with one of these
}

// FilterFromFile loads a filter from a simple YAML file with the shape:
//
//	include:
//	  - rollPID
//	exclude:
//	  - "Field I name"
//	prefix:
//	  - pid
//	  - rate
func FilterFromFile(path string) (*Filter, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening filter file %q: %w", path, err)
	}
	defer f.Close()
	return parseFilter(f)
}

func parseFilter(r io.Reader) (*Filter, error) {
	filter := &Filter{}
	scanner := bufio.NewScanner(r)
	var section string

	for scanner.Scan() {
		raw := scanner.Text()
		line := strings.TrimRight(raw, " \t\r")

		// Skip blank lines and comments
		if line == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}

		trimmed := strings.TrimSpace(line)

		// Section headers: "include:", "exclude:", "prefix:"
		if !strings.HasPrefix(trimmed, "-") {
			section = strings.TrimSuffix(trimmed, ":")
			continue
		}

		// List item
		val := strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
		val = strings.Trim(val, `"'`)

		switch section {
		case "include":
			filter.Include = append(filter.Include, val)
		case "exclude":
			filter.Exclude = append(filter.Exclude, val)
		case "prefix":
			filter.Prefix = append(filter.Prefix, val)
		}
	}
	return filter, scanner.Err()
}

// matches reports whether a field key passes the filter rules.
func (f *Filter) matches(key string) bool {
	kl := strings.ToLower(key)

	// Exclusions always win
	for _, e := range f.Exclude {
		if strings.ToLower(e) == kl {
			return false
		}
	}

	// No positive filters → include everything (exclusions still apply above)
	if len(f.Include) == 0 && len(f.Prefix) == 0 {
		return true
	}

	// Prefix match
	for _, p := range f.Prefix {
		if strings.HasPrefix(kl, strings.ToLower(p)) {
			return true
		}
	}

	// Exact include match
	for _, inc := range f.Include {
		if strings.ToLower(inc) == kl {
			return true
		}
	}

	// Had positive filters but none matched
	return false
}

// --- YAML serialisation (stdlib, no external deps) ---

// YAMLHeader serialises a LogHeader to YAML, applying an optional filter.
// The output is valid YAML 1.2.
func YAMLHeader(h *LogHeader, filePath string, filter *Filter) string {
	var sb strings.Builder
	w := &sb

	fmt.Fprintf(w, "file: %s\n", yamlString(filePath))
	fmt.Fprintf(w, "log_index: %d\n", h.LogIndex)

	// Convenience top-level fields (lifted from header if present)
	if v, ok := h.Get("Craft name"); ok {
		fmt.Fprintf(w, "craft_name: %s\n", yamlString(v))
	}
	if v, ok := h.Get("Firmware revision"); ok {
		fmt.Fprintf(w, "firmware: %s\n", yamlString(v))
	}
	if v, ok := h.Get("Firmware date"); ok {
		fmt.Fprintf(w, "firmware_date: %s\n", yamlString(v))
	}

	fmt.Fprintf(w, "header:\n")

	for _, field := range h.Fields {
		if filter != nil && !filter.matches(field.Key) {
			continue
		}
		fmt.Fprintf(w, "  %s: %s\n", yamlKey(field.Key), yamlString(field.Value))
	}

	return sb.String()
}

// yamlKey quotes a key if it contains special characters.
func yamlKey(k string) string {
	if needsQuoting(k) {
		return `"` + yamlEscape(k) + `"`
	}
	return k
}

// yamlString always quotes the value for safety.
func yamlString(v string) string {
	return `"` + yamlEscape(v) + `"`
}

func needsQuoting(s string) bool {
	for _, c := range s {
		if c == ':' || c == '[' || c == ']' || c == '{' || c == '}' ||
			c == '#' || c == '&' || c == '*' || c == '!' || c == '|' ||
			c == '>' || c == '\'' || c == '"' || c == '%' || c == '@' ||
			c == '`' || c == ' ' {
			return true
		}
	}
	return false
}

func yamlEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, "\r", `\r`)
	s = strings.ReplaceAll(s, "\t", `\t`)
	return s
}
