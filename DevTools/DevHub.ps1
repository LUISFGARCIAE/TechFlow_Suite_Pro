[Console]::OutputEncoding = [System.Text.Encoding]::UTF8

$devDir = $PSScriptRoot
$rootDir = (Resolve-Path "$devDir\..").Path

function Show-Header {
    Clear-Host
    Write-Host "╔══════════════════════════════════════════════════════════════════════╗" -ForegroundColor DarkCyan
    Write-Host "║           TECHFLOW SUITE PRO - CENTRO DE CONTROL DE AUTOR            ║" -ForegroundColor DarkCyan
    Write-Host "║              [ Capa de Gestion y Pipeline CI/CD Local Go ]           ║" -ForegroundColor DarkGray
    Write-Host "╚══════════════════════════════════════════════════════════════════════╝" -ForegroundColor DarkCyan
}

function Get-VersionInfo {
    $vFile = "$devDir\VERSION.json"
    $ver = "7.0.0"
    if (Test-Path $vFile) {
        try {
            $j = Get-Content $vFile -Raw | ConvertFrom-Json
            $ver = $j.version
        } catch {}
    }
    return $ver
}

function Build-Binary {
    param([string]$targetDir = $rootDir)
    Write-Host "`n[*] Compilando binario PE x64 optimizado (-s -w)..." -ForegroundColor Cyan
    Push-Location $rootDir
    $outFile = "$targetDir\TechFlow_Pro.exe"
    go build -ldflags="-s -w" -o $outFile ./cmd/techflow
    $success = ($LASTEXITCODE -eq 0)
    if ($success) {
        Unblock-File $outFile -ErrorAction SilentlyContinue
        Write-Host "[✔] Compilado exitosamente en: $outFile" -ForegroundColor Green
    } else {
        Write-Host "[✖] Error en la compilacion de Go." -ForegroundColor Red
    }
    Pop-Location
    return $success
}

function Create-ZipPackage {
    param([string]$ver)
    Write-Host "`n[*] Estructurando paquete portable para distribucion..." -ForegroundColor Cyan
    $distBase = "$rootDir\dist"
    $folderName = "TechFlow_Suite_Pro_v$ver`_Portable"
    $distDir = "$distBase\$folderName"
    $zipFile = "$distBase\$folderName.zip"

    if (Test-Path $distDir) { Remove-Item $distDir -Recurse -Force }
    New-Item -ItemType Directory -Path $distDir -Force | Out-Null

    $built = Build-Binary -targetDir $distDir
    if (-not $built) { return $null }

    Copy-Item "$distDir\TechFlow_Pro.exe" "$rootDir\TechFlow_Pro.exe" -Force

    $launcher = "$rootDir\Iniciar_TechFlow.bat"
    if (Test-Path $launcher) { Copy-Item $launcher -Destination $distDir -Force }
    Copy-Item "$rootDir\HISTORIAL_CAMBIOS.md" -Destination $distDir -ErrorAction SilentlyContinue
    Copy-Item "$rootDir\LEEME.txt" -Destination $distDir -ErrorAction SilentlyContinue

    Write-Host "[*] Comprimiendo ZIP de distribucion..." -ForegroundColor Cyan
    if (Test-Path $zipFile) { Remove-Item $zipFile -Force }
    Compress-Archive -Path "$distDir\*" -DestinationPath $zipFile -Force
    Write-Host "[✔] Paquete listo en: $zipFile" -ForegroundColor Green
    return $zipFile
}

