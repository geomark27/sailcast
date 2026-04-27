package cmd

import (
	"fmt"

	"github.com/geomark27/sailcast/providers"
	"github.com/spf13/cobra"
)

var providersCmd = &cobra.Command{
	Use:   "providers",
	Short: "Lista los providers disponibles",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Println("Providers registrados:")
		for _, name := range providers.Available() {
			fmt.Printf("  • %s\n", name)
		}
	},
}

func init() {
	rootCmd.AddCommand(providersCmd)
}
