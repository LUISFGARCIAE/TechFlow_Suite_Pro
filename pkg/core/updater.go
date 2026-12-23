package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// ApplySelfUpdate descarga el nuevo binario y reemplaza el actual en caliente con progreso en español
func ApplySelfUpdate(downloadURL string) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("no se pudo obtener la ruta del ejecutable: %w", err)
	}
	realExePath, err := filepath.EvalSymlinks(exePath)
	if err != nil {
		realExePath = exePath
	}

	exeDir := filepath.Dir(realExePath)
	newExePath := filepath.Join(exeDir, "TechFlow_Pro.exe.new")
	oldExePath := filepath.Join(exeDir, "TechFlow_Pro.exe.old")

	fmt.Println("\n  \033[36m[*] Iniciando descarga de la nueva versión de TechFlow Suite Pro...\033[0m")
	resp, err := http.Get(downloadURL)
	if err != nil {
		return fmt.Errorf("error de conexión al descargar actualización: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("el servidor respondió con estado %d (%s)", resp.StatusCode, resp.Status)
	}

	out, err := os.Create(newExePath)
	if err != nil {
		return fmt.Errorf("no se pudo crear el archivo temporal: %w", err)
	}

	fmt.Println("  \033[36m[*] Guardando archivo de actualización...\033[0m")
	written, err := io.Copy(out, resp.Body)
	out.Close()
	if err != nil {
		return fmt.Errorf("error al escribir el binario descargado: %w", err)
	}
	fmt.Printf("  \033[32m[✔] Descarga completada (%.2f MB).\033[0m\n", float64(written)/(1024*1024))

	fmt.Println("  \033[36m[*] Aplicando reemplazo de versión...\033[0m")
	_ = os.Remove(oldExePath)

	if err := os.Rename(realExePath, oldExePath); err != nil {
		return fmt.Errorf("fallo al desplazar el binario actual: %w", err)
	}

	if err := os.Rename(newExePath, realExePath); err != nil {
		_ = os.Rename(oldExePath, realExePath)
		return fmt.Errorf("fallo al posicionar el nuevo binario: %w", err)
	}

	fmt.Println("  \033[32m[✔] Actualización aplicada. Reiniciando TechFlow Suite Pro...\033[0m")
	cmd := exec.Command("cmd.exe", "/c", "start", "", realExePath)
	cmd.Dir = exeDir
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x00000010, // CREATE_NEW_CONSOLE: desacopla completamente del proceso padre
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("error al arrancar la nueva versión: %w", err)
	}

	time.Sleep(400 * time.Millisecond)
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

// CurrentVersion define la versión actual compilada de TechFlow Suite Pro
const CurrentVersion = "v8.0.0"

type githubRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// CheckForUpdates consulta el último release en GitHub y ofrece actualizar en español
func CheckForUpdates() {
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get("https://api.github.com/repos/LUISFGARCIAE/TechFlow_Suite_Pro/releases/latest")
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return
	}

	if rel.TagName == "" || strings.EqualFold(rel.TagName, CurrentVersion) {
		return
	}

	var exeURL string
	for _, a := range rel.Assets {
		if strings.EqualFold(filepath.Ext(a.Name), ".exe") {
			exeURL = a.BrowserDownloadURL
			break
		}
	}
	if exeURL == "" {
		return
	}

	fmt.Printf("\n  \033[33m[!] Nueva versión disponible: %s (actual: %s)\033[0m\n", rel.TagName, CurrentVersion)
	opt := ReadMenuOption("  ¿Deseas descargar e instalar la actualización ahora? (S/N):", []string{"S", "N"}, "N")
	if opt == "S" {
		if err := ApplySelfUpdate(exeURL); err != nil {
			fmt.Printf("\n  \033[31m[!] Error al actualizar: %v\033[0m\n", err)
			PauseEnter("")
		}
	}
}




























