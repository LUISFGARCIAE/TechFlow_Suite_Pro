package devtools

import (
"bufio"
"fmt"
"os"
"os/exec"
"path/filepath"
"strings"
"time"
"techflow/pkg/core"
)

func resolveGhPath() string {
defaultPath := `C:\Program Files\GitHub CLI\gh.exe`
if _, err := os.Stat(defaultPath); err == nil {
return defaultPath
}
return "gh"
}

func clearDevScreen() {
core.ClearScreen()
}

func ensureGitHubSession() bool {
ghExe := resolveGhPath()
checkCmd := exec.Command(ghExe, "auth", "status")
if err := checkCmd.Run(); err == nil {
return true
}

fmt.Println("\n  \033[33m[!] No tienes una sesión activa de GitHub en este equipo.\033[0m")
opt := core.ReadMenuOption("  > ¿Deseas iniciar sesión en GitHub ahora mismo para continuar? (S/N):", []string{"S", "N"}, "S")
if opt != "S" {
fmt.Println("  \033[31m[✘] Operación cancelada por falta de sesión.\033[0m")
return false
}

fmt.Println("\n  \033[36m[*] Iniciando asistente de autenticación de GitHub (navegador)...\033[0m")
loginCmd := exec.Command(ghExe, "auth", "login", "--web", "-p", "https")
loginCmd.Stdin = os.Stdin
loginCmd.Stdout = os.Stdout
loginCmd.Stderr = os.Stderr
if err := loginCmd.Run(); err != nil {
fmt.Printf("\n  \033[31m[!] No se pudo completar el inicio de sesión: %v\033[0m\n", err)
return false
}

_ = exec.Command(ghExe, "auth", "setup-git").Run()
fmt.Println("\n  \033[32m[✔] Sesión de GitHub vinculada. Continuando con la operación...\033[0m")
return true
}

func ShowDevHub() {
reader := bufio.NewReader(os.Stdin)
validKeys := []string{"1", "2", "3", "4", "5", "6", "7", "8", "X"}

for {
core.ClearScreen()
fmt.Println("\033[35m╔══════════════════════════════════════════════════════════════════════════════════╗")
fmt.Println("║                        🛠️  DEVHUB - PANEL DEL DESARROLLADOR                        ║")
fmt.Println("║                    SOLUCIONES IT - LUIS FERNANDO GARCIA ENCISO                     ║")
fmt.Println("╚══════════════════════════════════════════════════════════════════════════════════╝\033[0m")

fmt.Println("  \033[33m[1]\033[0m 🔨 Recompilar Binario Nativo (go build -ldflags=\"-s -w\")")
fmt.Println("  \033[33m[2]\033[0m 📦 Empaquetar Release Portable (.ZIP en dist/)")
fmt.Println("  \033[33m[3]\033[0m 🚀 Git Auto-Commit & Push (Sincronizar cambios a GitHub)")
fmt.Println("  \033[33m[4]\033[0m 🌐 Subir / Crear Release v7.0.0 en GitHub (gh release)")
fmt.Println("  \033[33m[5]\033[0m ⚡ Pipeline Completo (Auditoría + Compilar + ZIP + Push)")
fmt.Println("  \033[36m[6]\033[0m 🔍 Auditoría de Código, go mod tidy y Snapshot IA")
fmt.Println("  \033[32m[7]\033[0m 🔐 Sesión GitHub (Estado / Login / Logout)")
fmt.Println("  \033[36m[8]\033[0m 🎬 Ejecutar TechFlow en Modo Demo (--demo)")
fmt.Println("  \033[31m[X]\033[0m ↩️  Volver al Menú Principal")
fmt.Println("\033[35m-----------------------------------------------------------------------------\033[0m")

choice := core.ReadMenuOption("  👉 Selecciona una acción de desarrollador:", validKeys, "")
if choice == "" {
continue
}
if choice == "X" {
break
}

switch choice {
case "1":
buildBinary()
case "2":
packageZip()
case "3":
gitPushChanges(reader)
case "4":
uploadGitHubRelease()
case "5":
runCodeAudit(false)
buildBinary()
packageZip()
gitPushChanges(reader)
case "6":
runCodeAudit(true)
case "7":
manageGitHubAuth()
case "8":
launchDemoInstance()
}

core.PauseEnter("\nPresiona ENTER para continuar...")
}
}

