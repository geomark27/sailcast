package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"github.com/geomark27/sailcast/internal/build"
)

const (
	repoOwner = "geomark27"
	repoName  = "sailcast"
)

type ghRelease struct {
	TagName string    `json:"tag_name"`
	Assets  []ghAsset `json:"assets"`
}

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// LatestVersion consulta GitHub y devuelve el tag de la última release.
func LatestVersion(ctx context.Context) (string, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", repoOwner, repoName)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API respondió %d", resp.StatusCode)
	}

	var r ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", err
	}
	return r.TagName, nil
}

// IsOutdated devuelve true si hay una versión más reciente disponible,
// junto con el tag de esa versión.
func IsOutdated(ctx context.Context) (bool, string, error) {
	latest, err := LatestVersion(ctx)
	if err != nil {
		return false, "", err
	}
	current := build.Version
	if current == "dev" {
		return false, latest, nil
	}
	return latest != current, latest, nil
}

// Update descarga la última versión y reemplaza el binario actual.
func Update(ctx context.Context) error {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", repoOwner, repoName)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var r ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return err
	}

	if build.Version != "dev" && r.TagName == build.Version {
		fmt.Printf("Ya tienes la versión más reciente (%s)\n", build.Version)
		return nil
	}

	assetName := binaryName()
	var downloadURL string
	for _, a := range r.Assets {
		if a.Name == assetName {
			downloadURL = a.BrowserDownloadURL
			break
		}
	}
	if downloadURL == "" {
		return fmt.Errorf("no se encontró binario para %s/%s en la versión %s",
			runtime.GOOS, runtime.GOARCH, r.TagName)
	}

	fmt.Printf("Descargando sailcast %s...\n", r.TagName)

	tmp, err := os.CreateTemp("", "sailcast-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	dlReq, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return err
	}
	dlResp, err := http.DefaultClient.Do(dlReq)
	if err != nil {
		return err
	}
	defer dlResp.Body.Close()

	if _, err := io.Copy(tmp, dlResp.Body); err != nil {
		return err
	}
	tmp.Close()

	currentExe, err := os.Executable()
	if err != nil {
		return err
	}
	currentExe, _ = filepath.Abs(currentExe)

	// Windows no permite sobrescribir un exe en ejecución — renombrar primero.
	if runtime.GOOS == "windows" {
		oldPath := currentExe + ".old"
		os.Remove(oldPath)
		if err := os.Rename(currentExe, oldPath); err != nil {
			return fmt.Errorf("no se pudo renombrar el binario actual: %w", err)
		}
	}

	if err := copyFile(tmp.Name(), currentExe); err != nil {
		return fmt.Errorf("no se pudo reemplazar el binario: %w", err)
	}

	if runtime.GOOS != "windows" {
		os.Chmod(currentExe, 0755)
	}

	fmt.Printf("Actualizado a %s\n", r.TagName)
	if runtime.GOOS == "windows" {
		fmt.Println("Reinicia la terminal para que los cambios tengan efecto.")
	}
	return nil
}

// binaryName devuelve el nombre del asset que el Makefile genera para este OS/arch.
// Debe coincidir con los nombres en dist/ del Makefile.
func binaryName() string {
	name := fmt.Sprintf("sailcast-%s-%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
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
