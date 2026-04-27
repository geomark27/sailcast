package installer

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/geomark27/sailcast/internal/build"
)

// InstallPath devuelve la ruta esperada del binario instalado según el OS.
func InstallPath() (string, error) {
	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			return "", fmt.Errorf("variable LOCALAPPDATA no definida")
		}
		return filepath.Join(base, "Programs", "sailcast", "sailcast.exe"), nil
	default: // linux, darwin
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "bin", "sailcast"), nil
	}
}

// IsInstalled devuelve true si el ejecutable actual ya está en la ruta de instalación.
func IsInstalled() bool {
	// Builds de desarrollo nunca se auto-instalan.
	if build.Version == "dev" {
		return true
	}
	installPath, err := InstallPath()
	if err != nil {
		return true
	}
	current, err := os.Executable()
	if err != nil {
		return true
	}
	currentAbs, _ := filepath.Abs(current)
	installAbs, _ := filepath.Abs(installPath)
	return currentAbs == installAbs
}

// Install copia el ejecutable actual a la ruta de instalación.
func Install() error {
	installPath, err := InstallPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(installPath), 0755); err != nil {
		return fmt.Errorf("no se pudo crear el directorio de instalación: %w", err)
	}

	current, err := os.Executable()
	if err != nil {
		return fmt.Errorf("no se pudo determinar el ejecutable actual: %w", err)
	}

	if err := copyFile(current, installPath); err != nil {
		return fmt.Errorf("no se pudo copiar el binario: %w", err)
	}

	if runtime.GOOS != "windows" {
		if err := os.Chmod(installPath, 0755); err != nil {
			return fmt.Errorf("no se pudo asignar permisos: %w", err)
		}
	}

	return nil
}

// PathHint devuelve las instrucciones para agregar el directorio de instalación al PATH.
func PathHint() string {
	installPath, _ := InstallPath()
	dir := filepath.Dir(installPath)
	switch runtime.GOOS {
	case "windows":
		return fmt.Sprintf("Agrega al PATH: %s\n(Panel de control → Variables de entorno)", dir)
	case "darwin":
		return fmt.Sprintf("Agrega a ~/.zshrc:\n  export PATH=\"%s:$PATH\"", dir)
	default:
		return fmt.Sprintf("Agrega a ~/.bashrc o ~/.zshrc:\n  export PATH=\"%s:$PATH\"", dir)
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
