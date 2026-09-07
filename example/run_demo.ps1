# ==============================================================================
# fflow: Feature & Performance Demonstration
# ==============================================================================
$ErrorActionPreference = "Stop"

Write-Host "================================================================" -ForegroundColor Cyan
Write-Host "                FFLOW FEATURE & SPEED SHOWCASE                  " -ForegroundColor Cyan
Write-Host "================================================================" -ForegroundColor Cyan

# 1. Build fflow binary
Write-Host "`n[1/5] Building fflow binary..." -ForegroundColor Yellow
$goBin = "D:\go\sdk\go1.26.2\bin\go.exe"
if (-not (Test-Path $goBin)) {
    $goBin = "go"
}
& $goBin build -o fflow.exe ./cmd/fflow
Write-Host "[OK] Binary fflow.exe compiled successfully." -ForegroundColor Green

# 2. Directory structure and info
Write-Host "`n[2/5] Analyzing folder structure (fflow info)..." -ForegroundColor Yellow
.\fflow.exe info example/data

# 3. Fast metric calculation
Write-Host "`n[3/5] Calculating file statistics (fflow stats)..." -ForegroundColor Yellow
.\fflow.exe stats example/data -r

# 4. Linear pipeline
Write-Host "`n[4/5] Executing linear pipeline (filter -> backup -> rename -> merge -> zip)..." -ForegroundColor Yellow
$sw1 = [System.Diagnostics.Stopwatch]::StartNew()
.\fflow.exe flow example/data -r --file example/flow_linear.yaml
$sw1.Stop()
Write-Host "[OK] Linear pipeline finished in $($sw1.ElapsedMilliseconds) ms!" -ForegroundColor Green

# 5. Parallel DAG graph
Write-Host "`n[5/5] Executing parallel DAG graph (branches -> bundle -> extract -> verify)..." -ForegroundColor Yellow
$sw2 = [System.Diagnostics.Stopwatch]::StartNew()
.\fflow.exe flow example/data -r --file example/flow_dag.yaml --verbose
$sw2.Stop()
Write-Host "[OK] Parallel DAG finished in $($sw2.ElapsedMilliseconds) ms!" -ForegroundColor Green

Write-Host "`n================================================================" -ForegroundColor Cyan
Write-Host "All demonstrations completed successfully! Check example/ folder." -ForegroundColor Cyan
Write-Host "================================================================" -ForegroundColor Cyan
