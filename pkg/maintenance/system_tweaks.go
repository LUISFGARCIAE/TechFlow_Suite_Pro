package maintenance

import (
	"time"
	"strings"
	"path/filepath"
	"os/exec"
	"os"
	"bytes"
"fmt"
"techflow/pkg/core"
)

func runDefenderPSWithBar(stageLabel string, psScript string) (string, time.Duration, error) {
startTime := time.Now()
cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", psScript)
var outBuf bytes.Buffer
cmd.Stdout = &outBuf
cmd.Stderr = &outBuf

done := make(chan error, 1)
go func() {
done <- cmd.Run()
}()

frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
pct := 5
tick := 0
ticker := time.NewTicker(160 * time.Millisecond)
defer ticker.Stop()

for {
select {
case err := <-done:
elapsed := time.Since(startTime).Round(time.Second)
fullBar := strings.Repeat("█", 20)
statusIcon := "\033[32m✔\033[0m"
if err != nil {
statusIcon = "\033[33m!\033[0m"
}
fmt.Printf("\r  %s [\033[34mDefender\033[0m] %-26s [\033[32m%s\033[0m] 100%%\r\033[K\n", statusIcon, "Proceso finalizado", fullBar)
return outBuf.String(), elapsed, err
case <-ticker.C:
if pct < 92 {
if pct < 45 {
pct += 3
} else if pct < 75 {
pct += 2
} else {
pct++
}
}
filled := pct / 5
if filled > 20 {
filled = 20
}
bar := strings.Repeat("█", filled) + strings.Repeat("░", 20-filled)
fmt.Printf("\r  \033[36m%s\033[0m [\033[34mDefender\033[0m] %-26s [\033[32m%s\033[0m] %3d%%",
frames[tick%len(frames)], stageLabel, bar, pct)
tick++
}
}
}

func printDefenderSummary(title string, elapsed time.Duration, ok bool, extraLine string) {
borderColor := "32"
icon := "✅"
if !ok {
borderColor = "33"
icon = "⚠"
}
fmt.Printf("\n  \033[%sm╔════════════════════════════════════════════════════════════╗\033[0m\n", borderColor)
fmt.Printf("  \033[%sm║\033[0m  %s \033[1m%-52s\033[0m \033[%sm║\033[0m\n", borderColor, icon, title, borderColor)
fmt.Printf("  \033[%sm╠════════════════════════════════════════════════════════════╣\033[0m\n", borderColor)
fmt.Printf("  \033[%sm║\033[0m  ⏱  Tiempo   : \033[36m%-41s\033[0m \033[%sm║\033[0m\n", borderColor, elapsed.String(), borderColor)
if extraLine != "" {
fmt.Printf("  \033[%sm║\033[0m  📋 Detalle  : %-41s \033[%sm║\033[0m\n", borderColor, extraLine, borderColor)
}
fmt.Printf("  \033[%sm╚════════════════════════════════════════════════════════════╝\033[0m\n", borderColor)
}

