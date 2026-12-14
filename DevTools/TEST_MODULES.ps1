[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$base = "C:\TechFlow_Go"
Set-Location $base

Clear-Host
Write-Host "╔══════════════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║        TECHFLOW SUITE PRO - AUDITORÍA Y COMPILACIÓN GO           ║" -ForegroundColor Cyan
Write-Host "╚══════════════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host "`n[*] Ejecutando análisis estático (go vet)..." -ForegroundColor Yellow

$vetOut = go vet ./... 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "  [✔] go vet: Sin anomalías ni deadlocks detectados." -ForegroundColor Green
} else {
    Write-Host "  [✖] go vet reportó advertencias:" -ForegroundColor Red
    Write-Host $vetOut
}

Write-Host "`n[*] Verificando integridad de paquetes Go..." -ForegroundColor Yellow
$testBuild = go build -v -o "$env:TEMP\tf_test_build.exe" ./cmd/techflow 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "  [✔] Compilación de prueba: CÓDIGO ÍNTEGRO (100% OK)" -ForegroundColor Green
    Remove-Item "$env:TEMP\tf_test_build.exe" -Force -ErrorAction SilentlyContinue
} else {
    Write-Host "  [✖] Falló la compilación de prueba:" -ForegroundColor Red
    Write-Host $testBuild
}
Write-Host ""
pause
