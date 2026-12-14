package hardware

import (
"fmt"
"os"
"path/filepath"
"strings"
"syscall"
"techflow/pkg/core"
"time"
"unsafe"
)

var (
kernel32               = syscall.NewLazyDLL("kernel32.dll")
procGlobalMemoryStatus = kernel32.NewProc("GlobalMemoryStatusEx")
procGetSystemPower     = kernel32.NewProc("GetSystemPowerStatus")
)

type memorystatusex struct {
dwLength                uint32
dwMemoryLoad            uint32
ullTotalPhys            uint64
ullAvailPhys            uint64
ullTotalPageFile        uint64
ullAvailPageFile        uint64
ullTotalVirtual         uint64
ullAvailVirtual         uint64
ullAvailExtendedVirtual uint64
}

type systemPowerStatus struct {
ACLineStatus        byte
BatteryFlag         byte
BatteryLifePercent  byte
SystemStatusFlag    byte
BatteryLifeTime     uint32
BatteryFullLifeTime uint32
}

func ShowSystemInfo() {
core.ClearScreen()
core.ShowBanner()
fmt.Println("\n\033[32m📊 INFORMACIÓN TÉCNICA COMPLETA Y CAPACIDAD DE UPGRADE\033[0m")
fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")

var report strings.Builder
report.WriteString("=================================================================\r\n")
report.WriteString("TECHFLOW SUITE PRO v7.0 - REPORTE TECNICO DE HARDWARE Y UPGRADE\r\n")
report.WriteString(fmt.Sprintf("FECHA: %s\r\n", time.Now().Format("2006-01-02 15:04:05")))
report.WriteString("=================================================================\r\n\r\n")

var mem memorystatusex
mem.dwLength = uint32(unsafe.Sizeof(mem))
r1, _, _ := procGlobalMemoryStatus.Call(uintptr(unsafe.Pointer(&mem)))
if r1 != 0 {
totalGB := float64(mem.ullTotalPhys) / (1024 * 1024 * 1024)
availGB := float64(mem.ullAvailPhys) / (1024 * 1024 * 1024)
usedGB := totalGB - availGB
fmt.Printf("  \033[36m[MEMORIA RAM]\033[0m    🧠 Total: \033[32m%.2f GB\033[0m | En uso: \033[33m%.2f GB\033[0m | Libre: \033[32m%.2f GB\033[0m (Carga: %d%%)\n",
totalGB, usedGB, availGB, mem.dwMemoryLoad)
report.WriteString(fmt.Sprintf("  [MEMORIA RAM]\r\n    • Total: %.2f GB | En uso: %.2f GB | Libre: %.2f GB (Carga: %d%%)\r\n\r\n",
totalGB, usedGB, availGB, mem.dwMemoryLoad))
}

fmt.Println("\n \033[33m[+] Consultando procesador, placa base, BIOS, ranuras RAM y discos físicos...\033[0m")

psScript := `
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$cpu = Get-CimInstance Win32_Processor -ErrorAction SilentlyContinue | Select-Object -First 1
if ($cpu) {
    Write-Output "  [PROCESADOR]"
    Write-Output "    • $($cpu.Name.Trim()) ($($cpu.NumberOfCores) núcleos / $($cpu.NumberOfLogicalProcessors) hilos)"
    Write-Output ""
}

$mb = Get-CimInstance Win32_BaseBoard -ErrorAction SilentlyContinue
$bios = Get-CimInstance Win32_BIOS -ErrorAction SilentlyContinue
Write-Output "  [PLACA BASE Y BIOS]"
if ($mb) {
    Write-Output "    • Fabricante / Modelo : $($mb.Manufacturer) | $($mb.Product)"
} else {
    Write-Output "    • No disponible"
}
if ($bios) {
    $bDate = if ($bios.ReleaseDate) { $bios.ReleaseDate.ToString("yyyy-MM-dd") } else { "N/A" }
    Write-Output "    • BIOS                : $($bios.SMBIOSBIOSVersion) ($bDate)"
}

Write-Output ""
Write-Output "  [CAPACIDAD DE UPGRADE - RAM]"
$memArr = Get-CimInstance Win32_PhysicalMemoryArray -ErrorAction SilentlyContinue
$mems = @(Get-CimInstance Win32_PhysicalMemory -ErrorAction SilentlyContinue)
$totalSlots = 0
$maxCapGB = 0
foreach ($arr in $memArr) {
    if ($arr.MemoryDevices) { $totalSlots += [int]$arr.MemoryDevices }
    if ($arr.MaxCapacityEx) { $maxCapGB += [math]::Round($arr.MaxCapacityEx / 1MB, 0) }
    elseif ($arr.MaxCapacity) { $maxCapGB += [math]::Round($arr.MaxCapacity / 1MB, 0) }
}
$usedSlots = $mems.Count
$freeSlots = [math]::Max(0, $totalSlots - $usedSlots)
Write-Output "    • Máximo soportado    : $maxCapGB GB (según placa base / DMI)"
Write-Output "    • Ranuras (Slots)     : $totalSlots totales | $usedSlots ocupadas | $freeSlots libres"

$typeMap = @{ 20="DDR"; 21="DDR2"; 24="DDR3"; 26="DDR4"; 34="DDR5" }
foreach ($m in $mems) {
    $capGB = [math]::Round($m.Capacity / 1GB, 0)
    $mType = if ($typeMap.ContainsKey([int]$m.SMBIOSMemoryType)) { $typeMap[[int]$m.SMBIOSMemoryType] } else { "DDR/Otro" }
    $speed = if ($m.ConfiguredClockSpeed) { "$($m.ConfiguredClockSpeed) MHz" } elseif ($m.Speed) { "$($m.Speed) MHz" } else { "N/A" }
    Write-Output "    • [$($m.DeviceLocator)] $capGB GB | $mType | $speed"
}

Write-Output ""
Write-Output "  [ALMACENAMIENTO (DISCOS FÍSICOS)]"
$disks = Get-PhysicalDisk -ErrorAction SilentlyContinue
if ($disks) {
    foreach ($d in $disks) {
        $sizeGB = [math]::Round($d.Size / 1GB, 0)
        Write-Output "    • $($d.FriendlyName) | $sizeGB GB | $($d.MediaType) | Bus: $($d.BusType) | Salud: $($d.HealthStatus)"
    }
} else {
    Write-Output "    • No se pudieron listar los discos físicos."
}
`
out, err := core.RunPowerShellCmd(psScript)
if err != nil {
fmt.Printf("  \033[31m[✘] Error al consultar hardware adicional: %v\033[0m\n", err)
report.WriteString(fmt.Sprintf("  [ERROR] %v\r\n", err))
} else {
fmt.Println(out)
report.WriteString(strings.ReplaceAll(out, "\n", "\r\n"))
}

fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")

saveOpt := core.ReadMenuOption("\n  ¿Guardar este reporte en el Escritorio (.txt)? (S/N):", []string{"S", "N"}, "N")
if saveOpt == "S" {
userProfile := os.Getenv("USERPROFILE")
desktopDir := filepath.Join(userProfile, "Desktop")
if _, statErr := os.Stat(desktopDir); os.IsNotExist(statErr) {
desktopDir = userProfile
}
fileName := fmt.Sprintf("Reporte_Hardware_%s.txt", time.Now().Format("20060102_150405"))
fullPath := filepath.Join(desktopDir, fileName)

if writeErr := os.WriteFile(fullPath, []byte(report.String()), 0644); writeErr != nil {
fmt.Printf("  \033[31m[✘] No se pudo guardar el archivo: %v\033[0m\n", writeErr)
} else {
fmt.Printf("  \033[32m[✔] Reporte guardado en: %s\033[0m\n", fullPath)
}
core.PauseEnter("")
}
}

