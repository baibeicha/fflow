# 🗑️ Delete Command

The `delete` command allows for targeted, bulk deletion of files. By combining it with global filters, you can aggressively clean up cache files, build artifacts, and massive logs instantly.

**⚠️ WARNING: Deletion is permanent. Use with caution.**

### Basic Usage
```bash
# Delete all .log files recursively
fflow delete -e .log -r

# Delete temporary files larger than 50MB
fflow delete -e .tmp --min-size 50mb -r
```

### Safety Flags
To prevent catastrophic accidental deletions, `fflow` will prompt for confirmation if more than 5 files match the filter.

To bypass this prompt (useful for CI/CD environments), use the `--force` flag.

### Flags
| Flag | Short | Description | Default |
| :--- | :---: | :--- | :--- |
| `--force` | `-f` | Skip user confirmation prompts. | `false` |
