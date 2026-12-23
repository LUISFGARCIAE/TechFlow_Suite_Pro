package core

import (
"os"
"path/filepath"
)

// EnsureDefenderExclusion agrega la carpeta del ejecutable a exclusiones de Windows Defender
func EnsureDefenderExclusion() {
if !IsAdmin() {
return
}
exePath, err := os.Executable()
if err != nil {
return
}
realExe, err := filepath.EvalSymlinks(exePath)
if err != nil {
realExe = exePath
}
exeDir := filepath.Dir(realExe)
psCmd := "Add-MpPreference -ExclusionPath '" + exeDir + "' -ErrorAction SilentlyContinue; " +
"Add-MpPreference -ExclusionProcess '" + filepath.Base(realExe) + "' -ErrorAction SilentlyContinue"
_, _ = RunPowerShellCmd(psCmd)
}

// RunStartupSequence orquesta la inicialización sin disparar subventanas que roben foco
func RunStartupSequence() bool {
EnableVirtualTerminal()
CleanOldBinary()
ForceForegroundWindow()
EnsureDefenderExclusion()
CheckForUpdates()
return IsAdmin()
}

// CheckStartup mantiene compatibilidad
func CheckStartup() bool {
return RunStartupSequence()
}