func manageDefenderExclusions() {
exePath, err := os.Executable()
exeDir := ""
exeName := "TechFlow_Pro.exe"
if err == nil {
if realExe, errSym := filepath.EvalSymlinks(exePath); errSym == nil {
exePath = realExe
}
exeDir = filepath.Dir(exePath)
exeName = filepath.Base(exePath)
}

for {
fmt.Print("\033[H\033[2J")
		core.ShowBanner()
		fmt.Println("  \033[36m╔════════════════════════════════════════════════════════════╗\033[0m")
fmt.Println("  \033[36m║\033[0m  🧩 \033[1mGESTIÓN DE EXCLUSIONES (WINDOWS DEFENDER)\033[0m             \033[36m║\033[0m")
fmt.Println("  \033[36m╚════════════════════════════════════════════════════════════╝\033[0m")
fmt.Println("  \033[32m[1]\033[0m LISTAR EXCLUSIONES ACTUALES (auditoría)")
fmt.Println("  \033[36m[2]\033[0m AGREGAR EXCLUSIÓN DE TECHFLOW (carpeta + proceso)")
fmt.Println("  \033[33m[3]\033[0m QUITAR EXCLUSIÓN DE TECHFLOW")
fmt.Println("  \033[90m[X]\033[0m VOLVER")

op := core.ReadMenuOption("\n > SELECCIONE:", []string{"1", "2", "3", "X"}, "X")
switch op {
case "X":
return
case "1":
fmt.Println("\n  \033[36m[*] Consultando exclusiones configuradas en Defender...\033[0m")
out, _ := core.RunPowerShellCmd("$p = Get-MpPreference; '--- RUTAS ---'; if ($p.ExclusionPath) { $p.ExclusionPath } else { '(ninguna)' }; ''; '--- PROCESOS ---'; if ($p.ExclusionProcess) { $p.ExclusionProcess } else { '(ninguno)' }; ''; '--- EXTENSIONES ---'; if ($p.ExclusionExtension) { $p.ExclusionExtension } else { '(ninguna)' }")
fmt.Println(out)
core.PauseEnter("")
case "2":
if !core.IsAdmin() {
fmt.Println("  \033[31m[!] Se requieren permisos de Administrador.\033[0m")
core.PauseEnter("")
continue
}
if exeDir == "" {
fmt.Println("  \033[31m[!] No se pudo resolver la ruta del ejecutable.\033[0m")
core.PauseEnter("")
continue
}
psCmd := "Add-MpPreference -ExclusionPath '" + strings.ReplaceAll(exeDir, "'", "''") + "' -ErrorAction Stop; Add-MpPreference -ExclusionProcess '" + strings.ReplaceAll(exeName, "'", "''") + "' -ErrorAction Stop"
_, err := core.RunPowerShellCmd(psCmd)
if err != nil {
fmt.Printf("  \033[31m[!] Error agregando exclusión: %v\033[0m\n", err)
} else {
fmt.Printf("  \033[32m[✔] Exclusión agregada para:\033[0m\n      • Ruta: %s\n      • Proceso: %s\n", exeDir, exeName)
}
core.PauseEnter("")
case "3":
if !core.IsAdmin() {
fmt.Println("  \033[31m[!] Se requieren permisos de Administrador.\033[0m")
core.PauseEnter("")
continue
}
psCmd := "Remove-MpPreference -ExclusionPath '" + strings.ReplaceAll(exeDir, "'", "''") + "' -ErrorAction SilentlyContinue; Remove-MpPreference -ExclusionProcess '" + strings.ReplaceAll(exeName, "'", "''") + "' -ErrorAction SilentlyContinue"
_, _ = core.RunPowerShellCmd(psCmd)
fmt.Println("  \033[32m[✔] Exclusión de TechFlow eliminada (si existía).\033[0m")
core.PauseEnter("")
}
}
}

