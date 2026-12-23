package apps

import (
"bufio"
"fmt"
"os"
"path/filepath"
"regexp"
"sort"
"strconv"
"strings"
"time"

"techflow/pkg/core"
)

type detectedListFile struct {
Path      string
Name      string
FolderTag string
ModTime   time.Time
AppCount  int
IsTable   bool
}

var (
validIDRegex    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+\-]*$`)
multiSpaceRegex = regexp.MustCompile(`\s{2,}`)
)

func readFileLines(path string) ([]string, error) {
f, err := os.Open(path)
if err != nil {
return nil, err
}
defer f.Close()

var lines []string
scanner := bufio.NewScanner(f)
scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
for scanner.Scan() {
lines = append(lines, scanner.Text())
}
return lines, scanner.Err()
}

func isValidWingetID(id string) bool {
if id == "" || len(id) < 3 {
return false
}
upper := strings.ToUpper(id)
if strings.HasPrefix(upper, "ARP\\") || strings.HasPrefix(upper, "MSIX\\") || strings.Contains(id, `\`) {
return false
}
if !validIDRegex.MatchString(id) {
return false
}
return strings.Contains(id, ".")
}

func parsePackageIDs(lines []string) ([]string, bool) {
headerIdx := -1
sepIdx := -1
idStart := -1
idEnd := -1

for i, raw := range lines {
clean := strings.TrimPrefix(raw, "\uFEFF")
trimmed := strings.TrimSpace(clean)
if trimmed == "" {
continue
}
if strings.HasPrefix(trimmed, "------") && i > 0 {
prev := strings.TrimPrefix(lines[i-1], "\uFEFF")
fields := strings.Fields(prev)
hasId := false
for _, f := range fields {
if strings.EqualFold(f, "Id") {
hasId = true
break
}
}
if hasId {
headerIdx = i - 1
sepIdx = i

runes := []rune(prev)
idToken := regexp.MustCompile(`\bId\b`).FindStringIndex(prev)
if idToken != nil {
idStart = len([]rune(prev[:idToken[0]]))
rest := prev[idToken[1]:]
nextCol := regexp.MustCompile(`\S+`).FindStringIndex(rest)
if nextCol != nil {
idEnd = len([]rune(prev[:idToken[1]+nextCol[0]]))
} else {
idEnd = len(runes)
}
}
break
}
}
}

seen := make(map[string]bool)
var ids []string
addID := func(candidate string) {
candidate = strings.TrimSpace(candidate)
if !isValidWingetID(candidate) {
return
}
key := strings.ToLower(candidate)
if !seen[key] {
seen[key] = true
ids = append(ids, candidate)
}
}

// Modo 1: Tabla de `winget list`
if headerIdx >= 0 && sepIdx >= 0 {
for _, raw := range lines[sepIdx+1:] {
clean := strings.TrimPrefix(raw, "\uFEFF")
trimmed := strings.TrimSpace(clean)
if trimmed == "" || strings.HasPrefix(trimmed, "#") {
continue
}

extracted := ""
if idStart >= 0 {
runes := []rune(clean)
if len(runes) > idStart {
end := len(runes)
if idEnd > idStart && idEnd < end {
end = idEnd
}
seg := strings.TrimSpace(string(runes[idStart:end]))
if parts := strings.Fields(seg); len(parts) > 0 {
extracted = parts[0]
}
}
}

if !isValidWingetID(extracted) {
cols := multiSpaceRegex.Split(trimmed, -1)
for _, col := range cols {
tok := strings.TrimSpace(col)
if isValidWingetID(tok) {
extracted = tok
break
}
}
}

addID(extracted)
}
return ids, true
}

// Modo 2: Lista simple estricta (solo IDs reales de winget, descarta archivos de texto/reportes)
nonEmpty := 0
for _, raw := range lines {
line := strings.TrimSpace(strings.TrimPrefix(raw, "\uFEFF"))
if line == "" || strings.HasPrefix(line, "#") {
continue
}
nonEmpty++
fields := strings.Fields(line)
if len(fields) != 1 {
continue
}
if isValidWingetID(fields[0]) {
key := strings.ToLower(fields[0])
if !seen[key] {
seen[key] = true
ids = append(ids, fields[0])
}
}
}

// Solo se acepta como lista simple si al menos el 70% de sus líneas son IDs válidos
if nonEmpty == 0 || float64(len(ids))/float64(nonEmpty) < 0.7 {
return nil, false
}

return ids, false
}

func findImportableLists() []detectedListFile {
home, _ := os.UserHomeDir()
cwd, _ := os.Getwd()

searchDirs := []struct {
Tag string
Dir string
}{
{"Escritorio", filepath.Join(home, "Desktop")},
{"Descargas", filepath.Join(home, "Downloads")},
{"Documentos", filepath.Join(home, "Documents")},
{"Carpeta actual", cwd},
}

seen := make(map[string]bool)
var found []detectedListFile

for _, s := range searchDirs {
if s.Dir == "" {
continue
}
entries, err := os.ReadDir(s.Dir)
if err != nil {
continue
}
for _, e := range entries {
if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".txt") {
continue
}
full := filepath.Join(s.Dir, e.Name())
abs, err := filepath.Abs(full)
if err != nil {
abs = full
}
key := strings.ToLower(abs)
if seen[key] {
continue
}
seen[key] = true

info, err := e.Info()
if err != nil || info.Size() == 0 {
continue
}

lines, err := readFileLines(abs)
if err != nil {
continue
}

ids, isTable := parsePackageIDs(lines)
if len(ids) == 0 {
continue
}

found = append(found, detectedListFile{
Path:      abs,
Name:      e.Name(),
FolderTag: s.Tag,
ModTime:   info.ModTime(),
AppCount:  len(ids),
IsTable:   isTable,
})
}
}

sort.Slice(found, func(i, j int) bool {
if found[i].IsTable != found[j].IsTable {
return found[i].IsTable
}
return found[i].ModTime.After(found[j].ModTime)
})

return found
}

// ImportAndInstallFromFile detecta solo listas .txt compatibles o permite ingresar ruta manual
func ImportAndInstallFromFile() {
reader := bufio.NewReader(os.Stdin)
candidates := findImportableLists()
var pathInput string

fmt.Println("\n \033[36m[*] Buscando listas compatibles de Winget en Escritorio, Descargas, Documentos y carpeta actual...\033[0m")

if len(candidates) > 0 {
fmt.Printf(" \033[32m[✔] Se encontraron %d lista(s) compatible(s):\033[0m\n\n", len(candidates))
limit := len(candidates)
if limit > 15 {
limit = 15
}
for i := 0; i < limit; i++ {
c := candidates[i]
tipo := "Lista"
if c.IsTable {
tipo = "Tabla"
}
fmt.Printf("   [%2d] \033[32m★\033[0m %-36s \033[90m(%d apps · %s · %s · %s)\033[0m\n",
i+1, c.Name, c.AppCount, tipo, c.FolderTag, c.ModTime.Format("2006-01-02 15:04"))
}
fmt.Println("\n   [M] Ingresar ruta manual")
fmt.Println("   [X] Cancelar")

fmt.Print("\n > SELECCIONE un archivo (número, M o X): ")
sel, _ := reader.ReadString('\n')
sel = strings.TrimSpace(sel)

switch strings.ToUpper(sel) {
case "", "X":
fmt.Println(" \033[33m[!] Operacion cancelada.\033[0m")
return
case "M":
fmt.Print("\nIngresa la ruta del archivo .txt con IDs de winget: ")
raw, _ := reader.ReadString('\n')
pathInput = strings.Trim(strings.TrimSpace(raw), `"`)
default:
idx, err := strconv.Atoi(sel)
if err != nil || idx < 1 || idx > limit {
fmt.Println(" \033[31m[!] Opcion no valida.\033[0m")
return
}
pathInput = candidates[idx-1].Path
}
} else {
fmt.Println(" \033[33m[!] No se detectaron listas compatibles de Winget.\033[0m")
fmt.Print("\nIngresa la ruta del archivo .txt con IDs de winget (ENTER para cancelar): ")
raw, _ := reader.ReadString('\n')
pathInput = strings.Trim(strings.TrimSpace(raw), `"`)
}

