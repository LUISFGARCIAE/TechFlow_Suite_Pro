package hardware

import (
	"time"
	"strings"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"techflow/pkg/core"
)

func ExportDrivers(destinationDir string) error {
	if destinationDir == "" {
		destinationDir = "C:\\Drivers_Backup"
	}
	_ = os.MkdirAll(destinationDir, 0755)
	fmt.Printf("\n  \033[36m[*] Exportando drivers OEM instalados hacia %s...\033[0m\n", destinationDir)
	cmd := exec.Command("dism", "/online", "/export-driver", fmt.Sprintf("/destination:%s", destinationDir))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func RestoreDrivers(sourceDir string) error {
	absPath, err := filepath.Abs(sourceDir)
	if err != nil {
		return err
	}
	fmt.Printf("\n  \033[36m[*] Inyectando controladores recursivamente desde %s...\033[0m\n", absPath)
	cmd := exec.Command("pnputil", "/add-driver", filepath.Join(absPath, "*.inf"), "/subdirs", "/install")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func InvokeDriverManagement() {
	validKeys := []string{"1", "2", "3", "4", "5", "6", "X"}

	for {
		core.ShowBanner()
		fmt.Println("\n\033[44;37m 💾 GESTIÓN AVANZADA DE CONTROLADORES / DRIVERS \033[0m")
		fmt.Println("\033[36m═════════════════════════════════════════════════════════════════════════════\033[0m")
		fmt.Println("  \033[36m[1] RESPALDAR DRIVERS OEM       \033[0m - Exportar todos a C:\\Drivers_Backup (DISM)")
		fmt.Println("  \033[36m[2] RESTAURAR DESDE CARPETA     \033[0m - Inyección recursiva de .INF (pnputil)")
		fmt.Println("  \033[36m[3] AUDITORÍA DRIVERS TERCEROS  \033[0m - Listar paquetes OEM instalados y versiones")
		fmt.Println("  \033[36m[4] HARDWARE CON ERROR / FALLO  \033[0m - Detectar dispositivos PnP con alertas")
		fmt.Println("  \033[36m[5] ABRIR ADMIN. DISPOSITIVOS   \033[0m - Lanzar consola gráfica (devmgmt.msc)")
		fmt.Println("  \033[36m[6] ACTUALIZAR DRIVERS (WIN)    \033[0m - Buscar e instalar vía Windows Update / PnP")
		fmt.Println("")
		fmt.Println("  \033[90m⌨️  CONTROL\033[0m")
		fmt.Println("  \033[90m---------------------------------------------------------------------------\033[0m")
		fmt.Println("  \033[31m[X] VOLVER                      \033[0m - Regresar al Menú Principal")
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
			if err := ExportDrivers("C:\\Drivers_Backup"); err != nil {
				fmt.Printf("\n  \033[31m[!] Error al exportar drivers: %v\033[0m\n", err)
			} else {
				fmt.Println("\n  \033[32m[✔] Respaldo completado en C:\\Drivers_Backup\033[0m")
			}
			core.PauseEnter("")
		case "2":
			if err := RestoreDrivers("C:\\Drivers_Backup"); err != nil {
				fmt.Printf("\n  \033[31m[!] Error al restaurar drivers: %v\033[0m\n", err)
			} else {
				fmt.Println("\n  \033[32m[✔] Controladores inyectados correctamente.\033[0m")
			}
			core.PauseEnter("")
		case "3":
			fmt.Println("\n  \033[36m[*] Listando controladores OEM de terceros...\033[0m")
			out, _ := core.RunPowerShellCmd("Get-WindowsDriver -Online | Select-Object Driver, ProviderName, ClassName, Version | Format-Table -AutoSize")
			fmt.Println(out)
			core.PauseEnter("")
		case "4":
			fmt.Println("\n  \033[36m[*] Buscando dispositivos con errores o sin controlador...\033[0m")
			out, _ := core.RunPowerShellCmd("$err = Get-PnpDevice | Where-Object { $_.Status -ne 'OK' -and $_.Status -ne 'Unknown' }; if ($err) { $err | Select-Object Status, Class, FriendlyName, InstanceId | Format-Table -AutoSize } else { 'Todos los dispositivos PnP operan correctamente (Status: OK).' }")
			fmt.Println(out)
			core.PauseEnter("")
		case "5":
			fmt.Println("\n  \033[36m[*] Abriendo Administrador de dispositivos...\033[0m")
			if err := exec.Command("mmc.exe", "devmgmt.msc").Start(); err != nil {
				fmt.Printf("  \033[31m[!] Error al abrir devmgmt.msc: %v\033[0m\n", err)
				core.PauseEnter("")
			}
		case "6":
			fmt.Println("\n  \033[36m[*] Escaneando cambios de hardware y buscando actualizaciones en Windows Update...\033[0m")
			_, _ = core.RunPowerShellCmd("pnputil /scan-devices")
			actualizarDriversDobleVia()
			fmt.Println("  \033[32m[✔] Gestión de controladores finalizada.\033[0m")
			core.PauseEnter("")
		}
	}
}


func actualizarDriversDobleVia() {
fmt.Println("\n  \033[36m╔════════════════════════════════════════════════════════════╗\033[0m")
fmt.Println("  \033[36m║\033[0m  💾 \033[1mACTUALIZACIÓN DE CONTROLADORES (DOBLE VÍA)\033[0m             \033[36m║\033[0m")
fmt.Println("  \033[36m╚════════════════════════════════════════════════════════════╝\033[0m")

psScript := `
$ErrorActionPreference = 'Stop'
$found = 0; $installed = 0; $warn = 0; $errCount = 0; $reboot = $false; $motor = 'COM'
$details = @()

pnputil /scan-devices | Out-Null

try {
    $session = New-Object -ComObject Microsoft.Update.Session
    $searcher = $session.CreateUpdateSearcher()
    $result = $searcher.Search("IsInstalled=0 and Type='Driver' and IsHidden=0")
    $found = $result.Updates.Count

    if ($found -gt 0) {
        $toDownload = New-Object -ComObject Microsoft.Update.UpdateColl
        foreach ($u in $result.Updates) {
            if (-not $u.EulaAccepted) { $u.AcceptEula() }
            [void]$toDownload.Add($u)
        }

        $downloader = $session.CreateUpdateDownloader()
        $downloader.Updates = $toDownload
        [void]$downloader.Download()

        $toInstall = New-Object -ComObject Microsoft.Update.UpdateColl
        foreach ($u in $toDownload) {
            if ($u.IsDownloaded) { [void]$toInstall.Add($u) }
        }

        if ($toInstall.Count -gt 0) {
            $installer = $session.CreateUpdateInstaller()
            $installer.Updates = $toInstall
            $instResult = $installer.Install()
            $reboot = [bool]$instResult.RebootRequired

            for ($i = 0; $i -lt $toInstall.Count; $i++) {
                $uRes = $instResult.GetUpdateResult($i)
                $title = $toInstall.Item($i).Title
                if ($uRes.ResultCode -eq 2) { $installed++; $details += "OK|$title" }
                elseif ($uRes.ResultCode -eq 3) { $warn++; $details += "WARN|$title" }
                else { $errCount++; $details += "ERR|$title" }
            }
        } else {
            $errCount = $found
            foreach ($u in $toDownload) { $details += "ERR|No se pudo descargar: $($u.Title)" }
        }
    }
}
catch {
    $motor = 'PSWU'
    if (Get-Module -ListAvailable -Name PSWindowsUpdate) {
        Import-Module PSWindowsUpdate
        $wu = Get-WindowsUpdate -Category "Drivers" -Install -AcceptAll -IgnoreReboot
        $found = @($wu).Count
        foreach ($item in $wu) {
            $installed++
            $details += "OK|$($item.Title)"
        }
    } else {
        $details += "FAIL|$($_.Exception.Message)"
        $errCount = 1
    }
}

Write-Output "META|$motor|$found|$installed|$warn|$errCount|$reboot"
foreach ($d in $details) { Write-Output "ITEM|$d" }
`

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

loop:
for {
select {
case <-done:
break loop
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
stage := "Escaneando hardware PnP"
if pct >= 25 && pct < 60 {
stage = "Buscando controladores"
} else if pct >= 60 {
stage = "Descargando / Instalando"
}
filled := pct / 5
if filled > 20 {
filled = 20
}
bar := strings.Repeat("█", filled) + strings.Repeat("░", 20-filled)
fmt.Printf("\r  \033[36m%s\033[0m [\033[33mDriver\033[0m] %-26s [\033[32m%s\033[0m] %3d%%",
frames[tick%len(frames)], stage, bar, pct)
tick++
}
}

elapsed := time.Since(startTime).Round(time.Second)
fullBar := strings.Repeat("█", 20)
fmt.Printf("\r  \033[32m✔\033[0m [\033[33mDriver\033[0m] %-26s [\033[32m%s\033[0m] 100%%\r\033[K\n", "Proceso finalizado", fullBar)

motor, found, installed, warn, errCount, reboot := "COM", "0", "0", "0", "0", "False"
var items []string

for _, line := range strings.Split(outBuf.String(), "\n") {
line = strings.TrimSpace(strings.ReplaceAll(line, "\r", ""))
if strings.HasPrefix(line, "META|") {
parts := strings.Split(line, "|")
if len(parts) >= 7 {
motor, found, installed, warn, errCount, reboot = parts[1], parts[2], parts[3], parts[4], parts[5], parts[6]
}
} else if strings.HasPrefix(line, "ITEM|") {
items = append(items, strings.TrimPrefix(line, "ITEM|"))
}
}

if len(items) > 0 {
for _, it := range items {
parts := strings.SplitN(it, "|", 2)
status, title := parts[0], ""
if len(parts) == 2 {
title = parts[1]
}
switch status {
case "OK":
fmt.Printf("  \033[32m✔\033[0m [INSTALADO]   %s\n", title)
case "WARN":
fmt.Printf("  \033[33m!\033[0m [ADVERTENCIA] %s\n", title)
default:
fmt.Printf("  \033[31m✖\033[0m [ERROR]       %s\n", title)
}
}
fmt.Println()
}

borderColor := "32"
estadoTexto := "TODO AL DÍA / COMPLETADO"
if errCount != "0" {
borderColor = "33"
estadoTexto = "FINALIZADO CON AVISOS"
} else if found != "0" && installed != "0" {
estadoTexto = "CONTROLADORES ACTUALIZADOS"
}

reinicioTxt := "No requerido"
if strings.EqualFold(reboot, "True") {
reinicioTxt = "SI (recomendado reiniciar)"
}

fmt.Printf("  \033[%sm╔════════════════════════════════════════════════════════════╗\033[0m\n", borderColor)
fmt.Printf("  \033[%sm║\033[0m  📊 \033[1m%-52s\033[0m \033[%sm║\033[0m\n", borderColor, estadoTexto, borderColor)
fmt.Printf("  \033[%sm╠════════════════════════════════════════════════════════════╣\033[0m\n", borderColor)
fmt.Printf("  \033[%sm║\033[0m  🔧 Motor usado : \033[36m%-8s\033[0m  ⏱  Tiempo   : \033[36m%-10s\033[0m     \033[%sm║\033[0m\n", borderColor, motor, elapsed.String(), borderColor)
fmt.Printf("  \033[%sm║\033[0m  🔍 Encontrados : \033[1m%-8s\033[0m  ✅ Instalados: \033[32m%-10s\033[0m   \033[%sm║\033[0m\n", borderColor, found, installed, borderColor)
fmt.Printf("  \033[%sm║\033[0m  ⚠  Avisos      : \033[33m%-8s\033[0m  ❌ Errores  : \033[31m%-10s\033[0m     \033[%sm║\033[0m\n", borderColor, warn, errCount, borderColor)
fmt.Printf("  \033[%sm║\033[0m  🔄 Reinicio    : %-39s \033[%sm║\033[0m\n", borderColor, reinicioTxt, borderColor)
fmt.Printf("  \033[%sm╚════════════════════════════════════════════════════════════╝\033[0m\n", borderColor)
}