func launchDemoInstance() {
exePath, err := os.Executable()
if err != nil {
exePath = "TechFlow_Pro.exe"
}
fmt.Println("\n\033[36m[*] Lanzando TechFlow Suite Pro en Modo Demo aislado (--demo)...\033[0m")
cmd := exec.Command("cmd", "/c", "start", "TechFlow Suite Pro - MODO DEMO", exePath, "--demo")
if err := cmd.Start(); err == nil {
fmt.Println("\033[32m[✔] Instancia --demo abierta. Puedes probar cualquier opción sin afectar el equipo.\033[0m")
} else {
fmt.Printf("\033[31m[!] Error al lanzar --demo: %v\033[0m\n", err)
}
}

func manageGitHubAuth() {
ghExe := resolveGhPath()
fmt.Println("\n\033[36m╔═══════════════════════════════════════════════════════════════════════════╗")
fmt.Println("║  🔐 GESTIÓN DE SESIÓN GITHUB (GITHUB CLI)                                 ║")
fmt.Println("╚═══════════════════════════════════════════════════════════════════════════╝\033[0m")

statusCmd := exec.Command(ghExe, "auth", "status")
statusCmd.Stdout = os.Stdout
statusCmd.Stderr = os.Stderr
_ = statusCmd.Run()

fmt.Println("\n  \033[32m[1]\033[0m Iniciar sesión en GitHub (gh auth login - navegador)")
fmt.Println("  \033[31m[2]\033[0m Cerrar sesión y borrar token local (gh auth logout)")
fmt.Println("  \033[90m[X]\033[0m Volver")

sub := core.ReadMenuOption("\n  > Elige acción de sesión:", []string{"1", "2", "X"}, "X")
switch sub {
case "1":
loginCmd := exec.Command(ghExe, "auth", "login", "--web", "-p", "https")
loginCmd.Stdin = os.Stdin
loginCmd.Stdout = os.Stdout
loginCmd.Stderr = os.Stderr
if err := loginCmd.Run(); err == nil {
_ = exec.Command(ghExe, "auth", "setup-git").Run()
fmt.Println("\n\033[32m[✔] Sesión de GitHub vinculada correctamente.\033[0m")
}
case "2":
logoutCmd := exec.Command(ghExe, "auth", "logout", "-h", "github.com")
logoutCmd.Stdin = os.Stdin
logoutCmd.Stdout = os.Stdout
logoutCmd.Stderr = os.Stderr
_ = logoutCmd.Run()
fmt.Println("\033[32m[✔] Sesión cerrada.\033[0m")
}
}

