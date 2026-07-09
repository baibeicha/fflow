# 🌐 Network Operations: Download & Upload

`fflow` features robust network primitives designed to handle large file transfers efficiently. With built-in retry mechanisms, custom headers, and $O(1)$ memory footprint streaming, these commands are perfect for high-reliability ETL pipelines.

---

## ⬇️ `download` - Network Retrieval

Downloads assets utilizing robust concurrency, HTTP Range request support, and an $O(1)$ memory footprint per file. It natively integrates with the `ants` pool for parallel fetching.

### Usage
```bash
# Download a single file
fflow download "https://example.com/data.csv" -d ./downloads

# Download with custom headers and retries
fflow download "https://api.internal/auth/dump.tar.zst" -d ./raw_data -H "Authorization: Bearer XYZ" --retries 5
```

### Flags
| Flag | Short | Description | Default |
| :--- | :---: | :--- | :--- |
| `--dest` | `-d` | Destination directory. | `.` |
| `--method` | `-m` | HTTP Method. | `GET` |
| `--retries` | | Number of retry attempts. | `3` |
| `--retry-delay` | | Delay between retries (e.g. `2s`). | `2s` |
| `--timeout` | | Network timeout duration (e.g. `30s`). | `30s` |
| `--header` | `-H` | Custom headers (`Key: Value`). Can be specified multiple times. | - |

---

## ⬆️ `upload` - $O(1)$ Memory Streaming

Streams files to a remote endpoint without consuming excess RAM. This ensures that uploading multi-gigabyte files doesn't crash the system due to Out-Of-Memory (OOM) errors.

### Usage
```bash
# Upload all csv files in a directory to a base URL
fflow upload "https://api.example.com/ingest" ./data/*.csv -m PUT

# Upload with custom timeout and retries
fflow upload "https://internal.app/upload" ./payloads -m POST --timeout 120s --retries 5
```

### Flags
| Flag | Short | Description | Default |
| :--- | :---: | :--- | :--- |
| `--method` | `-m` | HTTP Method. | `PUT` |
| `--retries` | | Number of retry attempts. | `3` |
| `--retry-delay` | | Delay between retries (e.g. `2s`). | `2s` |
| `--timeout` | | Network timeout duration (e.g. `30s`). | `30s` |
| `--header` | `-H` | Custom headers (`Key: Value`). Can be specified multiple times. | - |
