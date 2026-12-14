package maintenance

import (
"fmt"
"os"
"os/exec"
"path/filepath"
"techflow/pkg/core"
)

func runCLI(name string, args ...string) {
cmd := exec.Command(name, args...)
cmd.Stdout = os.Stdout
cmd.Stderr = os.Stderr
_ = cmd.Run()
}

// ShowDiagnosticMenu corresponde a [D] PURGA Y FORMATEO
func ShowDiagnosticMenu() {
validKeys := []string{"1", "2", "3", "4", "5", "X"}

for {
core.ShowBanner()
fmt.Println("\n\033[41;37m 🔥 PURGA Y FORMATEO - BORRADO SEGURO, USB Y DISKPART \033[0m")
fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")
fmt.Println("  \033[36m[1] FORMATEAR USB / EXTERNA    \033[0m - Formateo rápido (exFAT / NTFS / FAT32) seguro")
fmt.Println("  \033[36m[2] DISKPART CLEAN + PARTICIÓN \033[0m - Limpiar tabla de particiones de disco/USB")
fmt.Println("  \033[36m[3] SANITIZAR PC PARA VENTA    \033[0m - Borrar archivos de usuario, Wi-Fi y espacio libre")
fmt.Println("  \033[36m[4] LIMPIAR APPS / BLOATWARE   \033[0m - Gestor rápido de desinstalación de programas")
fmt.Println("  \033[36m[5] RESTABLECER WINDOWS (OEM)  \033[0m - Lanzar asistente de fábrica (systemreset)")
fmt.Println("")
fmt.Println("  \033[90m⌨️  CONTROL\033[0m")
fmt.Println("  \033[90m---------------------------------------------------------------------------\033[0m")
fmt.Println("  \033[31m[X] VOLVER                     \033[0m - Regresar al Menú Principal")
fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")

opt := core.ReadMenuOption("\n  \033[32m> SELECCIONE:\033[0m", validKeys, "")
if opt == "" {
continue
}
if opt == "X" {
return
}

switch opt {
case "1":
fmt.Println("\n  \033[36m[*] Unidades disponibles (excluyendo unidad del sistema C:):\033[0m")
out, _ := core.RunPowerShellCmd(`Get-Volume | Where-Object { $_.DriveLetter -and $_.DriveLetter -ne 'C' } | Select-Object DriveLetter, FileSystemLabel, FileSystem, DriveType, @{N='SizeGB';E={[math]::Round($_.Size/1GB,1)}} | Format-Table -AutoSize`)
fmt.Println(out)

letter := core.ReadMenuOption("  > Ingresa la LETRA de unidad a formatear (o X para cancelar):", []string{"D", "E", "F", "G", "H", "I", "J", "K", "X"}, "X")
if letter == "X" {
continue
}
fs := core.ReadMenuOption("  > Formato de archivos [N=NTFS | E=exFAT | F=FAT32]:", []string{"N", "E", "F"}, "E")
fsName := "exFAT"
if fs == "N" {
fsName = "NTFS"
} else if fs == "F" {
fsName = "FAT32"
}

confirm := core.ReadMenuOption(fmt.Sprintf("  \033[31m[!] ¿CONFIRMAS FORMATEAR %s: EN %s? SE BORRARÁ TODO (S/N):\033[0m", letter, fsName), []string{"S", "N"}, "N")
if confirm == "S" {
fmt.Printf("\n  \033[36m[*] Formateando unidad %s: como %s...\033[0m\n", letter, fsName)
res, err := core.RunPowerShellCmd(fmt.Sprintf(`Format-Volume -DriveLetter '%s' -FileSystem %s -NewFileSystemLabel 'USB_TECHFLOW' -Confirm:$false`, letter, fsName))
if err != nil {
fmt.Printf("  \033[31m[!] Error al formatear: %v\033[0m\n", err)
} else {
fmt.Println(res)
fmt.Printf("  \033[32m[✔] Unidad %s: formateada correctamente.\033[0m\n", letter)
}
}
core.PauseEnter("")

case "2":
fmt.Println("\n  \033[36m[*] Discos físicos detectados (El Disco 0 del sistema está protegido):\033[0m")
out, _ := core.RunPowerShellCmd(`Get-Disk | Select-Object Number, FriendlyName, PartitionStyle, BusType, @{N='SizeGB';E={[math]::Round($_.Size/1GB,1)}} | Format-Table -AutoSize`)
fmt.Println(out)

diskNum := core.ReadMenuOption("  > Selecciona el NÚMERO de disco secundario a limpiar (1-9, o X):", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "X"}, "X")
if diskNum == "X" {
continue
}
partStyle := core.ReadMenuOption("  > Tabla de particiones [G=GPT | M=MBR]:", []string{"G", "M"}, "G")
convertCmd := "convert gpt"
if partStyle == "M" {
convertCmd = "convert mbr"
}

confirm := core.ReadMenuOption(fmt.Sprintf("  \033[31m[!] PELIGRO: ¿EJECUTAR DISKPART CLEAN EN DISCO %s? (S/N):\033[0m", diskNum), []string{"S", "N"}, "N")
if confirm == "S" {
fmt.Printf("\n  \033[36m[*] Ejecutando secuencia DiskPart en Disco %s...\033[0m\n", diskNum)
dpScript := fmt.Sprintf("select disk %s\r\nclean\r\n%s\r\ncreate partition primary\r\nformat fs=ntfs quick label=\"DATA_CLEAN\"\r\nassign\r\nexit\r\n", diskNum, convertCmd)
tmpScript := `C:\Windows\Temp\tf_diskpart.txt`
_ = os.WriteFile(tmpScript, []byte(dpScript), 0644)
runCLI("diskpart", "/s", tmpScript)
_ = os.Remove(tmpScript)
fmt.Println("\n  \033[32m[✔] DiskPart finalizó la limpieza y particionado del disco.\033[0m")
}
core.PauseEnter("")

case "3":
fmt.Println("\n  \033[33m[!] SANITIZACIÓN DE PERFIL PARA ENTREGA O VENTA DE EQUIPO\033[0m")
fmt.Println("      Esto eliminará archivos de: Escritorio, Documentos, Descargas, Imágenes,")
fmt.Println("      Videos, Música, Papelera de reciclaje y perfiles Wi-Fi guardados.")
confirm := core.ReadMenuOption("\n  \033[31m> ¿CONFIRMAS SANITIZAR ESTE PERFIL DE USUARIO? (S/N):\033[0m", []string{"S", "N"}, "N")
if confirm == "S" {
fmt.Println("\n  \033[36m[*] Eliminando carpetas personales del perfil activo...\033[0m")
psClean := `
$folders = @('Desktop','Documents','Downloads','Pictures','Videos','Music')
foreach ($f in $folders) {
    $target = Join-Path $env:USERPROFILE $f
    if (Test-Path $target) {
        Get-ChildItem -Path $target -Force -ErrorAction SilentlyContinue | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
    }
}
Clear-RecycleBin -Force -ErrorAction SilentlyContinue
netsh wlan delete profile name=* i=* | Out-Null
`
_, _ = core.RunPowerShellCmd(psClean)
fmt.Println("  \033[32m[✔] Archivos personales, Papelera y redes Wi-Fi eliminados.\033[0m")

wipeFree := core.ReadMenuOption("  > ¿Sobrescribir espacio libre del disco con cipher /w:C:? (Lento) (S/N):", []string{"S", "N"}, "N")
if wipeFree == "S" {
runCLI("cipher", "/w:C:")
}
}
core.PauseEnter("")

case "4":
fmt.Println("\n  \033[36m[*] Abriendo panel de Aplicaciones y Características para desinstalación...\033[0m")
_ = exec.Command("cmd", "/c", "start", "ms-settings:appsfeatures").Start()
core.PauseEnter("")

case "5":
confirm := core.ReadMenuOption("  > ¿Lanzar asistente oficial de Restablecimiento de Fábrica de Windows? (S/N):", []string{"S", "N"}, "N")
if confirm == "S" {
_ = exec.Command("systemreset", "-factoryreset").Start()
}
}
}
}

