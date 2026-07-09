# 🏷️ String Manipulation: Rename & Ext

Quickly apply bulk modifications to filenames and extensions across thousands of files.

---

## ✏️ `rename` - Bulk Renaming

Applies string transformations to filenames (excluding the extension). Transformations happen in this strict order:
1. Search & Replace
2. Prefix insertion
3. Suffix insertion

### Usage
```bash
# Replace "old" with "new" in all filenames
fflow rename --search "old" --replace "new"

# Add a backup prefix to all configs
fflow rename -e .yaml --prefix "backup_2024_"
```

### Flags
| Flag | Description | Default |
| :--- | :--- | :--- |
| `--search` | Substring to look for in the filename. | - |
| `--replace` | String to replace the search term with. | - |
| `--prefix` | String prepended to the start of the filename. | - |
| `--suffix` | String appended to the end of the filename. | - |

---

## 🔄 `ext` - Extension Swapper

Changes file extensions in bulk.

### Usage
```bash
# Change all .jpeg files to .jpg
fflow ext -e .jpeg --to .jpg

# Convert .txt to .md
fflow ext -e .txt --to .md
```

### Flags
| Flag | Description | Default |
| :--- | :--- | :--- |
| `--to` | **[Required]** The new extension (with or without the leading dot). | - |