while ($true) {
    Show-Header
    $currentVer = Get-VersionInfo

    Write-Host " 📁 Directorio Raiz : $rootDir" -ForegroundColor Gray
    Write-Host " 🏷️ Version Local   : v$currentVer" -ForegroundColor White
    Write-Host " ──────────────────────────────────────────────────────────────────────" -ForegroundColor DarkGray
    Write-Host "  📖 DOCUMENTACIÓN Y CONTEXTO IA:" -ForegroundColor Yellow
    Write-Host "    [1] Ver AI_PROMPT_MASTER.md       (Directivas maestras para IA)" -ForegroundColor White
    Write-Host "    [2] Ver VERSION.json              (Version y notas activas)" -ForegroundColor White
    Write-Host "    [3] Ver AI_CONTEXT_DUMP.txt       (Volcado tecnico generado)" -ForegroundColor White
    Write-Host ""
    Write-Host "  🛠️ AUDITORIA Y CALIDAD DE CODIGO:" -ForegroundColor Yellow
    Write-Host "    [4] Generar Contexto IA           (AI_SCANNER.ps1 -> Portapapeles)" -ForegroundColor White
    Write-Host "    [5] Comprobar Sintaxis / Vet Go   (go vet + validacion modulos)" -ForegroundColor White
    Write-Host "    [6] Subir Version Semantica       (BUMP_VERSION.ps1 / Versioning)" -ForegroundColor White
    Write-Host "    [7] Validar Desfase con GitHub    (Comparativa version remota)" -ForegroundColor White
    Write-Host "    [8] Inspeccionar Arbol Git        (git status -s)" -ForegroundColor White
    Write-Host ""
    Write-Host "  📦 PIPELINE DE DISTRIBUCION (AUTOMATIZADO):" -ForegroundColor Yellow
    Write-Host "    [C] Compilar TechFlow_Pro.exe     (go build -ldflags=""-s -w"")" -ForegroundColor Cyan
    Write-Host "    [P] Generar Paquete ZIP Portable  (dist/TechFlow_v$currentVer`_Portable.zip)" -ForegroundColor Cyan
    Write-Host "    [G] Sincronizar con Git / GitHub  (git add + commit + push)" -ForegroundColor Cyan
    $ghCheck = gh release view "v$ver" 2>&1
    if ($LASTEXITCODE -ne 0) {
        Write-Host " [!] El release v$ver no existe aún; creándolo automáticamente..." -ForegroundColor Yellow
        $sha256 = (Get-FileHash -Path "$zipPath" -Algorithm SHA256).Hash
        $baseNotes = if ($vData.changelog) { $vData.changelog } else { "Release automatizado de TechFlow Suite Pro v$ver (Go Edition)." }
        $notes = "$baseNotes`n`n---`n**Verificación de integridad (SHA256):**`n``$sha256``"
        Write-Host " [✔] SHA256 calculado: $sha256" -ForegroundColor Green
        gh release create "v$ver" "$zipPath" --title "TechFlow Suite Pro v$ver (Go Edition)" --notes "$notes"
    } else {
        gh release upload "v$ver" "$zipPath" --clobber
    }
    Write-Host "    [A] PIPELINE MAESTRO TODO-EN-UNO  (Audit + Build + Zip + Push + Release)" -ForegroundColor Green
    Write-Host ""
    Write-Host "  🚀 EJECUCION:" -ForegroundColor Yellow
    Write-Host "    [L] Lanzar TechFlow Suite Pro     (Probar binario local)" -ForegroundColor Green
    Write-Host "    [X] Salir" -ForegroundColor Gray
    Write-Host " ──────────────────────────────────────────────────────────────────────" -ForegroundColor DarkGray

    $opt = Read-Host " > Seleccione una opcion"
    switch ($opt.ToUpper()) {
        "1" {
            $f = "$devDir\AI_PROMPT_MASTER.md"
            if (Test-Path $f) {
                Clear-Host
                Write-Host "════════════════════ AI_PROMPT_MASTER.md ════════════════════`n" -ForegroundColor Green
                Get-Content $f
                Write-Host "`n═════════════════════════════════════════════════════════════" -ForegroundColor Green
            }
            pause
        }
        "2" {
            Clear-Host
            Write-Host "════════════════════════ VERSION.json ════════════════════════`n" -ForegroundColor Yellow
            $vFile = "$devDir\VERSION.json"
            if (Test-Path $vFile) { Get-Content $vFile }
            Write-Host "`n═════════════════════════════════════════════════════════════" -ForegroundColor Yellow
            pause
        }
        "3" {
            $dump = "$devDir\AI_CONTEXT_DUMP.txt"
            if (Test-Path $dump) {
                Clear-Host
                Get-Content $dump | more
            } else {
                Write-Host "`n[!] Ejecute la opcion [4] para generar el volcado primero." -ForegroundColor Yellow
                pause
            }
        }
        "4" {
            Clear-Host
            if (Test-Path "$devDir\AI_SCANNER.ps1") { & "$devDir\AI_SCANNER.ps1" }
            pause
        }
        "5" {
            Clear-Host
            Write-Host "════════════════════ AUDITORIA Y PRUEBAS GO ════════════════════`n" -ForegroundColor Cyan
            Push-Location $rootDir
            Write-Host "[*] Ejecutando go vet ./..." -ForegroundColor Cyan
            go vet ./...
            if ($LASTEXITCODE -eq 0) {
                Write-Host "[✔] Codigo analizado sin anomalias sintacticas." -ForegroundColor Green
            } else {
                Write-Host "[✖] go vet reporto advertencias." -ForegroundColor Red
            }
            if (Test-Path "$devDir\TEST_MODULES.ps1") { & "$devDir\TEST_MODULES.ps1" }
            Pop-Location
            pause
        }
        "6" {
            Clear-Host
            if (Test-Path "$devDir\BUMP_VERSION.ps1") { & "$devDir\BUMP_VERSION.ps1" }
            pause
        }
        "7" {
            Clear-Host
            try {
                $rem = Invoke-RestMethod -Uri "https://raw.githubusercontent.com/LUISFGARCIAE/TechFlow_Suite_Pro/main/VERSION.json" -UseBasicParsing -TimeoutSec 4
                Write-Host "  Local: v$currentVer | Remoto: v$($rem.version)" -ForegroundColor Cyan
                if ($currentVer -eq $rem.version) { Write-Host "`n[✔] Repositorio sincronizado." -ForegroundColor Green }
                else { Write-Host "`n[!] Desfase de versiones detectado." -ForegroundColor Yellow }
            } catch {
                Write-Host "  [!] Error al conectar con GitHub." -ForegroundColor Red
            }
            pause
        }
        "8" {
            Clear-Host
            Push-Location $rootDir; git status -s; Pop-Location
            pause
        }
        "C" {
            Clear-Host
            Write-Host "════════════════════ COMPILANDO EJECUTABLE GO ════════════════════" -ForegroundColor Cyan
            Build-Binary
            pause
        }
        "P" {
            Clear-Host
            Write-Host "════════════════════ GENERANDO PAQUETE PORTABLE ════════════════════" -ForegroundColor Cyan
            Create-ZipPackage -ver $currentVer
            pause
        }
        "G" {
            Clear-Host
            Write-Host "════════════════════ SINCRONIZACION RAPIDA GIT ════════════════════" -ForegroundColor Cyan
            $msg = Read-Host " Mensaje de commit (ENTER para default)"
            if ([string]::IsNullOrWhiteSpace($msg)) { $msg = "update: maintenance and optimizations v$currentVer" }
            Push-Location $rootDir
            git add .
            git commit -m $msg
            git push origin main
            Pop-Location
            Write-Host "`n[✔] Cambios subidos a GitHub." -ForegroundColor Green
            pause
        }
        "R" {
            Clear-Host
            Write-Host "════════════════════ PUBLICAR RELEASE EN GITHUB ════════════════════" -ForegroundColor Cyan
            $zipFile = "$rootDir\dist\TechFlow_Suite_Pro_v$currentVer`_Portable.zip"
            if (-not (Test-Path $zipFile)) {
                Write-Host "[!] No se encontro el paquete de la version activa. Generelo primero con [P]." -ForegroundColor Yellow
            } else {
                Push-Location $rootDir
                if (Get-Command gh -ErrorAction SilentlyContinue) {
    $ghCheck = gh release view "v$ver" 2>&1
    if ($LASTEXITCODE -ne 0) {
        Write-Host " [!] El release v$ver no existe aún; creándolo automáticamente..." -ForegroundColor Yellow
        $sha256 = (Get-FileHash -Path "$zipPath" -Algorithm SHA256).Hash
        $baseNotes = if ($vData.changelog) { $vData.changelog } else { "Release automatizado de TechFlow Suite Pro v$ver (Go Edition)." }
        $notes = "$baseNotes`n`n---`n**Verificación de integridad (SHA256):**`n``$sha256``"
        Write-Host " [✔] SHA256 calculado: $sha256" -ForegroundColor Green
        gh release create "v$ver" "$zipPath" --title "TechFlow Suite Pro v$ver (Go Edition)" --notes "$notes"
    } else {
        gh release upload "v$ver" "$zipPath" --clobber
    }
                    if ($LASTEXITCODE -eq 0) {
                        Write-Host "`n[✔] Release v$currentVer actualizada exitosamente en GitHub." -ForegroundColor Green
                    } else {
                        Write-Host "`n[!] No se pudo subir con gh CLI. Intenta crear la release primero con 'gh release create v$currentVer'." -ForegroundColor Yellow
                    }
                } else {
                    Write-Host "`n[!] GitHub CLI ('gh') no esta instalado o no se encuentra en el PATH." -ForegroundColor Yellow
                    Write-Host "    Puedes subir manualmente el archivo: $zipFile" -ForegroundColor Cyan
                }
                Pop-Location
            }
            pause
        }
        "A" {
            Clear-Host
            Write-Host "════════════════ PIPELINE MAESTRO TODO-EN-UNO ════════════════" -ForegroundColor Green
            Write-Host "[1/4] Validando sintaxis y modulos..." -ForegroundColor Cyan
            Push-Location $rootDir
            go vet ./...
            if ($LASTEXITCODE -ne 0) {
                Write-Host "[✖] Pipeline abortado por errores en go vet." -ForegroundColor Red
                Pop-Location
                pause
                continue
            }
            Pop-Location

            Write-Host "`n[2/4] Generando ejecutable y paquete portable v$currentVer..." -ForegroundColor Cyan
            $zip = Create-ZipPackage -ver $currentVer
            if (-not $zip) {
                Write-Host "[✖] Fallo la creacion del ZIP." -ForegroundColor Red
                pause
                continue
            }

            Write-Host "`n[3/4] Sincronizando con repositorio Git..." -ForegroundColor Cyan
            Push-Location $rootDir
            git add .
            git commit -m "release: automated build and package v$currentVer"
            git push origin main
            Pop-Location

            Write-Host "`n[4/4] Publicando en GitHub Releases..." -ForegroundColor Cyan
            if (Get-Command gh -ErrorAction SilentlyContinue) {
                Push-Location $rootDir
    $ghCheck = gh release view "v$ver" 2>&1
    if ($LASTEXITCODE -ne 0) {
        Write-Host " [!] El release v$ver no existe aún; creándolo automáticamente..." -ForegroundColor Yellow
        $sha256 = (Get-FileHash -Path "$zipPath" -Algorithm SHA256).Hash
        $baseNotes = if ($vData.changelog) { $vData.changelog } else { "Release automatizado de TechFlow Suite Pro v$ver (Go Edition)." }
        $notes = "$baseNotes`n`n---`n**Verificación de integridad (SHA256):**`n``$sha256``"
        Write-Host " [✔] SHA256 calculado: $sha256" -ForegroundColor Green
        gh release create "v$ver" "$zipPath" --title "TechFlow Suite Pro v$ver (Go Edition)" --notes "$notes"
    } else {
        gh release upload "v$ver" "$zipPath" --clobber
    }
                Pop-Location
            }

            Write-Host "`n[✔] Pipeline maestro completado exitosamente para la version v$currentVer." -ForegroundColor Green
            pause
        }
        "L" {
            if (Test-Path "$rootDir\TechFlow_Pro.exe") {
                Start-Process "$rootDir\TechFlow_Pro.exe"
            } else {
                Write-Host "`n[!] Compila primero la aplicacion con la opcion [C]." -ForegroundColor Yellow
                pause
            }
        }
        "X" { return }
    }
}