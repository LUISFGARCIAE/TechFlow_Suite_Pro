package maintenance

import (
"fmt"
"techflow/pkg/core"
)

func InvokeDefenderControl() {
validKeys := []string{"1", "2", "3", "4", "5", "6", "X"}

for {
core.ShowBanner()
fmt.Println("\n  \033[44;37m 🛡️  WINDOWS DEFENDER TOTAL - SEGURIDAD Y FIRMAS \033[0m")
fmt.Println("  \033[36m═══════════════════════════════════════════════════════════════════════════\033[0m")
fmt.Println("  \033[36m[1] ESTADO DE PROTECCIÓN       \033[0m - Tiempo real, firmas y último escaneo")
fmt.Println("  \033[36m[2] ACTUALIZAR FIRMAS          \033[0m - Forzar Update-MpSignature ahora")
fmt.Println("  \033[36m[3] ESCANEO RÁPIDO             \033[0m - Analizar zonas críticas del sistema")
fmt.Println("  \033[36m[4] ESCANEO COMPLETO           \033[0m - Auditoría profunda de todas las unidades")
fmt.Println("  \033[36m[5] AMENAZAS / CUARENTENA      \033[0m - Listar detecciones recientes de Defender")
fmt.Println("  \033[36m[6] ABRIR SEGURIDAD WINDOWS    \033[0m - Lanzar panel gráfico (windowsdefender:)")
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
fmt.Println("\n  \033[36m[*] Consultando estado real de Microsoft Defender...\033[0m")
psStatus := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"$st = Get-MpComputerStatus -ErrorAction SilentlyContinue; " +
"if (-not $st) { Write-Output '  [AVISO] No se pudo consultar Get-MpComputerStatus (posible antivirus de terceros o servicio detenido).'; return }; " +
"$av = if ($st.AntivirusEnabled) { 'ACTIVO' } else { 'DESACTIVADO' }; " +
"$rt = if ($st.RealTimeProtectionEnabled) { 'ACTIVO' } else { 'DESACTIVADO' }; " +
"Write-Output \"  [ANTIVIRUS]         $av\"; " +
"Write-Output \"  [TIEMPO REAL]       $rt\"; " +
"Write-Output \"  [VERSION FIRMAS]    $($st.AntivirusSignatureVersion) (Actualizado: $($st.AntivirusSignatureLastUpdated))\"; " +
"Write-Output \"  [ÚLTIMO RÁPIDO]     $($st.QuickScanEndTime)\"; " +
"Write-Output \"  [ÚLTIMO COMPLETO]   $($st.FullScanEndTime)\""
out, _ := core.RunPowerShellCmd(psStatus)
fmt.Println(out)
core.PauseEnter("")
case "2":
fmt.Println("\n  \033[33m[+] Actualizando firmas de Microsoft Defender...\033[0m")
out, _ := core.RunPowerShellCmd("Update-MpSignature -ErrorAction Stop; Write-Output '  [✔] Firmas actualizadas correctamente.'")
fmt.Println(out)
core.PauseEnter("")
case "3":
fmt.Println("\n  \033[33m[+] Ejecutando escaneo rápido de Defender...\033[0m")
out, _ := core.RunPowerShellCmd("Start-MpScan -ScanType QuickScan; Write-Output '  [✔] Escaneo rápido finalizado.'")
fmt.Println(out)
core.PauseEnter("")
case "4":
confirm := core.ReadMenuOption("\n  El escaneo completo puede tardar bastante. ¿Continuar? (S/N):", []string{"S", "N"}, "N")
if confirm == "S" {
fmt.Println("\n  \033[33m[+] Ejecutando escaneo completo de Defender...\033[0m")
out, _ := core.RunPowerShellCmd("Start-MpScan -ScanType FullScan; Write-Output '  [✔] Escaneo completo finalizado.'")
fmt.Println(out)
}
core.PauseEnter("")
case "5":
fmt.Println("\n  \033[36m[*] Consultando historial de amenazas detectadas...\033[0m")
psThreats := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"$th = @(Get-MpThreatDetection -ErrorAction SilentlyContinue); " +
"if ($th.Count -eq 0) { Write-Output '  [✔] No se registran amenazas ni elementos en cuarentena.' } " +
"else { $th | Select-Object -First 10 InitialDetectionTime, ThreatID, ProcessName, Resources | Format-Table -AutoSize }"
out, _ := core.RunPowerShellCmd(psThreats)
fmt.Println(out)
core.PauseEnter("")
case "6":
_, _ = core.RunPowerShellCmd("Start-Process 'windowsdefender:'")
core.PauseEnter("ENTER para volver")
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
