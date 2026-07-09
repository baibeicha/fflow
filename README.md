<p align="right">
  <strong>🇬🇧 English</strong> | <a href="README_RU.md">🇷🇺 Русская версия</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=for-the-badge&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" />
  <img src="https://img.shields.io/badge/CLI-Powered-blue?style=for-the-badge&logo=gnubash" />
  <img src="https://img.shields.io/badge/Languages-EN%20|%20RU-purple?style=for-the-badge" />
</p>

<h1 align="center">🌊 fflow</h1>
<p align="center">
  <b>The High-Performance DAG-based File Processing & ETL Pipeline Engine.</b><br>
  <i>Blazing fast parallel traversal, $O(1)$ memory streaming, and advanced remote automation.</i>
</p>

---

## 📖 Table of Contents
- [✨ Key Features & Architecture](#-key-features--architecture)
- [🚀 Installation](#-installation)
- [⚡ Quick Start](#-quick-start)
- [🌐 Global Filters & Flags](#-global-filters--flags)
- [🛠 Commands Overview](#-commands-overview)
- [🔄 Deep Dive: DAG Flow Pipelines](#-deep-dive-dag-flow-pipelines)
- [📄 Deep Dive: PDF Generation](#-deep-dive-pdf-generation)
- [🌍 Localization](#-localization)
- [📂 Documentation](#-documentation)

---

## ✨ Key Features & Architecture

The `fflow` engine has been entirely refactored to serve as a high-throughput, enterprise-grade file management and ETL system.

- **🚀 DAG Execution Engine**: Workloads are orchestrated as a Directed Acyclic Graph (DAG) for maximum concurrency. Node dependencies (`depends_on`) and conditional logic (`run_condition`) allow for highly complex pipelines.
- **⚡ ants Goroutine Pool**: Massive parallelization of I/O bounds utilizing the highly optimized `ants` goroutine pool, mitigating OS thread bloat.
- **📈 $O(1)$ Memory Streaming**: Network commands (`upload`, `download`) operate with an $O(1)$ memory footprint, guaranteeing stability when streaming multi-gigabyte or terabyte-scale datasets. Includes robust Exponential Backoff and retry mechanisms.
- **🗜️ klauspost/compress Integration**: Industry-leading compression utilizing the `klauspost/compress` library. Effortlessly leverages Zstandard (zst), natively mapping compression levels 1-9 directly into Zstandard profiles for optimal throughput-to-ratio performance.
- **📡 Remote Config Orchestration**: Fetch your YAML DAG definitions natively over the network (`http/https`) via custom request headers to automate remote ETL workloads seamlessly.
- **📄 Advanced PDF Generator**: Convert source code, markdown, CSV tables, and images into beautifully formatted PDFs, complete with localization presets.

---

## 🚀 Installation

### From Source
Requires **Go 1.26** or higher.

```bash
git clone https://github.com/baibeicha/fflow.git
cd fflow
go build -o fflow ./cmd/fflow
# Move to your PATH (Linux/macOS)
sudo mv fflow /usr/local/bin/ 
```

### Go Install
```bash
go install github.com/baibeicha/fflow/cmd/fflow@latest
```

---

## ⚡ Quick Start

**1. Analyze a directory and sort by size:**
```bash
fflow info ./my_project --sort-by size:desc
```

**2. Download remote artifacts and execute an inline flow pipeline:**
```bash
fflow flow -c "download --url 'https://example.com/data.csv' -d ./tmp ; compress --format zst --level 3 --output data.zst"
```

**3. Generate a PDF from your Go source code:**
```bash
fflow pdf -e .go --preset SourceCode --lang en -o codebase.pdf
```

**4. Execute a remote DAG configuration file:**
```bash
fflow flow -f https://my-internal-server.com/configs/etl-pipeline.yaml --header "Authorization: Bearer $TOKEN"
```

---

## 🌐 Global Filters & Flags

Almost all `fflow` commands support a powerful set of global filters to target exactly the files you need.

| Flag | Short | Description | Example |
| :--- | :---: | :--- | :--- |
| `--path` | `-p` | Target directories (comma-separated or multiple flags). | `-p ./src,./docs` |
| `--recursive` | `-r` | Traverse subdirectories. | `-r` |
| `--extensions` | `-e` | Filter by file extensions. | `-e .go,.md,.txt` |
| `--blacklist` | | Exclude specific files or directories. | `--blacklist node_modules,.git` |
| `--min-size` | | Minimum file size (supports `b, kb, mb, gb, tb, pb`). | `--min-size 1mb` |
| `--max-size` | | Maximum file size. | `--max-size 500kb` |
| `--sort-by` | | Sort results. Format: `field:order`. | `--sort-by size:desc,name:asc` |
| `--quiet` | `-q` | Suppress UI, progress bars, and colors. | `-q` |
| `--verbose` | `-v` | Enable verbose logging. | `-v` |

---

## 🛠 Commands Overview

| Command | Description | Documentation                                                  |
| :--- | :--- |:---------------------------------------------------------------|
| **`flow`** | Execute multi-step DAG ETL automation pipelines. | [docs/commands/flow.md](docs/commands/flow.md)                 |
| **`download`** | Fast parallel network file downloading with $O(1)$ memory. | [docs/commands/network.md](docs/commands/network.md)                 |
| **`upload`** | Stream files to a remote endpoint efficiently. | [docs/commands/network.md](docs/commands/network.md)                 |
| **`compress`** | Fast multithreaded zst, tar, zip archiving. | [docs/commands/compress-extract.md](docs/commands/compress-extract.md)                 |
| **`extract`** | Parallel fast decompression. | [docs/commands/compress-extract.md](docs/commands/compress-extract.md)                 |
| **`info`** | Analyze directories, calculate accumulated sizes, and list files. | [docs/commands/info.md](docs/commands/info.md)                 |
| **`stats`** | Count lines, words, and characters across multiple files. | [docs/commands/stats-merge.md](docs/commands/stats-merge.md)   |
| **`merge`** | Concatenate files with custom separators and headers. | [docs/commands/stats-merge.md](docs/commands/stats-merge.md)   |
| **`pdf`** | Generate highly customizable PDFs from code, text, and tables. | [docs/commands/pdf.md](docs/commands/pdf.md)                   |
| **`copy`** | Copy files to single or multiple destinations. | [docs/commands/copy-move.md](docs/commands/copy-move.md)       |
| **`move`** | Move files with collision resolution. | [docs/commands/copy-move.md](docs/commands/copy-move.md)       |
| **`delete`** | Safely delete files based on filters. | [docs/commands/delete.md](docs/commands/delete.md)             |
| **`rename`** | Bulk rename using search/replace, prefixes, and suffixes. | [docs/commands/rename-ext.md](docs/commands/rename-ext.md)     |
| **`ext`** | Change file extensions in bulk. | [docs/commands/rename-ext.md](docs/commands/rename-ext.md)     |
| **`zip`** | *(Legacy)* Single-threaded zip archive creation. Kept for backwards compatibility. Use `compress` instead. | [docs/commands/zip-cmd.md](docs/commands/zip-cmd.md)           |
| **`cmd`** | Execute shell commands on every matched file. | [docs/commands/zip-cmd.md](docs/commands/zip-cmd.md)           |
| **`locale`** | Switch UI language (`en` or `ru`). | [docs/commands/localization.md](docs/commands/localization.md) |

---

## 🔄 Deep Dive: DAG Flow Pipelines

The `flow` command orchestrates workflows as a Directed Acyclic Graph (DAG) for parallel, conditional node execution.

### 1. YAML DAG Configurations
Use a robust YAML configuration to handle deep ETL processes seamlessly. Run remotely or locally.

```yaml
env:
  ETL_ENDPOINT: "https://api.example.com/ingest"

nodes:
  - id: extract_logs
    steps:
      - action: extract
        args:
          dest: "./raw_logs"
          conflict: "rename"

  - id: compress_payloads
    depends_on: ["extract_logs"]
    steps:
      - action: compress
        args:
          format: "zst"
          level: "9" # Maps gracefully to zstd.SpeedBestCompression
          output: "./processed/data.zst"

  - id: upload_metrics
    depends_on: ["compress_payloads"]
    run_condition: "success"
    steps:
      - action: upload
        args:
          url: "${ETL_ENDPOINT}"
          method: "PUT"
          retries: "5"
```
Run this configuration with:
```bash
fflow flow -f ./pipeline.yaml
# Or via remote:
fflow flow -f https://internal.dev/pipeline.yaml -H "Auth: XYZ"
```

*(See [docs/commands/flow.md](docs/commands/flow.md) for deeper CLI, inline, and YAML specifics).*

---

## 📄 Deep Dive: PDF Generation

`fflow pdf` is a fully-fledged document generator applying professional typographic rules to source code, markdown, and CSV.

### 🎨 Built-in Presets
Use the `--preset` flag to instantly apply complex localized configurations.

| Preset Name | Key Characteristics |
| :--- | :--- |
| `AcademicReport` | 14pt Arial, 20mm margins, localized table/figure captions. |
| `ScientificArticle`| Strict VAK/RINC formatting, right-aligned captions, 12pt font. |
| `SourceCode` | 9pt Courier, gray backgrounds, minimal padding. |
| `Cheatsheet` | Maximum data density, 6pt font, highly constrained layouts. |

*(See [docs/commands/pdf.md](docs/commands/pdf.md) for 40+ granular PDF formatting flags).*

---

## 🌍 Localization

`fflow` ships with seamless i18n support. UI components, error streams, and PDF elements switch dynamically.

**Switch to Russian:**
```bash
fflow locale ru
```
**Switch to English:**
```bash
fflow locale en
```

---

## 📂 Documentation

Consult the `/docs` directory for exhaustive explanations of every component, flag, and architectural primitive.

- **[Flow DAG Automation Guide](docs/commands/flow.md)**
- **[Global Flags & Sorting](docs/global-flags.md)**
- **[PDF Generation Engine](docs/commands/pdf.md)**
- **[File IO Operations](docs/commands/copy-move.md)**
- **[Compression & Archiving](docs/commands/compress-extract.md)**
- **[Network Ops (Download/Upload)](docs/commands/network.md)**
- **[Legacy Archiving & System Commands](docs/commands/zip-cmd.md)**
- **[Text & Stats Compilation](docs/commands/stats-merge.md)**

---
<p align="center">
  <b>Engineered with ❤️ and Go.</b>
</p>
