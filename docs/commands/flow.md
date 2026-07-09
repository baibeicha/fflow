# 🔄 Flow Command: DAG-based ETL Pipelines

The `flow` command in `fflow` is a high-performance orchestration engine designed to handle complex Directed Acyclic Graph (DAG) pipelines for file processing and ETL tasks.

Leveraging the highly optimized `ants` goroutine pool, the pipeline executes nodes concurrently while strictly respecting node dependencies (`depends_on`) and runtime conditions (`run_condition`). Network steps feature $O(1)$ memory footprint streaming, Exponential Backoff, and retries.

---

## 🚀 Execution Modes

`fflow flow` can be executed in two ways:
1. **YAML DAG Configurations**: For advanced ETL topologies. Supports remote fetching via HTTP/HTTPS.
2. **Inline Execution**: For rapid, linear, on-the-fly piping.

### YAML DAG Configuration Execution
```bash
# Execute local config
fflow flow -f ./etl-pipeline.yaml

# Execute remote config with custom headers for authentication
fflow flow -f https://internal.dev/configs/etl.yaml -H "Authorization: Bearer $TOKEN" --env
```

### Inline Linear Execution
Separate steps using semicolons `;`. The output of one step acts as the input to the next.
```bash
fflow flow -c "download --url 'https://data.com/dump.csv' -d ./tmp ; compress --format zst --level 9 --output dump.zst"
```

---

## 🏗️ DAG Architecture & YAML Schema

The pipeline configuration file maps out the exact execution behavior.

### High-Level Structure
```yaml
env:
  # Global variables injected into the execution context
  TARGET_DIR: "./processed"
  API_KEY: "secret"

nodes:
  # A node represents a single unit of execution in the DAG
  - id: step_extract
    depends_on: [] # Nodes that must complete before this runs
    run_condition: "always" # Conditions: "always", "success", "failure"
    steps:
      - action: extract
        args: ...
```

---

## 🛠️ Pipeline Steps Deep Dive

Each node consists of `steps`. A step performs a granular action on the `FlowContext`. Arguments are passed as a key-value mapping (`args`). Variable interpolation using `${VAR_NAME}` is fully supported.

### 1. `download` - Parallel Network Retrieval
Downloads assets utilizing robust concurrency, HTTP Range request support, and an $O(1)$ memory footprint per file.

```yaml
- action: download
  args:
    url: "https://api.example.com/data1.csv,https://api.example.com/data2.csv"
    dest: "./downloads"
    method: "GET"
    retries: "3"
    retry_delay: "2s"
    timeout: "60s"
    headers: "Authorization: Bearer ${API_KEY}"
```

### 2. `upload` - $O(1)$ Memory Streaming
Streams files out of the `FlowContext` to a remote endpoint without consuming excess RAM, critical for gigabyte-sized files.

```yaml
- action: upload
  args:
    url: "https://api.example.com/ingest"
    method: "PUT"
    retries: "5"
    retry_delay: "5s"
    timeout: "120s"
    headers: "X-Custom-Auth: ${API_KEY}"
```

### 3. `compress` - High-Performance Zstandard/Zip Archiving
Leverages `klauspost/compress` for insane throughput. Formats: `zst`, `zip`, `tar`, `tar.zst`.

When using `zst`, the `level` maps directly to Zstandard speeds:
- `1-3` or `fast`: `zstd.SpeedFastest`
- `4-6` or `default`: `zstd.SpeedDefault`
- `7-8`: `zstd.SpeedBetterCompression`
- `9` or `best`: `zstd.SpeedBestCompression`

```yaml
- action: compress
  args:
    format: "zst"
    level: "9"
    output: "${TARGET_DIR}/archive.zst"
```

### 4. `extract` - Archive Extraction
Extracts supported archives (`zip`, `tar`, `tar.zst`, `zst`) into the specified destination, passing the unarchived files to the next step.

```yaml
- action: extract
  args:
    dest: "./unpacked"
    conflict: "rename" # Options: "overwrite", "skip", "rename"
    recursive: "true"
    delete_source: "true" # Deletes the original archive upon success
```

### 5. `copy` & `move` - File Transfer
Moves or copies the context files using the optimized `ants` goroutine pool.

```yaml
- action: copy # or "move"
  args:
    dest: "${TARGET_DIR}/backup"
    conflict: "overwrite"
    create_dirs: "true"
```

### 6. `rename` & `ext` - String Manipulation
Bulk modification of file names and extensions.

```yaml
- action: rename
  args:
    prefix: "processed_"
    suffix: "_v1"
    search: "old_string"
    replace: "new_string"

- action: ext
  args:
    to: ".bak"
```

### 7. `delete`
Deletes files currently in the `FlowContext`.

```yaml
- action: delete
```

### 8. `cmd` - Shell Execution
Spawns shell commands against the files. Use `{}` as a placeholder for the file path.

```yaml
- action: cmd
  args:
    exec: "chmod +x {}"
```

### 9. `var` - Dynamic Variable Injection
Sets dynamic variables mid-pipeline.

```yaml
- action: var
  args:
    NEW_PREFIX: "final_"
```

---

## 🧬 Full DAG ETL Example

```yaml
env:
  INGEST_URL: "https://backend.internal/api/ingest"

nodes:
  - id: fetch_raw_data
    steps:
      - action: download
        args:
          url: "https://external.dev/dumps/db_dump.tar.zst"
          dest: "./raw"
          retries: "3"

  - id: extract_and_transform
    depends_on: ["fetch_raw_data"]
    steps:
      - action: extract
        args:
          dest: "./extracted"
          delete_source: "true"
      - action: rename
        args:
          prefix: "node_processed_"

  - id: compress_payload
    depends_on: ["extract_and_transform"]
    steps:
      - action: compress
        args:
          format: "zst"
          level: "best"
          output: "./out/payload.zst"

  - id: push_to_remote
    depends_on: ["compress_payload"]
    run_condition: "success"
    steps:
      - action: upload
        args:
          url: "${INGEST_URL}"
          method: "POST"
          retries: "5"
```
