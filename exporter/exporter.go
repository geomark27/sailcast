package exporter

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/geomark27/sailcast/core"
)

// New devuelve el exporter para el formato indicado.
// Formatos soportados: stdout (default), json, prometheus.
func New(format string) core.MetricsExporter {
	switch format {
	case "json":
		return &jsonExporter{}
	case "prometheus":
		return &prometheusExporter{}
	default:
		return &stdoutExporter{}
	}
}

// --- stdout ---

type stdoutExporter struct{}

func (e *stdoutExporter) Export(metrics []core.Metric) error {
	if len(metrics) == 0 {
		fmt.Println("(sin métricas)")
		return nil
	}
	fmt.Printf("%-10s %-30s %12s %8s\n", "PROVIDER", "SERVICE", "COST", "CURRENCY")
	fmt.Println(strings.Repeat("-", 66))
	for _, m := range metrics {
		fmt.Printf("%-10s %-30s %12.4f %8s\n", m.Provider, m.Service, m.Cost, m.Currency)
	}
	return nil
}

// --- json ---

type jsonExporter struct{}

func (e *jsonExporter) Export(metrics []core.Metric) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(metrics)
}

// --- prometheus ---

type prometheusExporter struct{}

func (e *prometheusExporter) Export(metrics []core.Metric) error {
	fmt.Println("# HELP sailcast_cost_usd Costo en USD por servicio y provider")
	fmt.Println("# TYPE sailcast_cost_usd gauge")
	for _, m := range metrics {
		fmt.Printf("sailcast_cost_usd{provider=%q,service=%q} %.4f\n",
			m.Provider, m.Service, m.Cost)
	}
	return nil
}
