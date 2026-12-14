package core

import (
	"strings"
	"encoding/hex"
	"crypto/sha256"
"fmt"
"io"
"net/http"
"os"
"os/exec"
"path/filepath"
)

// ApplySelfUpdate descarga el nuevo binario y reemplaza el actual en caliente
func ApplySelfUpdate(downloadURL string) error {
exePath, err := os.Executable()
if err != nil {
return err
}
realExePath, err := filepath.EvalSymlinks(exePath)
if err != nil {
realExePath = exePath
}

exeDir := filepath.Dir(realExePath)
newExePath := filepath.Join(exeDir, "TechFlow_Pro.exe.new")
oldExePath := filepath.Join(exeDir, "TechFlow_Pro.exe.old")

resp, err := http.Get(downloadURL)
if err != nil {
return fmt.Errorf("error al descargar actualización: %w", err)
}
defer resp.Body.Close()

if resp.StatusCode != http.StatusOK {
return fmt.Errorf("el servidor respondió con estado %d (%s)", resp.StatusCode, resp.Status)
}

out, err := os.Create(newExePath)
if err != nil {
return fmt.Errorf("no se pudo crear archivo temporal: %w", err)
}
_, err = io.Copy(out, resp.Body)
out.Close()
if err != nil {
return fmt.Errorf("error al escribir binario: %w", err)
}

_ = os.Remove(oldExePath)

if err := os.Rename(realExePath, oldExePath); err != nil {
return fmt.Errorf("fallo al desplazar binario actual: %w", err)
}

if err := os.Rename(newExePath, realExePath); err != nil {
_ = os.Rename(oldExePath, realExePath)
return fmt.Errorf("fallo al posicionar nuevo binario: %w", err)
}

cmd := exec.Command(realExePath)
if err := cmd.Start(); err != nil {
return fmt.Errorf("error al arrancar la nueva versión: %w", err)
}

os.Exit(0)
return nil
}

// CleanOldBinary elimina residuos de TechFlow_Pro.exe.old tras reiniciar
func CleanOldBinary() {
exePath, err := os.Executable()
if err != nil {
return
}
realExePath, err := filepath.EvalSymlinks(exePath)
if err != nil {
realExePath = exePath
}
oldFile := filepath.Join(filepath.Dir(realExePath), "TechFlow_Pro.exe.old")
if _, err := os.Stat(oldFile); err == nil {
_ = os.Remove(oldFile)
}
}

// VerifyFileSHA256 valida que el hash SHA256 del archivo descargado coincida con el esperado
func VerifyFileSHA256(filePath, expectedHash string) (bool, error) {
data, err := os.ReadFile(filePath)
if err != nil {
return false, err
}
sum := sha256.Sum256(data)
actual := strings.ToUpper(hex.EncodeToString(sum[:]))
return actual == strings.ToUpper(strings.TrimSpace(expectedHash)), nil
}

