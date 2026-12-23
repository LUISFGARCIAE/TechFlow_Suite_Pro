package hardware

import (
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
			fmt.Println("  \033[32m[✔] Escaneo PnP completado. Se abrió Windows Update para instalar controladores disponibles.\033[0m")
			core.PauseEnter("")
		}
	}
}


func actualizarDriversDobleVia() {
fmt.Println("\n  \033[36m[*] Iniciando actualización de controladores (Doble Vía)...\033[0m")

psScript := `
$ErrorActionPreference = 'Stop'
Write-Host "[1/3] Reescaneando dispositivos de hardware (pnputil)..." -ForegroundColor Cyan
pnputil /scan-devices | Out-Null

Write-Host "[2/3] Buscando controladores faltantes o actualizables via Windows Update COM..." -ForegroundColor Cyan
try {
    $session = New-Object -ComObject Microsoft.Update.Session
    $searcher = $session.CreateUpdateSearcher()
    $result = $searcher.Search("IsInstalled=0 and Type='Driver' and IsHidden=0")

    if ($result.Updates.Count -eq 0) {
        Write-Host "[OK] No hay controladores pendientes en Windows Update COM." -ForegroundColor Green
        exit 0
    }

    Write-Host ("[*] Se encontraron {0} controlador(es):" -f $result.Updates.Count) -ForegroundColor Yellow
    $toDownload = New-Object -ComObject Microsoft.Update.UpdateColl
    foreach ($u in $result.Updates) {
        Write-Host ("   - {0}" -f $u.Title) -ForegroundColor White
        if (-not $u.EulaAccepted) { $u.AcceptEula() }
        [void]$toDownload.Add($u)
    }

    Write-Host "[3/3] Descargando controladores..." -ForegroundColor Cyan
    $downloader = $session.CreateUpdateDownloader()
    $downloader.Updates = $toDownload
    $dlResult = $downloader.Download()
    Write-Host ("   Resultado descarga: Code {0}" -f $dlResult.ResultCode) -ForegroundColor Gray

    $toInstall = New-Object -ComObject Microsoft.Update.UpdateColl
    foreach ($u in $toDownload) {
        if ($u.IsDownloaded) { [void]$toInstall.Add($u) }
    }

    if ($toInstall.Count -eq 0) {
        Write-Host "[!] Ningun controlador pudo descargarse. Revisa tu conexion a internet." -ForegroundColor Yellow
        exit 1
    }

    Write-Host ("[*] Instalando {0} controlador(es)..." -f $toInstall.Count) -ForegroundColor Cyan
    $installer = $session.CreateUpdateInstaller()
    $installer.Updates = $toInstall
    $instResult = $installer.Install()

    for ($i = 0; $i -lt $toInstall.Count; $i++) {
        $uRes = $instResult.GetUpdateResult($i)
        $status = switch ($uRes.ResultCode) {
            2 { "INSTALADO" }
            3 { "INSTALADO CON ADVERTENCIAS" }
            4 { "ERROR" }
            default { "CODIGO $($uRes.ResultCode)" }
        }
        $color = if ($uRes.ResultCode -eq 2) { "Green" } else { "Yellow" }
        Write-Host ("   [{0}] {1}" -f $status, $toInstall.Item($i).Title) -ForegroundColor $color
    }

    if ($instResult.RebootRequired) {
        Write-Host "[!] Se requiere reiniciar el equipo para completar la instalacion." -ForegroundColor Yellow
    } else {
        Write-Host "[OK] Proceso de drivers finalizado sin necesidad de reinicio." -ForegroundColor Green
    }
    exit 0
}
catch {
    Write-Host ("[!] Fallo la Via 1 (COM): {0}" -f $_.Exception.Message) -ForegroundColor Yellow
    Write-Host "[*] Intentando Via 2 (PSWindowsUpdate)..." -ForegroundColor Cyan
    if (Get-Module -ListAvailable -Name PSWindowsUpdate) {
        Import-Module PSWindowsUpdate
        Get-WindowsUpdate -Category "Drivers" -Install -AcceptAll -IgnoreReboot
        exit 0
    } else {
        Write-Host "[!] PSWindowsUpdate no esta instalado. Ejecuta en PowerShell Admin: Install-Module PSWindowsUpdate -Force" -ForegroundColor Red
        exit 1
    }
}
`

cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", psScript)
cmd.Stdout = os.Stdout
cmd.Stderr = os.Stderr
cmd.Stdin = os.Stdin

if err := cmd.Run(); err != nil {
fmt.Printf("\n  \033[31m[!] El proceso terminó con error: %v\033[0m\n", err)
}
}