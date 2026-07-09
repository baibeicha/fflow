# 📊 Info Command

The `info` command traverses directories to calculate accumulated sizes, item counts, and displays a formatted table of all matched files.

Because `fflow` utilizes `fastwalk`, it calculates deep directory sizes magnitudes faster than standard OS utilities.

### Basic Usage
```bash
# Scan current directory and sort by size descending
fflow info --sort-by size:desc

# Scan multiple paths for Go files and format sizes as bytes
fflow info -p ./src,./tests -e .go --bytes
```

### Flags
| Flag | Short | Description | Default |
| :--- | :---: | :--- | :--- |
| `--bytes` | `-b` | Display raw byte counts instead of human-readable formats (e.g. `1048576` vs `1 MB`). | `false` |
| `--limit` | | Limit the number of displayed results in the table. | - |
| `--offset`| | Skip the first N results. | - |
