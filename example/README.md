# fflow: Demo and Usage Examples

This directory contains a ready-made set of test data and pipeline configurations ("flow") demonstrating the capabilities, reliability, and performance of the **fflow** utilities.

---

## Directory Structure

- **`data/`** — a set of test files of various types:
- `reports/` — text reports (`.txt`)
- `logs/` — server and application logs (`.log`)
- `docs/` — Markdown documentation (`.md`)
- `configs/` — configuration file (`.json`)
- **`flow_linear.yaml`** — sequential (linear) pipeline:

1. `var` — environment application declaration.

2. `filter` — filter files with the `.txt` extension only.

3. `copy` — create a backup copy of the viewed files.
4. `rename` — adds the `processed_` prefix.

5. `merge` — combines all reports into a single structured document with separators and headers.

6. `zip` — archives the results in a compressed ZIP archive.
- **`flow_dag.yaml`** — parallel directed dependency graph (DAG):
- **Branch 1 (`process_docs`)**: filters `.md`, adds the `doc_` prefix, copies to the `output_dag/docs` directory.

- **Branch 2 (`process_logs`)**: filters `.log`, merges in parallel into a single `aggregated_system.log`.

- **Branch 3 (`create_bundle`)**: assumes branches 1 and 2 are executed, creates a single archive `release_bundle.zip`.
- Branch 4 (verify_bundle): Unpacks the created archive into output_dag/verified to verify authenticity.

- Branch 5 (audit_files): Run an external audit command (cmd) on the unpacked files.
- run_demo.ps1 — a script for Windows PowerShell.
- run_demo.sh — a script for Linux/macOS/Bash.

---

## Quick Start

### In Windows PowerShell:
```powershell
powershell -ExecutionPolicy Bypass -File ./example/run_demo.ps1
```

### In Linux/macOS/Git Bash:
``` bash
chmod +x ./example/run_demo.sh
./example/run_demo.sh
```

---

## Manually Run a Single Command

### 1. Directory Analysis
``` bash
Flow Info Example/Data
```
Quickly scans the folder structure, displaying file locations, sizes, and relative paths.

### 2. Calculate Line, Word, and Character Statistics
``` bash
Statistics Example fflow/data -r
```
Multithreadedly counts the number of lines, words, characters, and the total amount of time in milliseconds.

### 3. Running a linear pipeline
``` bash
fflow example/data -r --file example/flow_linear.yaml
```
Results will be saved to `example/output_linear/`.

### 4. Running a parallel DAG
``` bash
fflow example/data -r --file example/flow_dag.yaml --verbose
```
Results will be saved to `example/output_dag/`.

### 5. Single-line inline pipelines (without YAML files)
``` bash
fflow example/data -r -c 'filter --ext log; copy -d example/output_inline; cmd --exec "echo [COPIED] {}"'
```
Demonstrates convenient quick scripting using the `-c` / `--cmd` flag.