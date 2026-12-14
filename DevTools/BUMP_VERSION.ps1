[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$base = "C:\TechFlow_Go"
$vFile = "$base\DevTools\VERSION.json"

if (-not (Test-Path $vFile)) {
    Write-Host "❌ No se encontró VERSION.json en DevTools" -ForegroundColor Red
    pause; exit
}

$data = Get-Content $vFile -Raw | ConvertFrom-Json
$partes = ($data.version -split '\.')
$major = if ($partes.Count -ge 1 -and $partes[0] -match '^\d+$') { [int]$partes[0] } else { 7 }
$minor = if ($partes.Count -ge 2 -and $partes[1] -match '^\d+$') { [int]$partes[1] } else { 0 }
$patch = if ($partes.Count -ge 3 -and $partes[2] -match '^\d+$') { [int]$partes[2] } else { 0 }

$oldVersionFull = "$major.$minor.$patch"
$oldMajorMinor  = "$major.$minor"

Clear-Host
Write-Host "╔══════════════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║       TECHFLOW SUITE PRO (GO) - GESTOR DE VERSIONES GLOBAL       ║" -ForegroundColor Cyan
Write-Host "╚══════════════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host "`n Versión actual: v$oldVersionFull (Visual: v$oldMajorMinor)" -ForegroundColor Yellow
Write-Host " ──────────────────────────────────────────────────────────────────" -ForegroundColor Gray
Write-Host " [1] Parche / Fix    (v$major.$minor.$($patch + 1))"
Write-Host " [2] Sub-versión     (v$major.$($minor + 1).0)"
Write-Host " [3] Versión Mayor   (v$($major + 1).0.0)"
Write-Host " [X] Cancelar"

$op = (Read-Host "`n > Seleccione incremento").Trim().ToUpper()
switch ($op) {
    "1" { $patch++ }
    "2" { $minor++; $patch = 0 }
    "3" { $major++; $minor = 0; $patch = 0 }
    default { exit }
}

$newVersionFull = "$major.$minor.$patch"
$newMajorMinor  = "$major.$minor"

Write-Host "`n Nueva versión: v$newVersionFull (Visual: v$newMajorMinor)" -ForegroundColor Green
$changelog = Read-Host " Ingresa el changelog/descripción del cambio"

$data.version = $newVersionFull
if ($changelog) { $data.changelog = $changelog }
$data | ConvertTo-Json -Depth 4 | Set-Content $vFile -Encoding UTF8
Write-Host " [✔] Actualizado: DevTools\VERSION.json" -ForegroundColor Green

# Actualizar pkg\core\startup.go y system.go
$startupPath = "$base\pkg\core\startup.go"
if (Test-Path $startupPath) {
    $raw = Get-Content $startupPath -Raw -Encoding UTF8
    $raw = $raw -replace 'const CurrentVersion = ".*?"', "const CurrentVersion = `"$newVersionFull`""
    Set-Content -Path $startupPath -Value $raw -Encoding UTF8
    Write-Host " [✔] pkg\core\startup.go sincronizado a v$newVersionFull" -ForegroundColor Green
}

$systemPath = "$base\pkg\core\system.go"
if (Test-Path $systemPath) {
    $raw = Get-Content $systemPath -Raw -Encoding UTF8
    $raw = $raw -replace 'GO EDITION v\d+\.\d+', "GO EDITION v$newMajorMinor"
    Set-Content -Path $systemPath -Value $raw -Encoding UTF8
    Write-Host " [✔] Banner ASCII en pkg\core\system.go actualizado a v$newMajorMinor" -ForegroundColor Green
}

$devhubPath = "$base\pkg\devtools\devhub.go"
if (Test-Path $devhubPath) {
    $raw = Get-Content $devhubPath -Raw -Encoding UTF8
    $raw = $raw -replace 'tag := "v\d+\.\d+\.\d+"', "tag := `"v$newVersionFull`""
    $raw = $raw -replace 'TechFlow Suite Pro v\d+\.\d+\.\d+ \(Go Edition\)', "TechFlow Suite Pro v$newVersionFull (Go Edition)"
    $raw = $raw -replace 'Subir / Crear Release v\d+\.\d+\.\d+ en GitHub', "Subir / Crear Release v$newVersionFull en GitHub"
    Set-Content -Path $devhubPath -Value $raw -Encoding UTF8 -NoNewline
    Write-Host " [✔] pkg\devtools\devhub.go sincronizado a v$newVersionFull" -ForegroundColor Green
}

Write-Host "`n✅ Versión v$newVersionFull actualizada correctamente." -ForegroundColor Green
pause
