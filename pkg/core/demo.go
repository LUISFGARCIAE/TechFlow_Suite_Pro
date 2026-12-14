package core

import (
"fmt"
"os"
"strings"
"time"
)

// IsDemoMode indica si el binario arrancó con --demo o TECHFLOW_DEMO=1
var IsDemoMode = detectDemoMode()

func detectDemoMode() bool {
if strings.EqualFold(os.Getenv("TECHFLOW_DEMO"), "1") || strings.EqualFold(os.Getenv("TECHFLOW_DEMO"), "true") {
return true
}
for _, arg := range os.Args[1:] {
if strings.EqualFold(strings.TrimSpace(arg), "--demo") || strings.EqualFold(strings.TrimSpace(arg), "-demo") {
return true
}
}
return false
}

// isSafeReadOnlyCommand permite telemetría real en modo demo y bloquea mutaciones
func isSafeReadOnlyCommand(cmdStr string) bool {
lower := strings.ToLower(cmdStr)
destructiveTokens := []string{
"remove-item", "clear-disk", "format-volume", "new-partition",
"diskpart", "set-itemproperty", "new-itemproperty", "remove-itemproperty",
"reg add", "reg delete", "netsh", "ipconfig /", "sfc ", "dism ",
"chkdsk", "winget", "start-process", "invoke-webrequest", "invoke-restmethod",
"stop-service", "restart-service", "set-service", "new-localuser",
"set-localuser", "remove-localuser", "add-localgroupmember",
"restart-computer", "stop-computer", "powercfg", "cleanmgr", "wevtutil",
}
for _, tok := range destructiveTokens {
if strings.Contains(lower, tok) {
return false
}
}
return true
}

func simulateDemoCommand(cmdStr string) (string, error) {
fmt.Println("\n  \033[33m[MODO DEMO] Simulando ejecución segura (sin cambios en el sistema)...\033[0m")
for i := 1; i <= 4; i++ {
fmt.Printf("\r  \033[36m[%-20s] %d%%\033[0m", strings.Repeat("█", i*5), i*25)
time.Sleep(220 * time.Millisecond)
}
fmt.Println("\n  \033[32m[✔] Simulación completada correctamente.\033[0m")
return "[DEMO] Ejecución simulada exitosamente.", nil
}