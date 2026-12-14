package devtools

import (
"fmt"
"io"
"net/http"
"os"
"os/exec"
"path/filepath"
"techflow/pkg/core"
)

var toolsMap = map[string]string{
"1":  "procexp64.exe",
"2":  "autoruns64.exe",
"3":  "procmon64.exe",
"4":  "tcpview64.exe",
"5":  "RAMMap64.exe",
"6":  "vmmap64.exe",
"7":  "disk2vhd64.exe",
"8":  "winobj64.exe",
"9":  "sigcheck64.exe",
"10": "sdelete64.exe",
"11": "AccessEnum.exe",
}

func downloadFile(url string, destPath string) error {
out, err := os.Create(destPath)
if err != nil {
return err
}
defer out.Close()

resp, err := http.Get(url)
if err != nil {
return err
}
defer resp.Body.Close()

if resp.StatusCode != http.StatusOK {
return fmt.Errorf("error al descargar: codigo HTTP %d", resp.StatusCode)
}

_, err = io.Copy(out, resp.Body)
return err
}

// InvokeSysinternalsKit replica la opción [U] con las 11 herramientas
func InvokeSysinternalsKit() {
toolsDir := filepath.Join(os.Getenv("SystemDrive")+`\`, "TechFlow_Tools")
_ = os.MkdirAll(toolsDir, 0755)

for {
core.ShowBanner()
fmt.Println("\n \033[36m🛠️ SYSINTERNALS KIT - 11 HERRAMIENTAS PRO\033[0m")
fmt.Println(" -----------------------------------------------------------------------------")
fmt.Println(" 🔍 [1]  PROCEXP     - Process Explorer (gestor de procesos avanzado)")
fmt.Println(" 🚀 [2]  AUTORUNS   - Programas de inicio, servicios, drivers")
fmt.Println(" 📊 [3]  PROCMON    - Monitor en vivo de archivos, registro y red")
fmt.Println(" 🌐 [4]  TCPVIEW    - Conexiones de red abiertas")
fmt.Println(" 🧠 [5]  RAMMAP     - Analisis detallado de memoria fisica")
fmt.Println(" 📋 [6]  VMMAP      - Mapa de memoria virtual por proceso")
fmt.Println(" 💿 [7]  DISK2VHD   - Convierte disco fisico a VHD (virtualizacion)")
fmt.Println(" 🔧 [8]  WINOBJ     - Explorador de objetos del kernel")
fmt.Println(" ✅ [9]  SIGCHECK   - Verifica firmas digitales")
fmt.Println(" 🗑️ [10] SDELETE    - Borrado seguro de archivos")
fmt.Println(" 🔐 [11] ACCESSENUM - Examina permisos de carpetas y archivos")
fmt.Println("\n \033[90m⌨️ CONTROL\033[0m")
fmt.Println(" \033[31m-------------------\033[0m")
fmt.Println(" \033[31m❌ [X] VOLVER AL MENU PRINCIPAL\033[0m")

opt := core.ReadMenuOption("\n > SELECCIONE (1-11 o X):", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "X"}, "")
if opt == "X" {
break
}

toolName, exists := toolsMap[opt]
if !exists {
continue
}

targetPath := filepath.Join(toolsDir, toolName)
if _, err := os.Stat(targetPath); os.IsNotExist(err) {
fmt.Printf("\n\033[33m[+] Descargando %s desde live.sysinternals.com...\033[0m\n", toolName)
url := "https://live.sysinternals.com/" + toolName
if err := downloadFile(url, targetPath); err != nil {
fmt.Printf("\033[31m[✘] Error al descargar: %v\033[0m\n", err)
core.PauseEnter("")
continue
}
fmt.Println("\033[32m[✔] Descargado correctamente.\033[0m")
}

fmt.Printf("\033[32m[+] Ejecutando %s...\033[0m\n", toolName)
cmd := exec.Command(targetPath)
_ = cmd.Start()
core.PauseEnter("ENTER para volver al menu")
}
}