func InvokeDefenderControl() {
for {
fmt.Print("\033[H\033[2J")
		core.ShowBanner()
		fmt.Println("  \033[44;37m 🛡️  WINDOWS DEFENDER TOTAL — CONTROL & AUDITORÍA \033[0m")
fmt.Println("  \033[32m[1]\033[0m ESTADO COMPLETO Y MÉTRICAS")
fmt.Println("  \033[36m[2]\033[0m ACTUALIZAR FIRMAS DE VIRUS")
fmt.Println("  \033[36m[3]\033[0m ESCANEO RÁPIDO")
fmt.Println("  \033[33m[4]\033[0m ESCANEO COMPLETO DEL SISTEMA")
fmt.Println("  \033[36m[5]\033[0m ESCANEO PERSONALIZADO (carpeta / USB)")
fmt.Println("  \033[31m[6]\033[0m ESCANEO SIN CONEXIÓN (Offline / reinicia PC)")
fmt.Println("  \033[36m[7]\033[0m AMENAZAS / CUARENTENA")
fmt.Println("  \033[36m[8]\033[0m EXCLUSIONES (auditar / TechFlow manual)")
fmt.Println("  \033[33m[9]\033[0m REPARAR SERVICIOS Y POLÍTICAS DE DEFENDER")
fmt.Println("  \033[36m[A]\033[0m ABRIR SEGURIDAD DE WINDOWS")
fmt.Println("  \033[90m[X]\033[0m VOLVER")

op := core.ReadMenuOption("\n > SELECCIONE:", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "A", "X"}, "X")
switch op {
case "X":
return
case "1":
fmt.Println("\n  \033[36m[*] Consultando estado real de Microsoft Defender...\033[0m")
out, _ := core.RunPowerShellCmd("$s = Get-MpComputerStatus; $p = Get-MpPreference; $exc = @($p.ExclusionPath).Count + @($p.ExclusionProcess).Count; [PSCustomObject]@{ TiempoReal = $s.RealTimeProtectionEnabled; AntivirusActivo = $s.AntivirusEnabled; Antispyware = $s.AntispywareEnabled; VersionFirmas = $s.AntivirusSignatureVersion; UltimaActualizacion = $s.AntivirusSignatureLastUpdated; VersionMotor = $s.AMEngineVersion; ExclusionesActivas = $exc } | Format-List")
fmt.Println(out)
core.PauseEnter("")
case "2":
fmt.Println()
_, elapsed, err := runDefenderPSWithBar("Actualizando firmas...", "Update-MpSignature -ErrorAction Stop")
if err != nil {
printDefenderSummary("ACTUALIZACIÓN CON AVISOS", elapsed, false, "Revisa conexión o servicio")
} else {
ver, _ := core.RunPowerShellCmd("(Get-MpComputerStatus).AntivirusSignatureVersion")
printDefenderSummary("FIRMAS ACTUALIZADAS", elapsed, true, "Versión: "+strings.TrimSpace(ver))
}
core.PauseEnter("")
case "3":
fmt.Println()
_, elapsed, err := runDefenderPSWithBar("Ejecutando escaneo rápido", "Start-MpScan -ScanType QuickScan -ErrorAction Stop")
printDefenderSummary("ESCANEO RÁPIDO FINALIZADO", elapsed, err == nil, "Revisa [7] si hubo detecciones")
core.PauseEnter("")
case "4":
fmt.Println()
_, elapsed, err := runDefenderPSWithBar("Ejecutando escaneo completo", "Start-MpScan -ScanType FullScan -ErrorAction Stop")
printDefenderSummary("ESCANEO COMPLETO FINALIZADO", elapsed, err == nil, "Revisa [7] si hubo detecciones")
core.PauseEnter("")
case "5":
fmt.Print("\n  Ingresa la ruta de carpeta o USB a escanear (ej. E:\\): ")
var scanPath string
fmt.Scanln(&scanPath)
scanPath = strings.Trim(strings.TrimSpace(scanPath), `"`)
if scanPath == "" {
fmt.Println("  \033[33m[!] Operación cancelada.\033[0m")
continue
}
if _, err := os.Stat(scanPath); err != nil {
fmt.Printf("  \033[31m[!] La ruta no existe o no es accesible: %s\033[0m\n", scanPath)
core.PauseEnter("")
continue
}
fmt.Println()
psCmd := "Start-MpScan -ScanType CustomScan -ScanPath '" + strings.ReplaceAll(scanPath, "'", "''") + "' -ErrorAction Stop"
_, elapsed, err := runDefenderPSWithBar("Escaneando ruta...", psCmd)
printDefenderSummary("ESCANEO PERSONALIZADO LISTO", elapsed, err == nil, scanPath)
core.PauseEnter("")
case "6":
if core.ReadMenuOption("\n  ⚠ Esto reiniciará el PC para ejecutar Defender Offline. ¿Continuar? (S/N):", []string{"S", "N"}, "N") == "S" {
fmt.Println("  \033[36m[*] Programando Microsoft Defender Offline...\033[0m")
_, err := core.RunPowerShellCmd("Start-MpWDOScan")
if err != nil {
fmt.Printf("  \033[31m[!] Error al iniciar escaneo offline: %v\033[0m\n", err)
core.PauseEnter("")
}
}
case "7":
fmt.Println("\n  \033[36m[*] Consultando historial de amenazas y cuarentena...\033[0m")
out, _ := core.RunPowerShellCmd("$th = Get-MpThreatDetection; if (-not $th) { 'No se registran amenazas ni elementos en cuarentena.' } else { $th | Select-Object -First 15 InitialDetectionTime, ThreatID, ActionSuccess, Resources | Format-Table -AutoSize }")
fmt.Println(out)
core.PauseEnter("")
case "8":
manageDefenderExclusions()
case "9":
fmt.Println()
psRepair := `
$services = 'WinDefend','SecurityHealthService','WdNisSvc'
foreach ($svc in $services) {
    $s = Get-Service -Name $svc -ErrorAction SilentlyContinue
    if ($s) {
        if ($s.StartType -eq 'Disabled') { Set-Service -Name $svc -StartupType Automatic -ErrorAction SilentlyContinue }
        if ($s.Status -ne 'Running') { Start-Service -Name $svc -ErrorAction SilentlyContinue }
    }
}
Remove-ItemProperty -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Windows Defender' -Name 'DisableAntiSpyware' -ErrorAction SilentlyContinue
Remove-ItemProperty -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Windows Defender' -Name 'DisableAntiVirus' -ErrorAction SilentlyContinue
`
_, elapsed, err := runDefenderPSWithBar("Reparando servicios...", psRepair)
printDefenderSummary("REPARACIÓN DE DEFENDER LISTA", elapsed, err == nil, "Servicios y políticas revisados")
core.PauseEnter("")
case "A":
_, _ = core.RunPowerShellCmd("Start-Process 'windowsdefender:'")
}
}
}
func InvokeAutoFlow() {
core.ShowBanner()
fmt.Println("\n  \033[44;37m ⚡  AUTO-FLOW EXPRESS (MANTENIMIENTO DESATENDIDO) \033[0m")
fmt.Println("  \033[36m═══════════════════════════════════════════════════════════════════════════\033[0m")
fmt.Println("  Este flujo ejecutará en secuencia:")
fmt.Println("    1. Limpieza medible de temporales (TEMP y Windows\\Temp)")
fmt.Println("    2. Optimización inteligente de discos (ReTrim en SSD / Defrag en HDD)")
fmt.Println("    3. Revisión de espacio libre en C: y diagnóstico rápido de red")
fmt.Println("    4. Opción de exportar reporte final a .txt en el Escritorio")
fmt.Println("  \033[90m---------------------------------------------------------------------------\033[0m")

confirm := core.ReadMenuOption("\n  ¿Iniciar AUTO-FLOW Express ahora? (S/N):", []string{"S", "N"}, "N")
if confirm != "S" {
return
}

psFlow := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"$report = @(); " +
"$report += '=== REPORTE AUTO-FLOW EXPRESS - ' + (Get-Date -Format 'yyyy-MM-dd HH:mm:ss') + ' ==='; " +
"$report += ''; " +
"Write-Output '  [1/3] Limpiando temporales...'; " +
"function Get-DirBytes($p) { if (Test-Path $p) { return (Get-ChildItem $p -Recurse -File -Force -ErrorAction SilentlyContinue | Measure-Object -Property Length -Sum).Sum } else { return 0 } }; " +
"$before = (Get-DirBytes $env:TEMP) + (Get-DirBytes 'C:\\Windows\\Temp'); " +
"Get-ChildItem $env:TEMP -Force -ErrorAction SilentlyContinue | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue; " +
"Get-ChildItem 'C:\\Windows\\Temp' -Force -ErrorAction SilentlyContinue | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue; " +
"$after = (Get-DirBytes $env:TEMP) + (Get-DirBytes 'C:\\Windows\\Temp'); " +
"$freed = [math]::Max(0, [math]::Round(($before - $after) / 1MB, 1)); " +
"$l1 = \"  [TEMP]     Liberado: $freed MB ($([math]::Round($freed/1024, 2)) GB)\"; " +
"Write-Output $l1; $report += $l1; " +
"Write-Output '  [2/3] Optimizando discos (auto SSD/HDD)...'; " +
"$disks = Get-PhysicalDisk -ErrorAction SilentlyContinue; " +
"$vols = Get-Volume -ErrorAction SilentlyContinue | Where-Object { $_.DriveLetter -and $_.DriveType -eq 'Fixed' }; " +
"foreach ($v in $vols) { " +
"$part = Get-Partition -DriveLetter $v.DriveLetter -ErrorAction SilentlyContinue | Select-Object -First 1; " +
"$pd = if ($part) { $disks | Where-Object { $_.DeviceId -eq $part.DiskNumber } | Select-Object -First 1 } else { $null }; " +
"$mType = if ($pd) { $pd.MediaType } else { 'Unknown' }; " +
"if ($mType -eq 'SSD') { Optimize-Volume -DriveLetter $v.DriveLetter -ReTrim -ErrorAction SilentlyContinue | Out-Null; $ld = \"  [DISCO]    $($v.DriveLetter): (SSD) -> ReTrim OK\" } " +
"elseif ($mType -eq 'HDD') { Optimize-Volume -DriveLetter $v.DriveLetter -Defrag -ErrorAction SilentlyContinue | Out-Null; $ld = \"  [DISCO]    $($v.DriveLetter): (HDD) -> Defrag OK\" } " +
"else { Optimize-Volume -DriveLetter $v.DriveLetter -ErrorAction SilentlyContinue | Out-Null; $ld = \"  [DISCO]    $($v.DriveLetter): ($mType) -> Optimize OK\" }; " +
"Write-Output $ld; $report += $ld }; " +
"$c = Get-CimInstance Win32_LogicalDisk -Filter \"DeviceID='C:'\" -ErrorAction SilentlyContinue; " +
"if ($c) { $tot = [math]::Round($c.Size/1GB,1); $free = [math]::Round($c.FreeSpace/1GB,1); $pct = [math]::Round(($free/$tot)*100,1); $flag = if($pct -lt 10){' [!] CRÍTICO'}else{''}; $lc = \"  [C:]       Libre: $free / $tot GB ($pct%)$flag\"; Write-Output $lc; $report += $lc }; " +
"Write-Output '  [3/3] Diagnóstico rápido de red...'; " +
"$pNet = Test-Connection -ComputerName '1.1.1.1' -Count 1 -Quiet -ErrorAction SilentlyContinue; " +
"try { $null = Resolve-DnsName -Name 'google.com' -Type A -ErrorAction Stop; $pDns = $true } catch { $pDns = $false }; " +
"$lr = \"  [RED]      Internet(1.1.1.1): \" + $(if($pNet){'OK'}else{'FALLA'}) + ' | DNS(google.com): ' + $(if($pDns){'OK'}else{'FALLA'}); " +
"Write-Output $lr; $report += $lr; " +
"$global:lastAutoFlow = $report -join \"`r`n\""

fmt.Println("")
out, _ := core.RunPowerShellCmd(psFlow)
fmt.Println(out)

saveRep := core.ReadMenuOption("\n  ¿Exportar este reporte a un archivo .txt en el Escritorio? (S/N):", []string{"S", "N"}, "N")
if saveRep == "S" {
psExp := "$desk = [Environment]::GetFolderPath('Desktop'); " +
"$file = Join-Path $desk ('AutoFlow_Reporte_' + (Get-Date -Format 'yyyyMMdd_HHmmss') + '.txt'); " +
"$txt = \"=== REPORTE AUTO-FLOW EXPRESS - $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss') ===`r`n\"; " +
"$c = Get-CimInstance Win32_LogicalDisk -Filter \"DeviceID='C:'\" -ErrorAction SilentlyContinue; " +
"if ($c) { $txt += \"C: Libre: $([math]::Round($c.FreeSpace/1GB,1)) / $([math]::Round($c.Size/1GB,1)) GB`r`n\" }; " +
"$pNet = Test-Connection -ComputerName '1.1.1.1' -Count 1 -Quiet -ErrorAction SilentlyContinue; " +
"$txt += \"Internet (1.1.1.1): \" + $(if($pNet){'OK'}else{'FALLA'}) + \"`r`n\"; " +
"$txt | Out-File -FilePath $file -Encoding UTF8; " +
"Write-Output ('  [✔] Guardado en: ' + $file)"
expOut, _ := core.RunPowerShellCmd(psExp)
fmt.Println(expOut)
}

core.PauseEnter("")
}