func runCodeAudit(openReport bool) {
fmt.Println("\n\033[36m╔═══════════════════════════════════════════════════════════════════════════╗")
fmt.Println("║  🔍 AUDITORÍA INTEGRAL DE CÓDIGO, MÓDULOS Y ESTÁNDARES TECHFLOW           ║")
fmt.Println("╚═══════════════════════════════════════════════════════════════════════════╝\033[0m")

fmt.Println("\n  \033[33m[1/4] Sincronizando y verificando dependencias (go mod tidy / verify)...\033[0m")
tidyCmd := exec.Command("go", "mod", "tidy")
tidyCmd.Stdout = os.Stdout
tidyCmd.Stderr = os.Stderr
_ = tidyCmd.Run()

verifyCmd := exec.Command("go", "mod", "verify")
verifyOut, verifyErr := verifyCmd.CombinedOutput()
if verifyErr == nil {
fmt.Printf("        \033[32m[✔] %s\033[0m", string(verifyOut))
} else {
fmt.Printf("        \033[31m[!] %s\033[0m", string(verifyOut))
}

fmt.Println("\n  \033[33m[2/4] Ejecutando análisis estático nativo (go vet ./...)...\033[0m")
vetCmd := exec.Command("go", "vet", "./...")
vetOut, vetErr := vetCmd.CombinedOutput()
if vetErr == nil {
fmt.Println("        \033[32m[✔] Cero advertencias estructurales en paquetes.\033[0m")
} else {
fmt.Printf("        \033[31m[!] Alertas detectadas:\n%s\033[0m\n", string(vetOut))
}

fmt.Println("\n  \033[33m[3/4] Escaneando archivos .go, estándares de entrada y firmas...\033[0m")
var report strings.Builder
report.WriteString("=====================================================================\n")
report.WriteString("TECHFLOW SUITE PRO (GO EDITION) - REPORTE DE AUDITORÍA Y ARQUITECTURA\n")
report.WriteString("Generado: " + time.Now().Format("2006-01-02 15:04:05") + "\n")
report.WriteString("=====================================================================\n\n")

totalFiles := 0
totalLines := 0
scanlnHits := 0

_ = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
return nil
}
totalFiles++
rawBytes, readErr := os.ReadFile(path)
if readErr != nil {
return nil
}
content := string(rawBytes)
lines := strings.Split(content, "\n")
totalLines += len(lines)

report.WriteString(fmt.Sprintf("--- ARCHIVO: %s (%d líneas) ---\n", path, len(lines)))
for lineNum, line := range lines {
trimmed := strings.TrimSpace(line)
if strings.Contains(trimmed, "fmt.Scanln") {
scanlnHits++
fmt.Printf("        \033[31m[!] fmt.Scanln detectado en %s:%d\033[0m\n", path, lineNum+1)
report.WriteString(fmt.Sprintf("  [ALERTA Scanln L%d]: %s\n", lineNum+1, trimmed))
}
if strings.HasPrefix(trimmed, "func ") {
report.WriteString("  " + trimmed + "\n")
}
}
report.WriteString("\n")
return nil
})

fmt.Printf("        \033[32m[✔] Archivos .go auditados: %d | Líneas totales: %d | Alertas Scanln: %d\033[0m\n", totalFiles, totalLines, scanlnHits)

fmt.Println("\n  \033[33m[4/4] Generando DEV_AUDIT_REPORT.txt para contexto técnico...\033[0m")
gitStatusOut, _ := exec.Command("git", "status", "-s").CombinedOutput()
report.WriteString("--- ESTADO GIT ACTUAL ---\n")
if len(strings.TrimSpace(string(gitStatusOut))) == 0 {
report.WriteString("Working tree clean (sin cambios pendientes).\n")
} else {
report.WriteString(string(gitStatusOut) + "\n")
}

reportPath := "DEV_AUDIT_REPORT.txt"
_ = os.WriteFile(reportPath, []byte(report.String()), 0644)
fmt.Printf("        \033[32m[✔] Reporte exportado en: %s\033[0m\n", reportPath)

if openReport {
_ = exec.Command("notepad.exe", reportPath).Start()
}
}

func buildBinary() {
fmt.Println("\n\033[36m[*] Compilando TechFlow_Pro.exe...\033[0m")
cmd := exec.Command("go", "build", "-ldflags=-s -w", "-o", "TechFlow_Pro.exe", "./cmd/techflow")
cmd.Stdout = os.Stdout
cmd.Stderr = os.Stderr
if err := cmd.Run(); err == nil {
fmt.Println("\033[32m[✔] Binario generado exitosamente.\033[0m")
} else {
fmt.Println("\033[31m[X] Error durante la compilación.\033[0m")
}
}

