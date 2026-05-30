package bbl

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Filter controls which fields are emitted in JSON output.
type Filter struct {
	Include []string `json:"include"` // exact key match (case-insensitive)
	Exclude []string `json:"exclude"` // exact key match (case-insensitive); always applied
	Prefix  []string `json:"prefix"`  // include keys whose lowercase value starts with one of these
}

// FilterFromFile loads a filter from a JSON file:
//
//	{
//	  "include": ["rollPID", "pitchPID"],
//	  "exclude": ["Field I name", "Field I signed"],
//	  "prefix":  ["dterm_", "gyro_lowpass"]
//	}
func FilterFromFile(path string) (*Filter, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("opening filter file %q: %w", path, err)
	}
	var f Filter
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parsing filter file %q: %w", path, err)
	}
	return &f, nil
}

// matches reports whether a field key passes the filter rules.
func (f *Filter) matches(key string) bool {
	kl := strings.ToLower(key)

	for _, e := range f.Exclude {
		if strings.ToLower(e) == kl {
			return false
		}
	}

	if len(f.Include) == 0 && len(f.Prefix) == 0 {
		return true
	}

	for _, p := range f.Prefix {
		if strings.HasPrefix(kl, strings.ToLower(p)) {
			return true
		}
	}

	for _, inc := range f.Include {
		if strings.ToLower(inc) == kl {
			return true
		}
	}

	return false
}

// JSONOutput is the schema for a single log header exported as JSON.
type JSONOutput struct {
	File      string            `json:"file"`
	LogIndex  int               `json:"log_index"`
	CraftName string            `json:"craft_name,omitempty"`
	Firmware  string            `json:"firmware,omitempty"`
	Header    map[string]string `json:"header"`
	// preserve key order via a separate slice (used during marshal)
	orderedKeys []string
}

// MarshalJSON emits the header keys in their original declaration order.
func (o *JSONOutput) MarshalJSON() ([]byte, error) {
	type Alias struct {
		File      string            `json:"file"`
		LogIndex  int               `json:"log_index"`
		CraftName string            `json:"craft_name,omitempty"`
		Firmware  string            `json:"firmware,omitempty"`
		Header    json.RawMessage   `json:"header"`
	}

	// Build ordered header JSON manually
	var hb strings.Builder
	hb.WriteString("{")
	for i, k := range o.orderedKeys {
		kb, _ := json.Marshal(k)
		vb, _ := json.Marshal(o.Header[k])
		if i > 0 {
			hb.WriteString(",")
		}
		hb.Write(kb)
		hb.WriteString(":")
		hb.Write(vb)
	}
	hb.WriteString("}")

	return json.Marshal(&Alias{
		File:      o.File,
		LogIndex:  o.LogIndex,
		CraftName: o.CraftName,
		Firmware:  o.Firmware,
		Header:    json.RawMessage(hb.String()),
	})
}

// JSONHeader serialises a LogHeader to indented JSON, applying an optional filter.
func JSONHeader(h *LogHeader, filePath string, filter *Filter) ([]byte, error) {
	out := &JSONOutput{
		File:     filePath,
		LogIndex: h.LogIndex,
		Header:   make(map[string]string),
	}

	if v, ok := h.Get("Craft name"); ok {
		out.CraftName = v
	}
	if v, ok := h.Get("Firmware revision"); ok {
		out.Firmware = v
	}

	for _, field := range h.Fields {
		if filter != nil && !filter.matches(field.Key) {
			continue
		}
		out.Header[field.Key] = field.Value
		out.orderedKeys = append(out.orderedKeys, field.Key)
	}

	return json.MarshalIndent(out, "", "  ")
}
