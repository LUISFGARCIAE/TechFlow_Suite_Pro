package apps

import (
"bufio"
"fmt"
"os"
"strings"

"techflow/pkg/core"
)

// ImportAndInstallFromFile lee una lista .txt (un ID de winget por linea) y los instala
func ImportAndInstallFromFile() {
reader := bufio.NewReader(os.Stdin)
fmt.Print("\nIngresa la ruta del archivo .txt con IDs de winget (ej. C:\\Users\\admin\\Desktop\\apps.txt): ")
pathInput, _ := reader.ReadString('\n')
pathInput = strings.Trim(strings.TrimSpace(pathInput), `"`)

if pathInput == "" {
fmt.Println("[!] Operacion cancelada.")
return
}

f, err := os.Open(pathInput)
if err != nil {
fmt.Printf("[!] No se pudo abrir el archivo: %v\n", err)
core.LogAction("APPS", fmt.Sprintf("Error abriendo lista %s: %v", pathInput, err))
return
}
defer f.Close()

var ids []string
scanner := bufio.NewScanner(f)
for scanner.Scan() {
line := strings.TrimSpace(scanner.Text())
if line == "" || strings.HasPrefix(line, "#") {
continue
}
ids = append(ids, line)
}

if len(ids) == 0 {
fmt.Println("[!] El archivo no contiene IDs validos.")
return
}

fmt.Printf("\n[*] Se encontraron %d aplicaciones para instalar.\n", len(ids))
core.LogAction("APPS", fmt.Sprintf("Importacion iniciada: %d apps desde %s", len(ids), pathInput))

for i, id := range ids {
fmt.Printf("\n[%d/%d] Instalando: %s\n", i+1, len(ids), id)
InvokeSmartInstall(id, id, "")
}

fmt.Println("\n[OK] Proceso de importacion finalizado.")
core.LogAction("APPS", "Importacion finalizada")
}
