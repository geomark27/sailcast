package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/geomark27/sailcast/config"
	"github.com/geomark27/sailcast/core"
	"github.com/geomark27/sailcast/exporter"
	"github.com/geomark27/sailcast/providers"
	"github.com/geomark27/sailcast/store/memory"

	// Activa el auto-registro de cada provider via su init().
	_ "github.com/geomark27/sailcast/providers/aws"
	_ "github.com/geomark27/sailcast/providers/azure"
	_ "github.com/geomark27/sailcast/providers/gcp"
)

var (
	flagProviders string
	flagDays      int
	flagExporter  string
)

var collectCmd = &cobra.Command{
	Use:   "collect",
	Short: "Colecta métricas de costo de los providers habilitados",
	RunE:  runCollect,
}

func init() {
	collectCmd.Flags().StringVar(&flagProviders, "providers", "", "providers a usar (csv): aws,azure,gcp")
	collectCmd.Flags().IntVar(&flagDays, "days", 30, "días de historial a colectar")
	collectCmd.Flags().StringVar(&flagExporter, "exporter", "", "formato de salida: stdout|json|prometheus")
	rootCmd.AddCommand(collectCmd)
}

func runCollect(_ *cobra.Command, _ []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return err
	}

	// Determinar qué providers usar: flag > config
	enabled := cfg.EnabledProviders()
	if flagProviders != "" {
		enabled = strings.Split(flagProviders, ",")
	}

	filter := core.CostFilter{
		StartDate: time.Now().AddDate(0, 0, -flagDays),
		EndDate:   time.Now(),
	}

	store := memory.New()

	format := flagExporter
	if format == "" && len(cfg.Exporters) > 0 {
		format = cfg.Exporters[0]
	}
	exp := exporter.New(format)

	ctx := context.Background()

	for _, name := range enabled {
		opts := cfg.ProviderOptions(name)
		p, err := providers.Build(name, opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warn: %v\n", err)
			continue
		}

		fmt.Printf("→ %s: ping...\n", name)
		if err := p.Ping(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "warn: %s ping falló: %v\n", name, err)
			continue
		}

		fmt.Printf("→ %s: fetch costs (%d días)...\n", name, flagDays)
		metrics, err := p.FetchCosts(ctx, filter)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warn: %s fetch falló: %v\n", name, err)
			continue
		}

		if err := store.Save(ctx, metrics); err != nil {
			return err
		}
		fmt.Printf("→ %s: %d métricas recolectadas\n", name, len(metrics))
	}

	all, _ := store.Query(ctx, filter)
	return exp.Export(all)
}