if pathInput == "" {
fmt.Println("[!] Operacion cancelada.")
return
}

lines, err := readFileLines(pathInput)
if err != nil {
fmt.Printf("[!] No se pudo abrir el archivo: %v\n", err)
core.LogAction("APPS", fmt.Sprintf("Error abriendo lista %s: %v", pathInput, err))
return
}

ids, isTable := parsePackageIDs(lines)
if len(ids) == 0 {
fmt.Println("[!] El archivo no contiene IDs validos de Winget.")
return
}

formato := "Lista simple (1 ID por linea)"
if isTable {
formato = "Tabla winget list (IDs extraidos automaticamente)"
}

fmt.Printf("\n[*] Archivo: %s\n", pathInput)
fmt.Printf("[*] Formato detectado: %s\n", formato)
fmt.Printf("[*] Aplicaciones validas encontradas: %d\n", len(ids))

preview := len(ids)
if preview > 10 {
preview = 10
}
fmt.Println(" \033[90mVista previa:\033[0m")
for i := 0; i < preview; i++ {
fmt.Printf("   • %s\n", ids[i])
}
if len(ids) > preview {
fmt.Printf("   ... y %d mas\n", len(ids)-preview)
}

if core.ReadMenuOption("\n ¿Iniciar instalacion de estos paquetes? (S/N):", []string{"S", "N"}, "N") != "S" {
fmt.Println(" \033[33m[!] Importacion cancelada por el usuario.\033[0m")
return
}

