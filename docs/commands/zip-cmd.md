# 🗜️ Legacy Archiving & System Execution

`fflow` brings system shell execution right into the CLI.

---

## 🗜️ `zip` - Archive Creation (Legacy)

**Note: The `zip` command is single-threaded and maintained for backwards compatibility. For high-performance multithreaded archiving, use the `compress` command instead (see [compress documentation](compress-extract.md)).**

The `zip` command packs matched files into a zip archive, preserving their internal directory structures relative to the search paths.

### Basic Usage
```bash
# Zip all log files in a directory
fflow zip -e .log -o backup_logs.zip

# Zip files larger than 10MB
fflow zip --min-size 10mb -o large_files.zip
```

### Flags
| Flag | Short | Description | Default |
| :--- | :---: | :--- | :--- |
| `--output` | `-o` | The output path for the `.zip` archive. | `archive.zip` |
| `--quiet` | `-q` | Suppress all output (useful for cron jobs). | `false` |

---

## 💻 `cmd` - Shell Execution

Execute system shell commands against every file that passes your filters. The execution is parallelized using the `ants` goroutine pool.

### The `{}` Placeholder
Use `{}` in your command string to represent the absolute or relative file path currently being processed.

### Basic Usage
```bash
# Change permissions on all shell scripts
fflow cmd -e .sh --exec "chmod +x {}"

# Process all images through ImageMagick (assuming convert is installed)
fflow cmd -e .jpg --exec "convert {} -resize 50% {}_small.jpg"
```

### Flags
| Flag | Short | Description | Default |
| :--- | :---: | :--- | :--- |
| `--exec` | | **[Required]** The shell command to execute. Use `{}` for the file path. | - |
