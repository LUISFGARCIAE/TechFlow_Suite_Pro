package maintenance

import (
"fmt"
"os"
"os/exec"
"path/filepath"
"techflow/pkg/core"
)

func InvokeTempOptimizer() {
validKeys := []string{"1", "2", "3", "4", "5", "X"}

for {
core.ShowBanner()
fmt.Println("\n  \033[44;37m 🧹  OPTIMIZAR TEMP - LIMPIEZA SEGURA Y MEDIBLE \033[0m")
fmt.Println("  \033[36m═══════════════════════════════════════════════════════════════════════════\033[0m")
fmt.Println("  \033[36m[1] VISTA PREVIA (SIMULACIÓN)  \033[0m - Ver cuánto pesa cada categoría sin borrar")
fmt.Println("  \033[36m[2] TEMPORALES DE WINDOWS      \033[0m - Limpiar TEMP y Windows\\Temp + MB reales")
fmt.Println("  \033[36m[3] CACHÉ DE WINDOWS UPDATE    \033[0m - Vaciar SoftwareDistribution\\Download")
fmt.Println("  \033[36m[4] VACIAR PAPELERA RECICLAJE  \033[0m - Limpiar papelera en todas las unidades")
fmt.Println("  \033[36m[5] CACHÉ DE NAVEGADORES       \033[0m - Chrome, Edge y Brave (mantiene sesiones)")
fmt.Println("")
fmt.Println("  \033[90m---------------------------------------------------------------------------\033[0m")
fmt.Println("  \033[31m[X] VOLVER                     \033[0m - Regresar al Menú Principal")
fmt.Println("  \033[36m═══════════════════════════════════════════════════════════════════════════\033[0m")

opt := core.ReadMenuOption("\n  \033[32m> SELECCIONE:\033[0m", validKeys, "")
if opt == "" {
continue
}
if opt == "X" {
break
}

switch opt {
case "1":
fmt.Println("\n  \033[36m[*] Escaneando tamaño actual de archivos temporales (sin borrar)...\033[0m")
psPreview := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"function Get-DirMB($p) { if (Test-Path $p) { $b = (Get-ChildItem $p -Recurse -File -Force -ErrorAction SilentlyContinue | Measure-Object -Property Length -Sum).Sum; return [math]::Round(($b/1MB), 1) } else { return 0 } }; " +
"$tUser = Get-DirMB $env:TEMP; " +
"$tWin  = Get-DirMB 'C:\\Windows\\Temp'; " +
"$tWu   = Get-DirMB 'C:\\Windows\\SoftwareDistribution\\Download'; " +
"$tChr  = Get-DirMB (Join-Path $env:LOCALAPPDATA 'Google\\Chrome\\User Data\\Default\\Cache'); " +
"$tEdg  = Get-DirMB (Join-Path $env:LOCALAPPDATA 'Microsoft\\Edge\\User Data\\Default\\Cache'); " +
"$tBrv  = Get-DirMB (Join-Path $env:LOCALAPPDATA 'BraveSoftware\\Brave-Browser\\User Data\\Default\\Cache'); " +
"$tNav  = [math]::Round($tChr + $tEdg + $tBrv, 1); " +
"$tot   = [math]::Round($tUser + $tWin + $tWu + $tNav, 1); " +
"Write-Output \"  • %TEMP% (Usuario)       : $tUser MB\"; " +
"Write-Output \"  • C:\\Windows\\Temp       : $tWin MB\"; " +
"Write-Output \"  • Windows Update Cache   : $tWu MB\"; " +
"Write-Output \"  • Caché Navegadores      : $tNav MB (Chrome:$tChr | Edge:$tEdg | Brave:$tBrv)\"; " +
"Write-Output \"  -------------------------------------------------\"; " +
"Write-Output \"  TOTAL ESTIMADO RECUPERABLE: $tot MB ($([math]::Round($tot/1024, 2)) GB)\""
out, _ := core.RunPowerShellCmd(psPreview)
fmt.Println(out)
core.PauseEnter("")
case "2":
fmt.Println("\n  \033[33m[+] Limpiando TEMP y C:\\Windows\\Temp...\033[0m")
psTemp := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"function Get-DirBytes($p) { if (Test-Path $p) { return (Get-ChildItem $p -Recurse -File -Force -ErrorAction SilentlyContinue | Measure-Object -Property Length -Sum).Sum } else { return 0 } }; " +
"$before = (Get-DirBytes $env:TEMP) + (Get-DirBytes 'C:\\Windows\\Temp'); " +
"Get-ChildItem $env:TEMP -Force -ErrorAction SilentlyContinue | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue; " +
"Get-ChildItem 'C:\\Windows\\Temp' -Force -ErrorAction SilentlyContinue | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue; " +
"$after = (Get-DirBytes $env:TEMP) + (Get-DirBytes 'C:\\Windows\\Temp'); " +
"$freed = [math]::Max(0, [math]::Round(($before - $after) / 1MB, 1)); " +
"Write-Output \"  [✔] Limpieza completada. Espacio liberado: $freed MB ($([math]::Round($freed/1024, 2)) GB)\"; " +
"Write-Output \"  [i] Los archivos en uso por Windows se omitieron de forma segura.\""
out, _ := core.RunPowerShellCmd(psTemp)
fmt.Println(out)
core.PauseEnter("")
case "3":
confirm := core.ReadMenuOption("\n  ¿Detener servicios de Update temporalmente y vaciar caché? (S/N):", []string{"S", "N"}, "N")
if confirm == "S" {
fmt.Println("\n  \033[33m[+] Limpiando caché de Windows Update...\033[0m")
psWu := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"$p = 'C:\\Windows\\SoftwareDistribution\\Download'; " +
"$before = if (Test-Path $p) { (Get-ChildItem $p -Recurse -File -Force -ErrorAction SilentlyContinue | Measure-Object -Property Length -Sum).Sum } else { 0 }; " +
"Stop-Service wuauserv -Force -ErrorAction SilentlyContinue; Stop-Service bits -Force -ErrorAction SilentlyContinue; " +
"if (Test-Path $p) { Get-ChildItem $p -Force -ErrorAction SilentlyContinue | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue }; " +
"Start-Service bits -ErrorAction SilentlyContinue; Start-Service wuauserv -ErrorAction SilentlyContinue; " +
"$after = if (Test-Path $p) { (Get-ChildItem $p -Recurse -File -Force -ErrorAction SilentlyContinue | Measure-Object -Property Length -Sum).Sum } else { 0 }; " +
"$freed = [math]::Max(0, [math]::Round(($before - $after) / 1MB, 1)); " +
"Write-Output \"  [✔] Caché de Windows Update limpiada. Espacio liberado: $freed MB ($([math]::Round($freed/1024, 2)) GB)\""
out, _ := core.RunPowerShellCmd(psWu)
fmt.Println(out)
}
core.PauseEnter("")
case "4":
fmt.Println("\n  \033[33m[+] Vaciando Papelera de reciclaje...\033[0m")
_, _ = core.RunPowerShellCmd("Clear-RecycleBin -Force -ErrorAction SilentlyContinue")
fmt.Println("  \033[32m[✔] Papelera vaciada en todas las unidades disponibles.\033[0m")
core.PauseEnter("")
case "5":
fmt.Println("\n  \033[33m[+] Limpiando caché de navegadores (mantiene historial y sesiones)...\033[0m")
psNav := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"$paths = @(" +
"(Join-Path $env:LOCALAPPDATA 'Google\\Chrome\\User Data\\Default\\Cache')," +
"(Join-Path $env:LOCALAPPDATA 'Microsoft\\Edge\\User Data\\Default\\Cache')," +
"(Join-Path $env:LOCALAPPDATA 'BraveSoftware\\Brave-Browser\\User Data\\Default\\Cache')" +
"); " +
"$freedB = 0; " +
"foreach ($p in $paths) { if (Test-Path $p) { " +
"$b = (Get-ChildItem $p -Recurse -File -Force -ErrorAction SilentlyContinue | Measure-Object -Property Length -Sum).Sum; " +
"Get-ChildItem $p -Force -ErrorAction SilentlyContinue | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue; " +
"$a = (Get-ChildItem $p -Recurse -File -Force -ErrorAction SilentlyContinue | Measure-Object -Property Length -Sum).Sum; " +
"$freedB += [math]::Max(0, ($b - $a)) } }; " +
"$freedMB = [math]::Round($freedB / 1MB, 1); " +
"Write-Output \"  [✔] Caché de navegadores limpiada. Espacio liberado: $freedMB MB\""
out, _ := core.RunPowerShellCmd(psNav)
fmt.Println(out)
core.PauseEnter("")
}
}
}
func purgeDirectory(dirPath string) (int, int64) {
return cleanDirSafe(dirPath), 0
}