core.LogAction("APPS", fmt.Sprintf("Importacion iniciada: %d apps desde %s", len(ids), pathInput))

startTime := time.Now()
okCount := 0
failCount := 0
total := len(ids)

for i, id := range ids {
pct := int(float64(i+1) / float64(total) * 100)
filled := pct / 5
if filled > 20 {
filled = 20
}
bar := strings.Repeat("█", filled) + strings.Repeat("░", 20-filled)
fmt.Printf("\n\033[36m[%d/%d - %3d%%]\033[0m [\033[32m%s\033[0m] Procesando \033[1m%s\033[0m\n", i+1, total, pct, bar, id)

if InvokeSmartInstall(id, id, "") {
okCount++
} else {
failCount++
}
}

elapsed := time.Since(startTime).Round(time.Second)
rate := 0
if total > 0 {
rate = int(float64(okCount) / float64(total) * 100)
}
resFilled := rate / 5
if resFilled > 20 {
resFilled = 20
}
resBar := strings.Repeat("█", resFilled) + strings.Repeat("░", 20-resFilled)

fmt.Println("\n  \033[32m╔════════════════════════════════════════════════════════════╗\033[0m")
fmt.Println("  \033[32m║\033[0m  📊 \033[1mRESUMEN FINAL DE IMPORTACIÓN\033[0m                           \033[32m║\033[0m")
fmt.Println("  \033[32m╠════════════════════════════════════════════════════════════╣\033[0m")
fmt.Printf("  \033[32m║\033[0m  ✅ Exitosas / Al día : \033[32m%-4d\033[0m  ❌ Fallidas : \033[31m%-4d\033[0m           \033[32m║\033[0m\n", okCount, failCount)
fmt.Printf("  \033[32m║\033[0m  📦 Total procesadas  : \033[1m%-4d\033[0m  ⏱  Tiempo   : \033[36m%-10s\033[0m     \033[32m║\033[0m\n", total, elapsed.String())
fmt.Printf("  \033[32m║\033[0m  📈 Tasa de éxito     : [\033[32m%s\033[0m] %3d%%        \033[32m║\033[0m\n", resBar, rate)
fmt.Println("  \033[32m╚════════════════════════════════════════════════════════════╝\033[0m")

core.LogAction("APPS", fmt.Sprintf("Importacion finalizada: %d ok, %d fallidas, %s", okCount, failCount, elapsed))
}