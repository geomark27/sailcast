package cmd

import (
	"context"
	"time"

	"github.com/spf13/cobra"

	"github.com/geomark27/sailcast/internal/updater"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Actualiza sailcast a la última versión disponible",
	RunE: func(_ *cobra.Command, _ []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		return updater.Update(ctx)
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}