func cleanDirSafe(dirPath string) int {
entries, err := os.ReadDir(dirPath)
if err != nil {
return 0
}
deleted := 0
for _, entry := range entries {
fullPath := filepath.Join(dirPath, entry.Name())
if err := os.RemoveAll(fullPath); err == nil {
deleted++
}
}
return deleted
}

func runExpressClean() {
fmt.Println("\n  \033[36m[*] Ejecutando Limpieza Rápida de Temporales...\033[0m")
userTemp := os.TempDir()
winTemp := `C:\Windows\Temp`
prefetch := `C:\Windows\Prefetch`

c1 := cleanDirSafe(userTemp)
fmt.Printf("  \033[36m[USER TEMP]\033[0m     🧹 Elementos eliminados: \033[32m%d\033[0m (%s)\n", c1, userTemp)

c2 := cleanDirSafe(winTemp)
fmt.Printf("  \033[36m[WINDOWS TEMP]\033[0m  🧹 Elementos eliminados: \033[32m%d\033[0m (%s)\n", c2, winTemp)

c3 := cleanDirSafe(prefetch)
fmt.Printf("  \033[36m[PREFETCH]\033[0m      🧹 Elementos eliminados: \033[32m%d\033[0m (%s)\n", c3, prefetch)
}

func runWinUpdateClean() {
fmt.Println("\n  \033[36m[*] Purgando caché de Windows Update...\033[0m")
_ = exec.Command("net", "stop", "wuauserv").Run()
_ = exec.Command("net", "stop", "bits").Run()

wuDir := `C:\Windows\SoftwareDistribution\Download`
c := cleanDirSafe(wuDir)
fmt.Printf("  \033[36m[WIN UPDATE]\033[0m    🧹 Paquetes residuales eliminados: \033[32m%d\033[0m\n", c)

_ = exec.Command("net", "start", "wuauserv").Run()
_ = exec.Command("net", "start", "bits").Run()
}