// InvokeBypassWin11 corresponde a [L] BYPASS WINDOWS 11
func InvokeBypassWin11() {
validKeys := []string{"1", "2", "3", "4", "X"}

for {
core.ShowBanner()
fmt.Println("\n\033[44;37m 🚀 BYPASS WINDOWS 11 - REQUISITOS Y CONFIGURACIÓN OOBE \033[0m")
fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")
fmt.Println("  \033[36m[1] BYPASS TPM / RAM / CPU     \033[0m - Parchear registro LabConfig y AllowUpgrades")
fmt.Println("  \033[36m[2] BYPASS CUENTA MICROSOFT    \033[0m - Habilitar creación de cuenta local (OOBE)")
fmt.Println("  \033[36m[3] RESTAURAR MENÚ CLÁSICO W10 \033[0m - Quitar menú contextual colapsado de Win11")
fmt.Println("  \033[36m[4] VERIFICAR COMPATIBILIDAD   \033[0m - Auditar estado de TPM, SecureBoot y UEFI")
fmt.Println("")
fmt.Println("  \033[90m⌨️  CONTROL\033[0m")
fmt.Println("  \033[90m---------------------------------------------------------------------------\033[0m")
fmt.Println("  \033[31m[X] VOLVER                     \033[0m - Regresar al Menú Principal")
fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")

opt := core.ReadMenuOption("\n  \033[32m> SELECCIONE:\033[0m", validKeys, "")
if opt == "" {
continue
}
if opt == "X" {
return
}

switch opt {
case "1":
fmt.Println("\n  \033[36m[*] Aplicando claves de registro LabConfig (TPM, SecureBoot, RAM, CPU)...\033[0m")
ps := `
New-Item -Path "HKLM:\SYSTEM\Setup\LabConfig" -Force | Out-Null
New-ItemProperty -Path "HKLM:\SYSTEM\Setup\LabConfig" -Name "BypassTPMCheck" -Value 1 -PropertyType DWord -Force | Out-Null
New-ItemProperty -Path "HKLM:\SYSTEM\Setup\LabConfig" -Name "BypassSecureBootCheck" -Value 1 -PropertyType DWord -Force | Out-Null
New-ItemProperty -Path "HKLM:\SYSTEM\Setup\LabConfig" -Name "BypassRAMCheck" -Value 1 -PropertyType DWord -Force | Out-Null
New-ItemProperty -Path "HKLM:\SYSTEM\Setup\LabConfig" -Name "BypassCPUCheck" -Value 1 -PropertyType DWord -Force | Out-Null
New-Item -Path "HKLM:\SYSTEM\Setup\MoSetup" -Force | Out-Null
New-ItemProperty -Path "HKLM:\SYSTEM\Setup\MoSetup" -Name "AllowUpgradesWithUnsupportedTPMOrCPU" -Value 1 -PropertyType DWord -Force | Out-Null
`
_, _ = core.RunPowerShellCmd(ps)
fmt.Println("  \033[32m[✔] Bypass de hardware aplicado correctamente.\033[0m")
core.PauseEnter("")
case "2":
fmt.Println("\n  \033[36m[*] Habilitando modo BypassNRO para cuentas locales sin red...\033[0m")
_, _ = core.RunPowerShellCmd(`New-ItemProperty -Path "HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\OOBE" -Name "BypassNRO" -Value 1 -PropertyType DWord -Force | Out-Null`)
fmt.Println("  \033[32m[✔] BypassNRO configurado.\033[0m")
core.PauseEnter("")
case "3":
fmt.Println("\n  \033[36m[*] Restaurando menú contextual clásico de Windows 10...\033[0m")
_, _ = core.RunPowerShellCmd(`reg.exe add "HKCU\Software\Classes\CLSID\{86ca1aa0-34aa-4e8b-a509-50c905bae2a2}\InprocServer32" /f /ve`)
fmt.Println("  \033[32m[✔] Menú clásico aplicado (reinicia el Explorador para ver cambios).\033[0m")
core.PauseEnter("")
case "4":
fmt.Println("\n  \033[36m[*] Auditando TPM y arranque seguro...\033[0m")
out, _ := core.RunPowerShellCmd("Get-Tpm | Select-Object TpmPresent, TpmReady, TpmEnabled | Format-List; Confirm-SecureBootUEFI")
fmt.Println(out)
core.PauseEnter("")
}
}
}

