# bbl-tool

A command-line analyzer for **Betaflight Blackbox Log (BBL)** files, written in Go with zero external dependencies.

Designed for pilots and tuners who want to quickly inspect, compare, and extract header data from `.bbl` recordings — without loading a full GUI tool.

---

## Features

- **Parse** header fields from any BBL file with colour-coded, aligned output
- **Diff** headers between two files (or two logs within the same file) to spot what changed between tunes
- **Query** a specific field across a whole folder of files in one command — replacing the `parse | grep` loop
- **List** all flight logs inside a multi-flight recording
- **Export** headers as structured JSON with flexible field filtering
- Full support for **multi-log BBL files** (multiple flights in a single recording session)

---

## Installation

Requires **Go 1.21+**. No external packages needed.

```bash
git clone https://github.com/yourname/bbl-tool.git
cd bbl-tool
go build -o bbl-tool .
```

### Cross-compile

```bash
# macOS Apple Silicon
GOOS=darwin GOARCH=arm64 go build -o bbl-tool .

# Windows
GOOS=windows GOARCH=amd64 go build -o bbl-tool.exe .

# Linux
GOOS=linux GOARCH=amd64 go build -o bbl-tool .
```

### Install to PATH

```bash
go install .
# binary lands in $(go env GOPATH)/bin/
```

---

## Commands

### `list` — inspect a file before doing anything else

```
bbl-tool list [--json] [--no-color] <file.bbl> [file2.bbl ...]
```

Shows how many flight logs are inside each file, with craft name and start time.

```
FILE                       LOG  CRAFT    START TIME               FIELDS
-------------------------  ---  -------  -----------------------  ------
data/btfl_all.bbl          #1   WHOOPS5  2024-01-15T09:00:00.000  44
                           #2   WHOOPS5  2024-01-15T09:12:00.000  44
                           #3   WHOOPS5  2024-01-15T09:25:00.000  44
data/btfl_001.bbl          #1   WHOOPS5  2024-01-11T10:00:00.000  44

4 log(s) across 2 file(s)
```

```bash
bbl-tool list data/*.bbl
bbl-tool list --json data/*.bbl
```

---

### `parse` — display all header fields

```
bbl-tool parse [--log N] [--max-value N] [--no-color] <file.bbl>
```

Prints every header field as an aligned table. PID fields are highlighted yellow, rate fields green, filter fields cyan. Defaults to showing **all logs** in the file.

```bash
bbl-tool parse flight.bbl             # all logs
bbl-tool parse --log 2 flight.bbl     # only log #2
bbl-tool parse --no-color flight.bbl | less
```

| Flag | Default | Description |
|---|---|---|
| `--log N` | `0` (all) | Which log to display (1-based; 0 = all) |
| `--max-value N` | `80` | Truncate values longer than N characters |
| `--no-color` | off | Disable ANSI colour output |

---

### `query` — extract a field across many files

```
bbl-tool query --field <key>[,key2,...] [--log N] [--json] [--no-color] <file1.bbl> [file2.bbl ...]
```

The replacement for the `parse | grep` loop. Extracts one or more fields from every file (and every log within each file) and displays them as an aligned table.

```bash
# Single field, many files
bbl-tool query --field gyro_lpf2_static_hz data/*.bbl

# Multiple fields at once
bbl-tool query --field rollPID,pitchPID,yawPID data/*.bbl

# All logs within a multi-flight file
bbl-tool query --field dterm_lpf_hz --log 0 multi_flight.bbl

# Machine-readable JSON output
bbl-tool query --field gyro_lpf2_static_hz --json data/*.bbl
```

Example output:

```
FILE               LOG  GYRO_LPF2_STATIC_HZ
-----------------  ---  -------------------
data/btfl_001.bbl  #1   600
data/btfl_002.bbl  #1   0
data/btfl_003.bbl  #1   0
data/btfl_004.bbl  #1   600
data/btfl_all.bbl  #1   600
                   #2   0
                   #3   1000
```

Missing fields show `—` instead of silently skipping the row. Non-zero values are highlighted in yellow.

| Flag | Default | Description |
|---|---|---|
| `--field` | — | Comma-separated field names to extract (required) |
| `--log N` | `0` (all) | Log index per file (0 = all logs in each file) |
| `--json` | off | Output as a JSON array |
| `--no-color` | off | Plain text output |

---

### `diff` — compare two headers

```
bbl-tool diff [--log1 N] [--log2 N] [--only-changes] [--no-color] <file-a.bbl> <file-b.bbl>
```

Compares headers field by field with a colour-coded legend:

| Symbol | Meaning |
|---|---|
| `[=]` | Field is identical in both |
| `[~]` | Value has changed (shows old → new) |
| `[+]` | Field is new in file B |
| `[-]` | Field was removed in file B |