func ShowBatteryHealth() {
core.ClearScreen()
core.ShowBanner()
fmt.Println("\n\033[32m🔋 ESTADO DE LA BATERÍA, DESGASTE Y ALIMENTACIÓN ACPI\033[0m")
fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")

var power systemPowerStatus
r, _, _ := procGetSystemPower.Call(uintptr(unsafe.Pointer(&power)))
hasBattery := true
if r != 0 {
acStatus := "⚡ Desconectado (Modo Batería)"
if power.ACLineStatus == 1 {
acStatus = "🔌 Conectado a la Corriente Eléctrica"
}

if power.BatteryFlag == 128 || power.BatteryLifePercent == 255 {
hasBattery = false
fmt.Printf("  \033[36m[ALIMENTACIÓN]\033[0m   %s\n", acStatus)
fmt.Println("  \033[33m[DETECCIÓN]\033[0m      🖥️ Equipo de escritorio o sin módulo de batería ACPI presente.")
} else {
fmt.Printf("  \033[36m[ALIMENTACIÓN]\033[0m   %s\n", acStatus)
fmt.Printf("  \033[36m[NIVEL CARGA]\033[0m    🔋 \033[32m%d%%\033[0m de capacidad actual disponible\n", power.BatteryLifePercent)
}
}

if hasBattery {
fmt.Println("\n \033[33m[+] Consultando capacidad de diseño, desgaste real y ciclos...\033[0m")
psBat := `
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$static = Get-CimInstance -Namespace root/wmi -ClassName BatteryStaticData -ErrorAction SilentlyContinue | Select-Object -First 1
$full   = Get-CimInstance -Namespace root/wmi -ClassName BatteryFullChargedCapacity -ErrorAction SilentlyContinue | Select-Object -First 1
$cycle  = Get-CimInstance -Namespace root/wmi -ClassName BatteryCycleCount -ErrorAction SilentlyContinue | Select-Object -First 1

if ($static -and $full -and $static.DesignedCapacity -gt 0) {
    $design = [double]$static.DesignedCapacity
    $actual = [double]$full.FullChargedCapacity
    $health = [math]::Round(($actual / $design) * 100, 1)
    $wear   = [math]::Round(100 - $health, 1)
    $estado = if ($health -ge 80) { "Óptima" } elseif ($health -ge 60) { "Desgaste moderado" } else { "Requiere reemplazo" }
    Write-Output "  [CAPACIDAD DISEÑO]  $design mWh"
    Write-Output "  [CARGA COMPLETA]    $actual mWh"
    Write-Output "  [SALUD REAL]        $health% (Desgaste: $wear%)"
    Write-Output "  [DIAGNÓSTICO]       $estado"
} else {
    Write-Output "  [AVISO]             La BIOS no expone datos de desgaste por WMI en este equipo."
}

if ($cycle -and $cycle.CycleCount -gt 0) {
    Write-Output "  [CICLOS DE CARGA]   $($cycle.CycleCount) ciclos registrados"
}
`
out, err := core.RunPowerShellCmd(psBat)
if err == nil && strings.TrimSpace(out) != "" {
fmt.Println(out)
}
}

fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")
if hasBattery {
gen := core.ReadMenuOption("\n  ¿Generar reporte oficial HTML (powercfg /batteryreport) en el Escritorio? (S/N):", []string{"S", "N"}, "N")
if gen == "S" {
userProfile := os.Getenv("USERPROFILE")
desktopDir := filepath.Join(userProfile, "Desktop")
if _, statErr := os.Stat(desktopDir); os.IsNotExist(statErr) {
desktopDir = userProfile
}
outFile := filepath.Join(desktopDir, fmt.Sprintf("BatteryReport_%s.html", time.Now().Format("20060102_150405")))
_, err := core.RunPowerShellCmd(fmt.Sprintf(`powercfg /batteryreport /output "%s"`, outFile))
if err != nil {
fmt.Printf("  \033[31m[✘] No se pudo generar el reporte: %v\033[0m\n", err)
} else {
fmt.Printf("  \033[32m[✔] Reporte generado en: %s\033[0m\n", outFile)
}
core.PauseEnter("")
return
}
}
core.PauseEnter("")
}

