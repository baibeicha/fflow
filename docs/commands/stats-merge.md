# 📝 Text Operations: Stats & Merge

These commands are specifically designed to handle textual analysis and file concatenation at scale.

---

## 📈 `stats` - Text Metrics

The `stats` command reads through matched text files, tallying up total lines, words, and characters. It's incredibly useful for project audits or analyzing log density.

### Usage
```bash
# Get stats for all Markdown files
fflow stats -e .md

# Only count lines (useful for lines-of-code calculation)
fflow stats -e .go,.ts --lines-only
```

### Flags
| Flag | Description | Default |
| :--- | :--- | :--- |
| `--lines-only` | Output only the line count. | `false` |
| `--words-only` | Output only the word count. | `false` |
| `--chars-only` | Output only the character count (including spaces). | `false` |
| `--chars-no-spaces` | Output character count (excluding whitespace). | `false` |

---

## 🔗 `merge` - Concatenation

The `merge` command stitches multiple files together into a single master file. This is perfect for combining split SQL dumps, chunked logs, or multiple CSV files.

### Usage
```bash
# Merge all SQL chunks into one
fflow merge -e .sql -o full_db.sql

# Merge text files, injecting the original file path before each block
fflow merge -e .txt -o compiled.txt --include-path --separator "\n========\n"
```

### Flags
| Flag | Short | Description | Default |
| :--- | :---: | :--- | :--- |
| `--output` | `-o` | **[Required]** The destination file path. | - |
| `--separator` | | String inserted between merged files (supports `\n`, `\t`). | `\n` |
| `--include-path`| | Inject the original file's path as a header before its content. | `false` |
