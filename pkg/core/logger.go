package core

import (
"fmt"
"os"
"path/filepath"
"sync"
"time"
)

var logMu sync.Mutex

// LogAction guarda una entrada con marca de tiempo en logs/techflow_YYYYMMDD.log
func LogAction(module, action string) {
logMu.Lock()
defer logMu.Unlock()

exePath, err := os.Executable()
if err != nil {
return
}
logDir := filepath.Join(filepath.Dir(exePath), "logs")
if err := os.MkdirAll(logDir, 0755); err != nil {
return
}

logFile := filepath.Join(logDir, fmt.Sprintf("techflow_%s.log", time.Now().Format("20060102")))
f, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
if err != nil {
return
}
defer f.Close()

timestamp := time.Now().Format("2006-01-02 15:04:05")
fmt.Fprintf(f, "[%s] [%s] %s\n", timestamp, module, action)
}