```bash
# Before/after tune comparison
bbl-tool diff pre_tune.bbl post_tune.bbl

# Show only what changed
bbl-tool diff --only-changes pre_tune.bbl post_tune.bbl

# Compare log #1 vs log #3 within the same multi-flight file
bbl-tool diff --log1 1 --log2 3 multi_flight.bbl multi_flight.bbl
```

Example output:

```
────────────────────────────────────────────────────────────────────────
 BBL Header Diff
   A: pre_tune.bbl  (log #1)
   B: post_tune.bbl  (log #1)
────────────────────────────────────────────────────────────────────────

[~]  rollPID                         40,40,30  →  46,44,34
[~]  pitchPID                        58,50,35  →  62,52,38
[~]  dterm_lpf_hz                    100       →  120
[~]  gyro_lowpass_hz                 100       →  120

────────────────────────────────────────────────────────────────────────
 Summary:  37 equal  4 changed  0 added  0 removed
```

| Flag | Default | Description |
|---|---|---|
| `--log1 N` | `1` | Log index from file A |
| `--log2 N` | `1` | Log index from file B |
| `--only-changes` | off | Hide identical fields |
| `--no-color` | off | Plain text output |

---

### `json` — export headers as JSON

```
bbl-tool json [--log N] [--include keys] [--exclude keys] [--prefix prefixes] [--filter-file file] [--out file] <file.bbl>
```

Exports header fields as structured JSON. Supports field filtering to keep output focused on what matters. Exports **all logs** by default.

```bash
# Export everything
bbl-tool json flight.bbl

# Only PID and filter fields
bbl-tool json --prefix pid,dterm,gyro flight.bbl

# Specific keys only
bbl-tool json --include rollPID,pitchPID,yawPID flight.bbl

# Use a reusable filter preset
bbl-tool json --filter-file pid_filter.json --out result.json flight.bbl

# One specific log from a multi-flight file
bbl-tool json --log 2 multi_flight.bbl
```

Multi-log files produce a JSON array:

```json
[
  {
    "file": "multi_flight.bbl",
    "log_index": 0,
    "craft_name": "WHOOPS5",
    "firmware": "Betaflight / STM32F7X2 (S7X) 4.3.0 ...",
    "header": {
      "rollPID": "40,40,30",
      "pitchPID": "58,50,35",
      "dterm_lpf_hz": "100"
    }
  },
  {
    "file": "multi_flight.bbl",
    "log_index": 1,
    ...
  }
]
```

#### Filter file format

Create a `filters.json` file to save and reuse field selections:

```json
{
  "include": ["rollPID", "pitchPID", "yawPID", "looptime"],
  "exclude": ["Field I name", "Field I signed", "Field I predictor"],
  "prefix":  ["dterm_", "gyro_lowpass", "gyro_lpf", "iterm", "anti_gravity"]
}
```

Filter rules (applied in order):
1. `exclude` — always wins, regardless of other rules
2. `prefix` — include any key whose name starts with the given prefix
3. `include` — include exact key matches
4. If no `include` or `prefix` is set, all fields are included

| Flag | Description |
|---|---|
| `--log N` | Log index to export (0 = all, default) |
| `--include a,b` | Comma-separated exact key names to include |
| `--exclude a,b` | Comma-separated exact key names to exclude |
| `--prefix a,b` | Include keys starting with these prefixes |
| `--filter-file` | Path to a JSON filter definition file |
| `--out` | Write output to file instead of stdout |

---

## Project Structure

```
bbl-tool/
├── main.go                     # Entry point
├── go.mod                      # Module definition (no external deps)
├── cmd/
│   ├── root.go                 # Subcommand dispatcher
│   ├── parse.go                # parse subcommand
│   ├── diff.go                 # diff subcommand
│   ├── json_cmd.go             # json subcommand
│   ├── query.go                # query subcommand
│   └── list.go                 # list subcommand
├── internal/bbl/
│   ├── parser.go               # BBL header parser (multi-log aware)
│   ├── diff.go                 # Diff logic and result types
│   ├── json.go                 # JSON serialisation + Filter type
│   └── display.go              # ANSI colour terminal rendering
└── testdata/
    ├── btfl_001.bbl            # Sample single-log file
    ├── btfl_002.bbl            # Sample single-log file
    ├── multi_flight.bbl        # Sample multi-log file (3 flights)
    └── pid_filter.json         # Example filter preset
```

---

## BBL Format Notes

Betaflight BBL files are mixed ASCII/binary:

- Every header line is ASCII text in the form `H key:value\n`
- The `H Product:` line marks the start of each log segment
- Binary frame data follows the headers with no guaranteed newline before the next segment
- A single file can contain multiple complete flight logs back-to-back

The parser locates log boundaries by scanning for the literal `H Product:` byte sequence, which is the same strategy used by Betaflight's own `blackbox_decode` tool. This correctly handles binary frame data between segments regardless of newline placement.

---

## License

MIT
