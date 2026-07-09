# 🌐 Global Filters & Flags

The power of `fflow` comes from its ability to filter exactly which files a command acts upon. Global flags apply to almost every command (`info`, `copy`, `delete`, `pdf`, `flow`, etc.).

---

## 🔍 Path & Traversal

| Flag | Short | Description | Example |
| :--- | :---: | :--- | :--- |
| `--path` | `-p` | Directory to search. Can be used multiple times or comma-separated. | `-p ./src,./test` |
| `--recursive` | `-r` | Search inside all subdirectories deeply. | `-r` |

---

## 🗂️ Filtering by String

| Flag | Short | Description | Example |
| :--- | :---: | :--- | :--- |
| `--extensions` | `-e` | Comma-separated list of allowed extensions. | `-e .go,.md,.txt` |
| `--blacklist` | | Comma-separated list of exact filenames or directories to ignore. | `--blacklist .git,node_modules` |

---

## ⚖️ Filtering by Size

Size filters natively parse human-readable storage suffixes: `b, kb, mb, gb, tb, pb`.

| Flag | Description | Example |
| :--- | :--- | :--- |
| `--min-size` | Ignore files smaller than this. | `--min-size 10mb` |
| `--max-size` | Ignore files larger than this. | `--max-size 1gb` |

---

## 🔄 Sorting

The `--sort-by` flag accepts a comma-separated list of directives.
**Format:** `field:order`

**Allowed Fields:** `name`, `size`, `modtime`, `ext`
**Allowed Orders:** `asc`, `desc`

```bash
# Sort by size descending, then by name ascending
fflow info --sort-by size:desc,name:asc
```

---

## 🖥️ UI & Logging

| Flag | Short | Description |
| :--- | :---: | :--- |
| `--quiet` | `-q` | Mute the UI (spinners, colors, tables). Ideal for CI/CD / cron jobs. |
| `--verbose` | `-v` | Output debug-level system traces. |
