package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/geomark27/sailcast/internal/updater"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "sailcast",
	Short: "CLI multi-cloud para colectar métricas de costo",
	Long:  "SailCast colecta, cachea y exporta métricas de costo de AWS, Azure y GCP desde una sola herramienta.",

	// Después de cada comando verifica si hay una nueva versión disponible.
	// Espera máximo 500ms para no bloquear al usuario.
	PersistentPostRun: func(cmd *cobra.Command, _ []string) {
		if cmd.Name() == "update" || cmd.Name() == "version" {
			return
		}
		ch := make(chan string, 1)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if outdated, latest, err := updater.IsOutdated(ctx); err == nil && outdated {
				ch <- latest
			}
			close(ch)
		}()
		select {
		case latest, ok := <-ch:
			if ok {
				fmt.Fprintf(os.Stderr, "\nNueva versión disponible: %s  →  sailcast update\n", latest)
			}
		case <-time.After(500 * time.Millisecond):
		}
	},
}

// Execute es el punto de entrada del CLI — llamado desde main().
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "sailcast.yaml", "archivo de configuración")
}
