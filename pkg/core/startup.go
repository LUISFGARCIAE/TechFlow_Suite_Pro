package core

import (
"context"
"fmt"
"os"
"os/exec"
"path/filepath"
"regexp"
"strconv"
"strings"
"time"
)

var wingetVerRegex = regexp.MustCompile(`v?(\d+)\.(\d+)(?:\.(\d+))?`)

// EnsureDefenderExclusion agrega la carpeta del ejecutable a exclusiones de Windows Defender
func EnsureDefenderExclusion() {
if !IsAdmin() {
return
}
exePath, err := os.Executable()
if err != nil {
return
}
realExe, err := filepath.EvalSymlinks(exePath)
if err != nil {
realExe = exePath
}
exeDir := filepath.Dir(realExe)
psCmd := "Add-MpPreference -ExclusionPath '" + exeDir + "' -ErrorAction SilentlyContinue; " +
"Add-MpPreference -ExclusionProcess '" + filepath.Base(realExe) + "' -ErrorAction SilentlyContinue"
_, _ = RunPowerShellCmd(psCmd)
}

func checkWingetVersion() (string, bool) {
ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
defer cancel()

out, err := exec.CommandContext(ctx, "winget", "--version").Output()
if err != nil {
return "", false
}

verStr := strings.TrimSpace(string(out))
m := wingetVerRegex.FindStringSubmatch(verStr)
if len(m) < 3 {
return verStr, false
}

major, _ := strconv.Atoi(m[1])
minor, _ := strconv.Atoi(m[2])
// Consideramos desactualizado si es menor a v1.8
outdated := (major < 1) || (major == 1 && minor < 8)
return verStr, outdated
}

func updateWingetSourcesSilent() bool {
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
defer cancel()

cmd := exec.CommandContext(ctx, "winget", "source", "update")
return cmd.Run() == nil
}