func runThumbAndDNSClean() {
fmt.Println("\n  \033[36m[*] Limpiando caché de miniaturas y resolución DNS...\033[0m")
localAppData := os.Getenv("LOCALAPPDATA")
thumbDir := filepath.Join(localAppData, `Microsoft\Windows\Explorer`)

matches, _ := filepath.Glob(filepath.Join(thumbDir, "thumbcache_*.db"))
deleted := 0
for _, m := range matches {
if os.Remove(m) == nil {
deleted++
}
}
fmt.Printf("  \033[36m[THUMBNAILS]\033[0m    🧹 Archivos de caché visual purgados: \033[32m%d\033[0m\n", deleted)

_ = exec.Command("ipconfig", "/flushdns").Run()
fmt.Println("  \033[36m[DNS RESOLVER]\033[0m  🧹 Caché DNS vaciada correctamente")
}

func runRecycleAndDumpsClean() {
fmt.Println("\n  \033[36m[*] Vaciando Papelera y volcados de memoria...\033[0m")
_ = exec.Command("powershell", "-NoProfile", "-Command", "Clear-RecycleBin -Force -ErrorAction SilentlyContinue").Run()
fmt.Println("  \033[36m[PAPELERA]\033[0m      🧹 Papelera de reciclaje vaciada en todas las unidades")

cWer := cleanDirSafe(`C:\ProgramData\Microsoft\Windows\WER\ReportQueue`)
cDump := cleanDirSafe(`C:\Windows\Minidump`)
_ = os.Remove(`C:\Windows\MEMORY.DMP`)
fmt.Printf("  \033[36m[VOLCADOS/WER]\033[0m  🧹 Reportes y volcados eliminados: \033[32m%d\033[0m\n", cWer+cDump)
}
