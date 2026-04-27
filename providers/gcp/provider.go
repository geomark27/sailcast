package gcp

import (
	"context"
	"fmt"

	"github.com/geomark27/sailcast/core"
	"github.com/geomark27/sailcast/providers"
)

const providerName = "gcp"

// Provider implementa core.CostProvider para GCP usando Cloud Billing API.
// El cliente subyacente (singleton) vive en client.go.
type Provider struct {
	client *gcpClient
}

func init() {
	providers.Register(providerName, func(opts map[string]string) (core.CostProvider, error) {
		c, err := getClient(context.Background(), opts)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", core.ErrInvalidConfig, err)
		}
		return &Provider{client: c}, nil
	})
}

func (p *Provider) Name() string { return providerName }

// Ping verifica que el proyecto existe y tiene billing habilitado.
func (p *Provider) Ping(ctx context.Context) error {
	info, err := p.client.billing.GetProjectBillingInfo(ctx, p.client.projectID)
	if err != nil {
		return fmt.Errorf("%w: %v", core.ErrPingFailed, err)
	}
	if !info.BillingEnabled {
		return fmt.Errorf("%w: el proyecto %s no tiene billing habilitado",
			core.ErrPingFailed, p.client.projectID)
	}
	return nil
}

// FetchCosts obtiene costos de GCP.
//
// NOTA: GCP no expone una API directa de costos históricos equivalente a
// AWS Cost Explorer o Azure Cost Management. La forma recomendada es exportar
// los datos de billing a BigQuery y consultarlos desde ahí.
//
// Pasos para habilitar el export:
//  1. Consola GCP → Billing → Billing export → BigQuery export
//  2. Selecciona un dataset de BigQuery
//  3. Consulta la tabla: SELECT service.description, cost, currency, usage_start_time
//     FROM `<proyecto>.<dataset>.gcp_billing_export_v1_*`
//     WHERE DATE(usage_start_time) BETWEEN @start AND @end
//
// Esta implementación devuelve la cuenta de billing del proyecto como métrica
// informativa hasta que se integre BigQuery.
func (p *Provider) FetchCosts(ctx context.Context, filter core.CostFilter) ([]core.Metric, error) {
	info, err := p.client.billing.GetProjectBillingInfo(ctx, p.client.projectID)
	if err != nil {
		return nil, &core.ProviderError{Provider: providerName, Err: err}
	}

	if !info.BillingEnabled {
		return nil, &core.ProviderError{
			Provider: providerName,
			Err:      fmt.Errorf("el proyecto no tiene billing habilitado"),
		}
	}

	// Placeholder hasta integrar BigQuery export.
	// Devuelve una métrica informativa con la cuenta de billing asociada.
	return []core.Metric{
		{
			Provider:  providerName,
			Service:   "Cloud Billing",
			Cost:      0,
			Currency:  "USD",
			Timestamp: filter.StartDate,
			Tags: map[string]string{
				"project_id":           p.client.projectID,
				"billing_account_name": info.BillingAccountName,
				"note":                 "integra BigQuery export para costos reales",
			},
		},
	}, nil
}
