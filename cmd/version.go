package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/geomark27/sailcast/internal/build"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Muestra la versión instalada",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Printf("sailcast %s\n", build.Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