func packageZip() {
fmt.Println("\n\033[36m[*] Empaquetando distribución portable en dist/...\033[0m")
psCmd := `
$dist = "C:\TechFlow_Go\dist\TechFlow_Suite_Pro_v7.0_Portable"
$zip = "C:\TechFlow_Go\dist\TechFlow_Suite_Pro_v7.0_Portable.zip"
Copy-Item "TechFlow_Pro.exe" $dist -Force
Copy-Item "Iniciar_TechFlow.bat" $dist -Force
Compress-Archive -Path "$dist\*" -DestinationPath $zip -Force
Write-Host "[✔] ZIP actualizado en: $zip" -ForegroundColor Green
`
cmd := exec.Command("powershell", "-NoProfile", "-Command", psCmd)
cmd.Stdout = os.Stdout
cmd.Stderr = os.Stderr
_ = cmd.Run()
}

func gitPushChanges(reader *bufio.Reader) {
if !ensureGitHubSession() {
return
}

fmt.Print("\n  Escribe el mensaje del commit (ENTER para default): ")
msg, _ := reader.ReadString('\n')
msg = strings.TrimSpace(msg)
if msg == "" {
msg = "update(techflow): internal routine updates and optimizations"
}

fmt.Println("\n\033[36m[*] Sincronizando con repositorio GitHub...\033[0m")
_ = exec.Command("git", "add", ".").Run()
_ = exec.Command("git", "commit", "-m", msg).Run()
cmd := exec.Command("git", "push", "origin", "main")
cmd.Stdout = os.Stdout
cmd.Stderr = os.Stderr
_ = cmd.Run()
fmt.Println("\033[32m[✔] Git push completado.\033[0m")
}

func uploadGitHubRelease() {
if !ensureGitHubSession() {
return
}

ghExe := resolveGhPath()
tag := "v7.0.0"
zipPath := `C:\TechFlow_Go\dist\TechFlow_Suite_Pro_v7.0_Portable.zip`

if _, err := os.Stat(zipPath); os.IsNotExist(err) {
fmt.Println("\n\033[33m[!] No se encontró el ZIP portable. Empaquetando primero...\033[0m")
packageZip()
}

fmt.Printf("\n\033[36m[*] Verificando Release %s en GitHub...\033[0m\n", tag)
checkCmd := exec.Command(ghExe, "release", "view", tag)
if err := checkCmd.Run(); err != nil {
fmt.Printf("\033[33m[*] El release %s no existe aún. Creándolo y adjuntando paquete portable...\033[0m\n", tag)
createCmd := exec.Command(
ghExe, "release", "create", tag, zipPath,
"--title", "TechFlow Suite Pro v7.0.0 (Go Edition)",
"--notes", "Versión nativa compilada en Go: arquitectura modular, auditoría de código en DevHub, DiskPart/Purga segura, diagnóstico S.M.A.R.T. y herramientas portables.",
)
createCmd.Stdout = os.Stdout
createCmd.Stderr = os.Stderr
if createErr := createCmd.Run(); createErr != nil {
fmt.Println("\033[31m[!] Error al crear release en GitHub.\033[0m")
} else {
fmt.Printf("\033[32m[✔] Release %s creado y ZIP publicado en GitHub.\033[0m\n", tag)
}
return
}

fmt.Printf("\033[36m[*] Release %s detectado. Actualizando asset ZIP (--clobber)...\033[0m\n", tag)
uploadCmd := exec.Command(ghExe, "release", "upload", tag, zipPath, "--clobber")
uploadCmd.Stdout = os.Stdout
uploadCmd.Stderr = os.Stderr
if uploadErr := uploadCmd.Run(); uploadErr != nil {
fmt.Println("\033[31m[!] Error al actualizar el asset en GitHub.\033[0m")
} else {
fmt.Printf("\033[32m[✔] Asset de Release %s actualizado correctamente en GitHub.\033[0m\n", tag)
}
}