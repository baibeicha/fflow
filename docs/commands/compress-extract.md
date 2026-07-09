# 🗜️ Compression & Extraction Engine

`fflow` brings high-performance `zst`, `tar`, and `zip` compression right to your terminal. Leveraging `klauspost/compress` and the `ants` goroutine pool, these commands execute incredibly fast by parallelizing workload distribution across your CPU cores.

---

## 🗜️ `compress` - High-Speed Archiving

Compresses filtered files into an archive. Unlike the legacy `zip` command, `compress` is multi-threaded and supports multiple formats.

### Usage
```bash
# Compress logs into a zst archive
fflow compress -e .log -o backup_logs.zst --format zst --level 9

# Compress huge datasets into a zip
fflow compress -e .csv -o datasets.zip --format zip --level default
```

### Flags
| Flag | Short | Description | Default |
| :--- | :---: | :--- | :--- |
| `--output` | `-o` | Output file path. | `archive.zip` |
| `--format` | | The compression format (`zst`, `zip`, `tar`, `tar.zst`). | `zip` |
| `--level` | | Compression level (`1-9`, `fast`, `default`, `best`). For `zst`, these map natively to Zstandard speeds. | `default` |

---

## 📦 `extract` - Parallel Decompression

Extracts supported archives back into the file system.

### Usage
```bash
# Extract an archive to a destination
fflow extract ./archive.zip -d ./unpacked

# Extract and handle collisions by overwriting
fflow extract ./data.tar.zst -d ./data --conflict overwrite
```

### Flags
| Flag | Short | Description | Default |
| :--- | :---: | :--- | :--- |
| `--dest` | `-d` | Destination directory. | `.` |
| `--conflict` | | Collision behavior (`overwrite`, `skip`, `rename`). | `rename` |
| `--recursive`| `-r` | Search inside directories for archives to extract. | `false` |
| `--delete-source` | | Delete the original archive after successful extraction. | `false` |
