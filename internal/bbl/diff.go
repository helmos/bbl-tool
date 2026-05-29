package bbl

// DiffKind classifies how a field differs between two headers.
type DiffKind string

const (
	DiffEqual   DiffKind = "equal"
	DiffAdded   DiffKind = "added"   // present in B, absent in A
	DiffRemoved DiffKind = "removed" // present in A, absent in B
	DiffChanged DiffKind = "changed"
)

// DiffEntry represents a single field comparison result.
type DiffEntry struct {
	Kind   DiffKind
	Key    string
	ValueA string // value in file A (empty for Added)
	ValueB string // value in file B (empty for Removed)
}

// DiffStats summarises a diff result.
type DiffStats struct {
	Equal, Changed, Added, Removed int
}

// DiffResult is the full comparison between two log headers.
type DiffResult struct {
	FileA, FileB string
	LogA, LogB   int
	Entries      []DiffEntry
	Stats        DiffStats
}

// DiffHeaders compares header a (from fileA) against header b (from fileB).
// The output order follows A's field order, with B-only fields appended at the end.
func DiffHeaders(a, b *LogHeader, fileA, fileB string) *DiffResult {
	res := &DiffResult{
		FileA: fileA, FileB: fileB,
		LogA: a.LogIndex, LogB: b.LogIndex,
	}

	bMap := make(map[string]string, len(b.Fields))
	for _, f := range b.Fields {
		bMap[f.Key] = f.Value
	}

	seenInA := make(map[string]bool, len(a.Fields))
	for _, f := range a.Fields {
		seenInA[f.Key] = true
		bVal, inB := bMap[f.Key]
		switch {
		case !inB:
			res.Entries = append(res.Entries, DiffEntry{DiffRemoved, f.Key, f.Value, ""})
			res.Stats.Removed++
		case f.Value == bVal:
			res.Entries = append(res.Entries, DiffEntry{DiffEqual, f.Key, f.Value, bVal})
			res.Stats.Equal++
		default:
			res.Entries = append(res.Entries, DiffEntry{DiffChanged, f.Key, f.Value, bVal})
			res.Stats.Changed++
		}
	}

	// Fields only in B (append in B's order)
	for _, f := range b.Fields {
		if !seenInA[f.Key] {
			res.Entries = append(res.Entries, DiffEntry{DiffAdded, f.Key, "", f.Value})
			res.Stats.Added++
		}
	}

	return res
}

// OnlyDiffs returns a new DiffResult containing only non-equal entries.
func (r *DiffResult) OnlyDiffs() *DiffResult {
	out := &DiffResult{
		FileA: r.FileA, FileB: r.FileB,
		LogA: r.LogA, LogB: r.LogB,
		Stats: r.Stats,
	}
	for _, e := range r.Entries {
		if e.Kind != DiffEqual {
			out.Entries = append(out.Entries, e)
		}
	}
	return out
}
