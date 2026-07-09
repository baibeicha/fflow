# 📂 File Operations: Copy & Move

The `copy` and `move` commands provide surgical precision over bulk file manipulation, utilizing parallel I/O bounded routines for high-speed transfers.

---

## 📋 `copy` - Bulk File Transfer

Copies all files matching your global filters into a specified destination. If the directory does not exist, it creates it.

### Collision Management
If a file with the same name already exists in the destination, use the `--conflict` flag to determine behavior:
- `overwrite`: Replaces the destination file.
- `skip`: Ignores the file (default).
- `rename`: Appends an incremental number (e.g., `file_1.txt`).

### Examples
```bash
# Copy all markdown files into a backup folder, overwriting duplicates
fflow copy -e .md -d ./backup_docs --conflict overwrite

# Copy huge media files, auto-renaming if they collide
fflow copy --min-size 1gb -d ./large_media --conflict rename
```

### Flags
| Flag | Short | Description | Default |
| :--- | :---: | :--- | :--- |
| `--dest` | `-d` | **[Required]** Destination directory path. | - |
| `--conflict` | | Behavior on collision (`overwrite`, `skip`, `rename`). | `skip` |

---

## 🚚 `move` - Bulk File Relocation

Moves matched files from their current location to a new directory. This is highly useful for organizing messy directories or archiving old data.

*(Note: `move` performs a physical I/O copy-and-delete under the hood if transferring across different disk partitions).*

### Examples
```bash
# Move old logs to an archive directory
fflow move -e .log -d /var/archives/logs

# Move all empty files out of the workspace
fflow move --max-size 0b -d ./empty_files
```

### Flags
*(Same as `copy`)*
