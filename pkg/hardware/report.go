package hardware

import (
"fmt"
"os"
"os/exec"
"path/filepath"
"strings"
"time"

"techflow/pkg/core"
)

func runPS(cmd string) string {
out, err := exec.Command("powershell", "-NoProfile", "-Command", cmd).Output()
if err != nil {
return "No disponible"
}
res := strings.TrimSpace(string(out))
if res == "" {
return "Sin datos"
}
return res
}

// ExportTechnicalReport genera un reporte completo de hardware y red en el Escritorio
func ExportTechnicalReport() {
fmt.Println("\n[*] Recopilando informacion del sistema y probando latencia de red...")

desktop := filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
fileName := fmt.Sprintf("Reporte_TechFlow_%s.txt", time.Now().Format("20060102_1504"))
filePath := filepath.Join(desktop, fileName)

osInfo := runPS(`$o = Get-CimInstance Win32_OperatingSystem; "$($o.Caption) ($($o.OSArchitecture)) - Build $($o.BuildNumber)"`)
cpuInfo := runPS(`(Get-CimInstance Win32_Processor | Select-Object -First 1).Name`)
ramInfo := runPS(`$m = Get-CimInstance Win32_ComputerSystem; "{0:N2} GB" -f ($m.TotalPhysicalMemory / 1GB)`)
biosSerial := runPS(`(Get-CimInstance Win32_BIOS).SerialNumber`)
disks := runPS(`Get-PhysicalDisk | Select-Object FriendlyName, MediaType, HealthStatus, @{N='SizeGB';E={[math]::Round($_.Size/1GB,1)}} | Format-Table -AutoSize | Out-String`)
netAdapters := runPS(`Get-NetIPAddress -AddressFamily IPv4 | Where-Object { $_.InterfaceAlias -notlike '*Loopback*' } | Select-Object InterfaceAlias, IPAddress | Format-Table -AutoSize | Out-String`)
pingCF := runPS(`Test-Connection -ComputerName 1.1.1.1 -Count 2 -Quiet`)
pingGG := runPS(`Test-Connection -ComputerName 8.8.8.8 -Count 2 -Quiet`)
freeC := runPS(`$d = Get-PSDrive C; "{0:N2} GB libres de {1:N2} GB" -f ($d.Free/1GB), (($d.Used+$d.Free)/1GB)`)

report := fmt.Sprintf(`====================================================================
  TECH FLOW SUITE PRO v7.7.0 - REPORTE TECNICO DE EQUIPO
====================================================================
Fecha/Hora   : %s
Equipo       : %s
Usuario      : %s
Sistema OS   : %s
CPU          : %s
RAM Total    : %s
Disco C:     : %s
Serial BIOS  : %s

--- TEST RAPIDO DE RED ---
Cloudflare (1.1.1.1) : %s
Google DNS (8.8.8.8) : %s

--- DISCOS FISICOS (SALUD) ---
%s
--- ADAPTADORES DE RED (IPv4) ---
%s
====================================================================
`,
time.Now().Format("2006-01-02 15:04:05"),
os.Getenv("COMPUTERNAME"),
os.Getenv("USERNAME"),
osInfo,
cpuInfo,
ramInfo,
freeC,
biosSerial,
map[bool]string{true: "OK (Respuesta)", false: "SIN RESPUESTA"}[strings.EqualFold(pingCF, "True")],
map[bool]string{true: "OK (Respuesta)", false: "SIN RESPUESTA"}[strings.EqualFold(pingGG, "True")],
strings.TrimSpace(disks),
strings.TrimSpace(netAdapters),
)

if err := os.WriteFile(filePath, []byte(report), 0644); err != nil {
fmt.Printf("[!] Error al guardar el reporte: %v\n", err)
core.LogAction("REPORT", fmt.Sprintf("Error guardando reporte: %v", err))
return
}

fmt.Printf("[OK] Reporte guardado en:\n     %s\n", filePath)
core.LogAction("REPORT", "Reporte exportado: "+filePath)
}
