# fflow Architecture

fflow is a high-performance, concurrent command-line tool designed for batch file management, filtering, statistical analysis, document generation, and complex workflow execution.

## Core Modules:
- **Fast Walk**: Zero-allocation directory traversal leveraging `fastwalk`.
- **Worker Pool**: Tunable multi-threaded task distribution via `ants`.
- **Counting Writer**: High-speed UTF-8 aware streaming metric counter.
- **DAG Execution**: Directed acyclic graph pipeline scheduler with condition guards.
