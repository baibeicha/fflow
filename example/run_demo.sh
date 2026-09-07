#!/usr/bin/env bash
set -e

echo "================================================================"
echo "                FFLOW FEATURE & SPEED SHOWCASE                  "
echo "================================================================"

# 1. Build fflow binary
echo -e "\n[1/5] Building fflow binary..."
go build -o fflow ./cmd/fflow
echo "[OK] Binary fflow compiled successfully."

# 2. Directory structure and info
echo -e "\n[2/5] Analyzing folder structure (fflow info)..."
./fflow info example/data

# 3. Fast metric calculation
echo -e "\n[3/5] Calculating file statistics (fflow stats)..."
./fflow stats example/data -r

# 4. Linear pipeline
echo -e "\n[4/5] Executing linear pipeline (filter -> backup -> rename -> merge -> zip)..."
time ./fflow flow example/data -r --file example/flow_linear.yaml
echo "[OK] Linear pipeline finished!"

# 5. Parallel DAG graph
echo -e "\n[5/5] Executing parallel DAG graph (branches -> bundle -> extract -> verify)..."
time ./fflow flow example/data -r --file example/flow_dag.yaml --verbose
echo "[OK] Parallel DAG finished!"

echo "================================================================"
echo "All demonstrations completed successfully! Check example/ folder."
echo "================================================================"