func ShowTemperatures() {
core.ClearScreen()
core.ShowBanner()
fmt.Println("\n\033[32m🌡️ MONITOREO TÉRMICO DE SENSORES ACPI / WMI Y FRECUENCIA CPU\033[0m")
fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")

psTemp := `
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$temps = @(Get-CimInstance -Namespace root/wmi -ClassName MSAcpi_ThermalZoneTemperature -ErrorAction SilentlyContinue)
if ($temps.Count -gt 0) {
    Write-Output "  [SENSORES TÉRMICOS ACPI]"
    $i = 1
    foreach ($t in $temps) {
        $c = [math]::Round(($t.CurrentTemperature - 2732) / 10, 1)
        Write-Output "    • Sensor #$i : $c °C"
        $i++
    }
} else {
    Write-Output "  [SENSORES TÉRMICOS]"
    Write-Output "    • Sensores OEM reservados o no expuestos por la BIOS del equipo."
}

$cpu = Get-CimInstance Win32_Processor -ErrorAction SilentlyContinue | Select-Object -First 1
if ($cpu) {
    $cur = [double]$cpu.CurrentClockSpeed
    $max = [double]$cpu.MaxClockSpeed
    $pct = if ($max -gt 0) { [math]::Round(($cur / $max) * 100, 0) } else { 0 }
    Write-Output ""
    Write-Output "  [FRECUENCIA DE PROCESADOR (CONTROL DE THROTTLING)]"
    Write-Output "    • Velocidad actual / máx : $cur MHz / $max MHz ($pct%)"
    if ($cpu.LoadPercentage -ne $null) {
        Write-Output "    • Carga actual de CPU    : $($cpu.LoadPercentage)%"
    }
}
`
out, err := core.RunPowerShellCmd(psTemp)
if err == nil && strings.TrimSpace(out) != "" {
fmt.Println(out)
} else {
fmt.Println("  \033[33m[AVISO]\033[0m          No se pudieron leer sensores térmicos ni frecuencia de CPU.")
}

fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")
core.PauseEnter("")
}