// InvokeNetworkRepair corresponde a [M] RED Y REPARACION
func InvokeNetworkRepair() {
validKeys := []string{"1", "2", "3", "4", "X"}

for {
core.ShowBanner()
fmt.Println("\n  \033[44;37m 🌐  RED Y REPARACIÓN - DIAGNÓSTICO Y DNS \033[0m")
fmt.Println("  \033[36m═══════════════════════════════════════════════════════════════════════════\033[0m")
fmt.Println("  \033[36m[1] DIAGNÓSTICO ESCALONADO     \033[0m - Adaptador, IP, Gateway, DNS y pruebas de salto")
fmt.Println("  \033[36m[2] CAMBIO RÁPIDO DE DNS       \033[0m - Cloudflare, Google, AdGuard o DHCP automático")
fmt.Println("  \033[36m[3] LIBERAR Y RENOVAR IP       \033[0m - Renovar concesión DHCP (release + renew)")
fmt.Println("  \033[36m[4] EXPORTAR REPORTE DE RED    \033[0m - Guardar ipconfig /all y rutas en .txt")
fmt.Println("")
fmt.Println("  \033[90m💡 Nota: El reset completo de Winsock/TCP-IP/FlushDNS está en [K] -> [J].\033[0m")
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
fmt.Println("\n  \033[36m[*] Ejecutando diagnóstico de conectividad escalonado...\033[0m")
psDiag := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"$cfg = Get-NetIPConfiguration | Where-Object { $_.IPv4DefaultGateway -ne $null -and $_.NetAdapter.Status -eq 'Up' } | Select-Object -First 1; " +
"if (-not $cfg) { Write-Output '  [✘] No se detectó ningún adaptador activo con puerta de enlace.'; return }; " +
"$ip = $cfg.IPv4Address.IPAddress; $gw = $cfg.IPv4DefaultGateway.NextHop; " +
"$dns = ($cfg.DNSServer.ServerAddresses | Where-Object { $_ -match '\\.' }) -join ', '; " +
"Write-Output \"  [ADAPTADOR]  $($cfg.InterfaceAlias) ($($cfg.NetAdapter.LinkSpeed))\"; " +
"Write-Output \"  [IP LOCAL]   $ip\"; " +
"Write-Output \"  [GATEWAY]    $gw\"; " +
"Write-Output \"  [DNS]        $dns\"; " +
"Write-Output ''; " +
"Write-Output '  [PRUEBAS DE SALTO]'; " +
"$pGw = Test-Connection -ComputerName $gw -Count 1 -Quiet -ErrorAction SilentlyContinue; " +
"Write-Output ('    1. Router/Gateway (' + $gw + ') : ' + $(if($pGw){'OK'}else{'FALLA'})); " +
"$pNet = Test-Connection -ComputerName '1.1.1.1' -Count 1 -Quiet -ErrorAction SilentlyContinue; " +
"Write-Output ('    2. Internet (1.1.1.1)          : ' + $(if($pNet){'OK'}else{'FALLA'})); " +
"try { $null = Resolve-DnsName -Name 'google.com' -Type A -ErrorAction Stop; Write-Output '    3. Resolución DNS (google.com) : OK' } " +
"catch { Write-Output '    3. Resolución DNS (google.com) : FALLA' }"
out, _ := core.RunPowerShellCmd(psDiag)
fmt.Println(out)
core.PauseEnter("")
case "2":
fmt.Println("\n  \033[36m[DNS] Seleccione el perfil a aplicar en el adaptador activo:\033[0m")
fmt.Println("    [1] Cloudflare  (1.1.1.1 / 1.0.0.1)")
fmt.Println("    [2] Google      (8.8.8.8 / 8.8.4.4)")
fmt.Println("    [3] AdGuard DNS (94.140.14.14 / 94.140.15.15)")
fmt.Println("    [4] Automático  (DHCP del router)")
dnsOpt := core.ReadMenuOption("\n  > Perfil DNS:", []string{"1", "2", "3", "4", "X"}, "X")
if dnsOpt == "X" {
continue
}
var psDns string
switch dnsOpt {
case "1":
psDns = "$a = (Get-NetIPConfiguration | Where-Object { $_.IPv4DefaultGateway -ne $null -and $_.NetAdapter.Status -eq 'Up' } | Select-Object -First 1).InterfaceAlias; Set-DnsClientServerAddress -InterfaceAlias $a -ServerAddresses ('1.1.1.1','1.0.0.1'); Write-Output \"  [✔] DNS Cloudflare aplicado en $a\""
case "2":
psDns = "$a = (Get-NetIPConfiguration | Where-Object { $_.IPv4DefaultGateway -ne $null -and $_.NetAdapter.Status -eq 'Up' } | Select-Object -First 1).InterfaceAlias; Set-DnsClientServerAddress -InterfaceAlias $a -ServerAddresses ('8.8.8.8','8.8.4.4'); Write-Output \"  [✔] DNS Google aplicado en $a\""
case "3":
psDns = "$a = (Get-NetIPConfiguration | Where-Object { $_.IPv4DefaultGateway -ne $null -and $_.NetAdapter.Status -eq 'Up' } | Select-Object -First 1).InterfaceAlias; Set-DnsClientServerAddress -InterfaceAlias $a -ServerAddresses ('94.140.14.14','94.140.15.15'); Write-Output \"  [✔] AdGuard DNS aplicado en $a\""
case "4":
psDns = "$a = (Get-NetIPConfiguration | Where-Object { $_.IPv4DefaultGateway -ne $null -and $_.NetAdapter.Status -eq 'Up' } | Select-Object -First 1).InterfaceAlias; Set-DnsClientServerAddress -InterfaceAlias $a -ResetServerAddresses; Write-Output \"  [✔] DNS restaurado a DHCP automático en $a\""
}
out, _ := core.RunPowerShellCmd(psDns)
fmt.Println(out)
core.PauseEnter("")
case "3":
fmt.Println("\n  \033[33m[+] Liberando y renovando concesión IP (DHCP)...\033[0m")
out, _ := core.RunPowerShellCmd("ipconfig /release; ipconfig /renew")
fmt.Println(out)
core.PauseEnter("")
case "4":
fmt.Println("\n  \033[36m[*] Generando reporte completo de red en el Escritorio...\033[0m")
psExp := "$desk = [Environment]::GetFolderPath('Desktop'); " +
"$file = Join-Path $desk ('Reporte_Red_' + (Get-Date -Format 'yyyyMMdd_HHmmss') + '.txt'); " +
"\"=== ADAPTADORES ===`r`n\" | Out-File $file -Encoding UTF8; " +
"Get-NetAdapter | Format-Table -AutoSize | Out-String | Add-Content $file -Encoding UTF8; " +
"\"=== IPCONFIG /ALL ===`r`n\" | Add-Content $file -Encoding UTF8; " +
"ipconfig /all | Out-String | Add-Content $file -Encoding UTF8; " +
"\"=== TABLA DE RUTAS ===`r`n\" | Add-Content $file -Encoding UTF8; " +
"route print | Out-String | Add-Content $file -Encoding UTF8; " +
"Write-Output ('  [✔] Reporte guardado en: ' + $file)"
out, _ := core.RunPowerShellCmd(psExp)
fmt.Println(out)
core.PauseEnter("")
}
}
}
func InvokeDiskMaintenance() {
validKeys := []string{"1", "2", "3", "4", "X"}

for {
core.ShowBanner()
fmt.Println("\n  \033[44;37m 💾  MANTENIMIENTO DE DISCO - ESPACIO Y OPTIMIZACIÓN \033[0m")
fmt.Println("  \033[36m═══════════════════════════════════════════════════════════════════════════\033[0m")
fmt.Println("  \033[36m[1] RESUMEN DE ESPACIO (C:/+)  \033[0m - Libre vs usado con alerta si C: < 10%")
fmt.Println("  \033[36m[2] OPTIMIZAR (AUTO SSD / HDD) \033[0m - Aplica ReTrim en SSD y Defrag en HDD")
fmt.Println("  \033[36m[3] LIMPIEZA COMPON. (WinSxS)  \033[0m - DISM StartComponentCleanup (seguro)")
fmt.Println("  \033[36m[4] TOP CARPETAS PESADAS       \033[0m - Ver qué consume más en tu perfil de usuario")
fmt.Println("")
fmt.Println("  \033[90m💡 Nota: Telemetría S.M.A.R.T. está en [K] -> [A] y CHKDSK en [K] -> [I].\033[0m")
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
fmt.Println("\n  \033[36m[*] Analizando espacio en volúmenes fijos...\033[0m")
psSpace := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"$vols = Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3' -ErrorAction SilentlyContinue; " +
"foreach ($v in $vols) { " +
"$total = [math]::Round($v.Size / 1GB, 1); " +
"$free  = [math]::Round($v.FreeSpace / 1GB, 1); " +
"$used  = [math]::Round(($v.Size - $v.FreeSpace) / 1GB, 1); " +
"$pct   = if ($total -gt 0) { [math]::Round(($free / $total) * 100, 1) } else { 0 }; " +
"$flag  = if ($pct -lt 10) { ' [!] ESPACIO CRÍTICO' } else { '' }; " +
"Write-Output \"  [$($v.DeviceID)] Total: $total GB | Usado: $used GB | Libre: $free GB ($pct%)$flag\" }"
out, _ := core.RunPowerShellCmd(psSpace)
fmt.Println(out)
core.PauseEnter("")
case "2":
fmt.Println("\n  \033[36m[*] Detectando tipo de disco (SSD vs HDD) y optimizando...\033[0m")
psOpt := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"$disks = Get-PhysicalDisk -ErrorAction SilentlyContinue; " +
"$vols = Get-Volume -ErrorAction SilentlyContinue | Where-Object { $_.DriveLetter -and $_.DriveType -eq 'Fixed' }; " +
"foreach ($v in $vols) { " +
"$part = Get-Partition -DriveLetter $v.DriveLetter -ErrorAction SilentlyContinue | Select-Object -First 1; " +
"$pd = if ($part) { $disks | Where-Object { $_.DeviceId -eq $part.DiskNumber } | Select-Object -First 1 } else { $null }; " +
"$mType = if ($pd) { $pd.MediaType } else { 'Unknown' }; " +
"if ($mType -eq 'SSD') { " +
"Write-Output \"  [SSD] $($v.DriveLetter): -> Ejecutando ReTrim...\"; " +
"Optimize-Volume -DriveLetter $v.DriveLetter -ReTrim -ErrorAction SilentlyContinue | Out-Null; " +
"Write-Output \"        [✔] ReTrim completado en $($v.DriveLetter):\" " +
"} elseif ($mType -eq 'HDD') { " +
"Write-Output \"  [HDD] $($v.DriveLetter): -> Ejecutando Defrag...\"; " +
"Optimize-Volume -DriveLetter $v.DriveLetter -Defrag -ErrorAction SilentlyContinue | Out-Null; " +
"Write-Output \"        [✔] Defrag completado en $($v.DriveLetter):\" " +
"} else { " +
"Write-Output \"  [INFO] $($v.DriveLetter): (Tipo: $mType) -> Ejecutando Optimize estándar...\"; " +
"Optimize-Volume -DriveLetter $v.DriveLetter -ErrorAction SilentlyContinue | Out-Null } }"
out, _ := core.RunPowerShellCmd(psOpt)
fmt.Println(out)
core.PauseEnter("")
case "3":
confirm := core.ReadMenuOption("\n  ¿Ejecutar DISM StartComponentCleanup para limpiar WinSxS? (S/N):", []string{"S", "N"}, "N")
if confirm == "S" {
fmt.Println("\n  \033[33m[+] Limpiando componentes obsoletos de Windows (puede tardar varios minutos)...\033[0m")
out, _ := core.RunPowerShellCmd("dism /online /cleanup-image /startcomponentcleanup")
fmt.Println(out)
}
core.PauseEnter("")
case "4":
fmt.Println("\n  \033[36m[*] Calculando tamaño de carpetas principales del perfil...\033[0m")
psTop := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"$p = $env:USERPROFILE; " +
"$targets = @('Desktop','Documents','Downloads','Pictures','Videos','Music','AppData\\Local\\Temp'); " +
"$res = foreach ($t in $targets) { " +
"$full = Join-Path $p $t; " +
"if (Test-Path $full) { " +
"$bytes = (Get-ChildItem -Path $full -Recurse -File -Force -ErrorAction SilentlyContinue | Measure-Object -Property Length -Sum).Sum; " +
"[PSCustomObject]@{ Carpeta = $t; MB = [math]::Round(($bytes / 1MB), 1); GB = [math]::Round(($bytes / 1GB), 2) } } }; " +
"$res | Sort-Object MB -Descending | Format-Table -AutoSize"
out, _ := core.RunPowerShellCmd(psTop)
fmt.Println(out)
core.PauseEnter("")
}
}
}
func ShowLiveMonitor() {
validKeys := []string{"R", "T", "M", "X"}

for {
core.ShowBanner()
fmt.Println("\n  \033[44;37m 📊  MONITOR EN VIVO (PRO) - RECURSOS Y TOP PROCESOS \033[0m")
fmt.Println("  \033[36m═══════════════════════════════════════════════════════════════════════════\033[0m")

psMon := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " +
"$os = Get-CimInstance Win32_OperatingSystem -ErrorAction SilentlyContinue; " +
"$cpu = Get-CimInstance Win32_Processor -ErrorAction SilentlyContinue | Select-Object -First 1; " +
"$up = (Get-Date) - $os.LastBootUpTime; " +
"$upStr = \"{0}d {1}h {2}m\" -f $up.Days, $up.Hours, $up.Minutes; " +
"$totRam = [math]::Round($os.TotalVisibleMemorySize / 1MB, 1); " +
"$freeRam = [math]::Round($os.FreePhysicalMemory / 1MB, 1); " +
"$usedRam = [math]::Round($totRam - $freeRam, 1); " +
"$pctRam = if ($totRam -gt 0) { [math]::Round(($usedRam / $totRam) * 100, 1) } else { 0 }; " +
"$cpuLoad = if ($cpu -and $null -ne $cpu.LoadPercentage) { \"$($cpu.LoadPercentage)%\" } else { 'N/A' }; " +
"$procCount = (Get-Process -ErrorAction SilentlyContinue).Count; " +
"Write-Output \"  [UPTIME]    $upStr   |   [PROCESOS ACTIVOS]  $procCount\"; " +
"Write-Output \"  [CPU USO]   $cpuLoad       |   [RAM USADA]         $usedRam / $totRam GB ($pctRam%)\"; " +
"Write-Output ''; " +
"Write-Output '  [TOP 5 PROCESOS POR MEMORIA RAM]'; " +
"Get-Process -ErrorAction SilentlyContinue | Sort-Object WorkingSet64 -Descending | Select-Object -First 5 | " +
"Select-Object @{N='Proceso';E={$_.ProcessName}}, @{N='RAM_MB';E={[math]::Round($_.WorkingSet64/1MB,1)}}, @{N='PID';E={$_.Id}} | Format-Table -AutoSize; " +
"Write-Output '  [TOP 5 PROCESOS POR TIEMPO CPU]'; " +
"Get-Process -ErrorAction SilentlyContinue | Where-Object { $null -ne $_.CPU } | Sort-Object CPU -Descending | Select-Object -First 5 | " +
"Select-Object @{N='Proceso';E={$_.ProcessName}}, @{N='CPU_Seg';E={[math]::Round($_.CPU,1)}}, @{N='PID';E={$_.Id}} | Format-Table -AutoSize"

out, _ := core.RunPowerShellCmd(psMon)
fmt.Println(out)

fmt.Println("  \033[90m---------------------------------------------------------------------------\033[0m")
fmt.Println("  \033[36m[R] REFRESCAR\033[0m   \033[36m[T] TASK MANAGER\033[0m   \033[36m[M] MONITOR RECURSOS\033[0m   \033[31m[X] VOLVER\033[0m")
fmt.Println("  \033[36m═══════════════════════════════════════════════════════════════════════════\033[0m")

opt := core.ReadMenuOption("\n  \033[32m> SELECCIONE:\033[0m", validKeys, "R")
if opt == "" || opt == "R" {
continue
}
if opt == "X" {
break
}

switch opt {
case "T":
_, _ = core.RunPowerShellCmd("Start-Process taskmgr")
case "M":
_, _ = core.RunPowerShellCmd("Start-Process resmon")
}
}
}
func InvokeRemoteDesktop() {
validKeys := []string{"1", "2", "3", "4", "X"}
toolsDir := filepath.Join("C:\\TechFlow_Go", "tools_portable")
_ = os.MkdirAll(toolsDir, 0755)

for {
core.ShowBanner()
fmt.Println("\n\033[44;37m 🖥️  ESCRITORIO REMOTO Y SOPORTE (EJECUTABLES PORTABLES) \033[0m")
fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")
fmt.Println("  \033[36m[1] RUSTDESK PORTABLE          \033[0m - Descargar/ejecutar cliente portable sin instalar")
fmt.Println("  \033[36m[2] ANYDESK PORTABLE           \033[0m - Descargar/ejecutar AnyDesk.exe portable")
fmt.Println("  \033[36m[3] ASISTENCIA RÁPIDA WIN      \033[0m - Lanzar Quick Assist nativo de Windows")
fmt.Println("  \033[36m[4] CONEXIÓN RDP (MSTSC)       \033[0m - Abrir cliente de Escritorio Remoto Windows")
fmt.Println("")
fmt.Println("  \033[90m⌨️  CONTROL\033[0m")
fmt.Println("  \033[90m---------------------------------------------------------------------------\033[0m")
fmt.Println("  \033[31m[X] VOLVER                     \033[0m - Regresar al Menú Principal")
fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")

opt := core.ReadMenuOption("\n  \033[32m> SELECCIONE:\033[0m", validKeys, "")
if opt == "" {
continue
}
if opt == "X" {
return
}

switch opt {
case "1":
exePath := filepath.Join(toolsDir, "rustdesk-portable.exe")
if _, err := os.Stat(exePath); os.IsNotExist(err) {
fmt.Println("\n  \033[36m[*] Descargando RustDesk Portable oficial desde GitHub...\033[0m")
ps := fmt.Sprintf(`$rel = Invoke-RestMethod "https://api.github.com/repos/rustdesk/rustdesk/releases/latest"; $asset = $rel.assets | Where-Object { $_.name -like "*x86_64.exe" } | Select-Object -First 1; Invoke-WebRequest -Uri $asset.browser_download_url -OutFile "%s"`, exePath)
_, _ = core.RunPowerShellCmd(ps)
}
fmt.Println("  \033[32m[✔] Ejecutando RustDesk Portable...\033[0m")
_ = exec.Command(exePath).Start()
core.PauseEnter("")
case "2":
exePath := filepath.Join(toolsDir, "AnyDesk.exe")
if _, err := os.Stat(exePath); os.IsNotExist(err) {
fmt.Println("\n  \033[36m[*] Descargando AnyDesk Portable oficial...\033[0m")
ps := fmt.Sprintf(`Invoke-WebRequest -Uri "https://download.anydesk.com/AnyDesk.exe" -OutFile "%s"`, exePath)
_, _ = core.RunPowerShellCmd(ps)
}
fmt.Println("  \033[32m[✔] Ejecutando AnyDesk Portable...\033[0m")
_ = exec.Command(exePath).Start()
core.PauseEnter("")
case "3":
_ = exec.Command("quickassist.exe").Start()
case "4":
_ = exec.Command("mstsc.exe").Start()
}
}
}