// EnsureCoreDependencies verifica Winget (versión + fuentes), Chocolatey y PSWindowsUpdate al iniciar
func EnsureCoreDependencies() {
ShowBanner()
fmt.Println("\n  \033[36m╔════════════════════════════════════════════════════════════╗\033[0m")
fmt.Println("  \033[36m║\033[0m  🔍 \033[1mVERIFICACIÓN DE COMPONENTES ESENCIALES\033[0m                 \033[36m║\033[0m")
fmt.Println("  \033[36m╚════════════════════════════════════════════════════════════╝\033[0m")

hasWinget := false
wingetOutdated := false
if _, err := exec.LookPath("winget"); err == nil {
hasWinget = true
ver, outdated := checkWingetVersion()
wingetOutdated = outdated

if outdated {
fmt.Printf("  \033[33m[!]\033[0m Winget          : %s (desactualizado)\n", ver)
} else if ver != "" {
fmt.Printf("  \033[32m[✔]\033[0m Winget          : Disponible (%s)\n", ver)
} else {
fmt.Println("  \033[32m[✔]\033[0m Winget          : Disponible")
}

if updateWingetSourcesSilent() {
fmt.Println("  \033[32m[✔]\033[0m Fuentes Winget  : Actualizadas")
} else {
fmt.Println("  \033[90m[i]\033[0m Fuentes Winget  : Sin cambios / sin conexión rápida")
}
} else {
fmt.Println("  \033[33m[!]\033[0m Winget          : No detectado o desactualizado")
}

hasChoco := false
if _, err := exec.LookPath("choco"); err == nil {
hasChoco = true
fmt.Println("  \033[32m[✔]\033[0m Chocolatey      : Disponible")
} else {
fmt.Println("  \033[33m[!]\033[0m Chocolatey      : No instalado")
}

hasPSWU := false
outWU, _ := RunPowerShellCmd("if (Get-Module -ListAvailable -Name PSWindowsUpdate) { 'OK' } else { 'NO' }")
if strings.TrimSpace(outWU) == "OK" {
hasPSWU = true
fmt.Println("  \033[32m[✔]\033[0m PSWindowsUpdate : Disponible (respaldo drivers)")
} else {
fmt.Println("  \033[90m[i]\033[0m PSWindowsUpdate : No instalado (opcional, motor COM activo)")
}

hasYtDlp := false
if _, err := exec.LookPath("yt-dlp"); err == nil {
hasYtDlp = true
fmt.Println("  \033[32m[✔]\033[0m yt-dlp          : Disponible (descargas)")
} else {
fmt.Println("  \033[90m[i]\033[0m yt-dlp          : No en PATH (se descarga al usar Centro de Descargas)")
}

hasFFmpeg := false
if _, err := exec.LookPath("ffmpeg"); err == nil {
hasFFmpeg = true
fmt.Println("  \033[32m[✔]\033[0m FFmpeg          : Disponible (audio/video)")
} else {
fmt.Println("  \033[90m[i]\033[0m FFmpeg          : No en PATH (opcional para conversión)")
}

// Si todo está listo y actualizado, continúa directo al menú
if hasWinget && !wingetOutdated && hasChoco && hasYtDlp && hasFFmpeg {
return
}

if !IsAdmin() {
fmt.Println("  \033[90m[i] Ejecuta como Administrador para instalar o reparar componentes.\033[0m")
return
}

if !hasWinget || wingetOutdated {
if ReadMenuOption("\n  ¿Intentar instalar/actualizar Winget ahora? (S/N):", []string{"S", "N"}, "N") == "S" {
fmt.Println("  \033[36m[*] Actualizando cliente Winget...\033[0m")
_, _ = RunPowerShellCmd("if (Get-Command Repair-WinGetPackageManager -ErrorAction SilentlyContinue) { Repair-WinGetPackageManager -AllUsers -Force -Latest } else { Start-Process 'ms-windows-store://pdp/?ProductId=9NBLGGH4NNS1' }")
}
}

if !hasChoco {
if ReadMenuOption("\n  ¿Instalar Chocolatey ahora como respaldo de paquetes? (S/N):", []string{"S", "N"}, "N") == "S" {
fmt.Println("  \033[36m[*] Instalando Chocolatey...\033[0m")
_, err := RunPowerShellCmd("Set-ExecutionPolicy Bypass -Scope Process -Force; [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor 3072; iex ((New-Object System.Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1'))")
if err != nil {
fmt.Printf("  \033[31m[!] Error instalando Chocolatey: %v\033[0m\n", err)
} else {
fmt.Println("  \033[32m[✔] Chocolatey instalado correctamente.\033[0m")
}
}
}

if !hasPSWU {
if ReadMenuOption("\n  ¿Instalar módulo PSWindowsUpdate (respaldo de drivers)? (S/N):", []string{"S", "N"}, "N") == "S" {
fmt.Println("  \033[36m[*] Instalando PSWindowsUpdate...\033[0m")
_, err := RunPowerShellCmd("Install-PackageProvider -Name NuGet -MinimumVersion 2.8.5.201 -Force -ErrorAction SilentlyContinue; Install-Module -Name PSWindowsUpdate -Force -Confirm:$false -Scope AllUsers")
if err != nil {
fmt.Printf("  \033[31m[!] Error instalando PSWindowsUpdate: %v\033[0m\n", err)
} else {
fmt.Println("  \033[32m[✔] PSWindowsUpdate instalado correctamente.\033[0m")
}
}
}
if hasWinget && (!hasYtDlp || !hasFFmpeg) {
if ReadMenuOption("\n  ¿Instalar yt-dlp / FFmpeg faltantes con Winget? (S/N):", []string{"S", "N"}, "N") == "S" {
if !hasYtDlp {
fmt.Println("  \033[36m[*] Instalando yt-dlp...\033[0m")
cmd := exec.Command("winget", "install", "--id", "yt-dlp.yt-dlp", "--exact", "--accept-package-agreements", "--accept-source-agreements", "--silent")
if err := cmd.Run(); err != nil {
fmt.Printf("  \033[31m[!] Error instalando yt-dlp: %v\033[0m\n", err)
} else {
fmt.Println("  \033[32m[✔] yt-dlp instalado correctamente.\033[0m")
}
}
if !hasFFmpeg {
fmt.Println("  \033[36m[*] Instalando FFmpeg...\033[0m")
cmd := exec.Command("winget", "install", "--id", "Gyan.FFmpeg", "--exact", "--accept-package-agreements", "--accept-source-agreements", "--silent")
if err := cmd.Run(); err != nil {
fmt.Printf("  \033[31m[!] Error instalando FFmpeg: %v\033[0m\n", err)
} else {
fmt.Println("  \033[32m[✔] FFmpeg instalado correctamente.\033[0m")
}
}
}
}
}

// RunStartupSequence orquesta la inicialización sin disparar subventanas que roben foco
func RunStartupSequence() bool {
EnableVirtualTerminal()
CleanOldBinary()
ForceForegroundWindow()
EnsureDefenderExclusion()
EnsureCoreDependencies()
fmt.Println("\n  \033[36m[*] Comprobando versión más reciente en GitHub...\033[0m")
CheckForUpdates()
return IsAdmin()
}

// CheckStartup mantiene compatibilidad
func CheckStartup() bool {
return RunStartupSequence()
}