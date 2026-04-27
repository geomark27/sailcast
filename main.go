package main

import (
	"fmt"
	"os"

	"github.com/geomark27/sailcast/cmd"
	"github.com/geomark27/sailcast/internal/installer"
)

func main() {
	// En la primera ejecución (binario descargado de Releases),
	// el instalador copia el binario al PATH del usuario automáticamente.
	// Los builds locales (version == "dev") no se auto-instalan.
	if !installer.IsInstalled() {
		if err := installer.Install(); err != nil {
			fmt.Fprintf(os.Stderr, "warn: instalación automática falló: %v\n", err)
		} else {
			path, _ := installer.InstallPath()
			fmt.Printf("SailCast instalado en: %s\n\n", path)
			fmt.Println(installer.PathHint())
			fmt.Println()
		}
	}

	cmd.Execute()
}
