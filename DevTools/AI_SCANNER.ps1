[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$targetPath = "C:\TechFlow_Go"
$outputDump = "$targetPath\DevTools\AI_CONTEXT_DUMP.txt"

Clear-Host
Write-Host "╔══════════════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║        TECHFLOW AI SCANNER (GO EDITION) - GENERADOR CONTEXTO     ║" -ForegroundColor Cyan
Write-Host "╚══════════════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host "`n[*] Escaneando estructura Go en: $targetPath..." -ForegroundColor Yellow

$sb = [System.Text.StringBuilder]::new()
$null = $sb.AppendLine("=================================================================")
$null = $sb.AppendLine("TECHFLOW SUITE PRO v7.0 (GO EDITION) - COMPREHENSIVE CONTEXT")
$null = $sb.AppendLine("FECHA DE CAPTURA : $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')")
$null = $sb.AppendLine("RUTA RAIZ        : $targetPath")
$null = $sb.AppendLine("=================================================================`n")

# A. Inventario de Archivos y Hashes SHA256
$null = $sb.AppendLine("--- INVENTARIO DE ARCHIVOS Y HASHES ---")
$files = Get-ChildItem -Path $targetPath -Recurse -File | Where-Object { 
    $_.FullName -notmatch "DevTools\\AI_CONTEXT_DUMP" -and $_.FullName -notmatch "\\\.git\\" -and $_.FullName -notmatch "\\dist\\"
}
foreach ($f in $files) {
    $relPath = $f.FullName.Replace($targetPath, "").TrimStart("\")
    $hash = (Get-FileHash $f.FullName -Algorithm SHA256).Hash
    $lines = (Get-Content $f.FullName -ErrorAction SilentlyContinue | Measure-Object -Line).Lines
    $null = $sb.AppendLine(("[{0,-40}] | {1,5} Líneas | SHA256: {2}" -f $relPath, $lines, $hash))
}
$null = $sb.AppendLine("")

# B. Mapa de Funciones Go
$null = $sb.AppendLine("--- MAPA DE FUNCIONES GO POR PAQUETE ---")
$goFiles = Get-ChildItem -Path $targetPath -Recurse -Filter "*.go" | Where-Object { $_.FullName -notmatch "\\dist\\" }
foreach ($g in $goFiles) {
    $rel = $g.FullName.Replace($targetPath, "").TrimStart("\")
    $null = $sb.AppendLine("[$rel]")
    $content = Get-Content $g.FullName
    $funcs = $content | Where-Object { $_ -match '^\s*func\s+([A-Za-z0-9_]+)\s*\(' }
    if ($funcs) {
        foreach ($fn in $funcs) {
            $fnName = ($fn -replace '^\s*func\s+', '') -replace '\(.*', ''
            $null = $sb.AppendLine("  ├─ Func: $fnName")
        }
    } else {
        $null = $sb.AppendLine("  └─ (Sin declaraciones públicas)")
    }
    $null = $sb.AppendLine("")
}

# C. Integrar Prompt Master
$promptPath = "$targetPath\DevTools\AI_PROMPT_MASTER.md"
if (Test-Path $promptPath) {
    $null = $sb.AppendLine("--- DIRECTIVAS DEL PROYECTO (AI_PROMPT_MASTER.md) ---")
    $null = $sb.AppendLine((Get-Content $promptPath -Raw))
    $null = $sb.AppendLine("")
}

# D. Guardar y Portapapeles
$finalText = $sb.ToString()
Set-Content -Path $outputDump -Value $finalText -Encoding UTF8

try {
    Set-Clipboard -Value $finalText
    $clipOk = $true
} catch {
    $clipOk = $false
}

Write-Host "✅ Escaneo finalizado con éxito." -ForegroundColor Green
Write-Host "📁 Archivo generado: $outputDump" -ForegroundColor White
if ($clipOk) {
    Write-Host "📋 ¡TODO EL CONTEXTO FUE COPIADO AL PORTAPAPELES!" -ForegroundColor Yellow
}
Write-Host ""
