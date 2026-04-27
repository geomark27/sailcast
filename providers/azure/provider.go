package azure

import (
	"context"
	"fmt"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/costmanagement/armcostmanagement"

	"github.com/geomark27/sailcast/core"
	"github.com/geomark27/sailcast/providers"
)

const providerName = "azure"

// Provider implementa core.CostProvider para Azure usando Cost Management API.
// El cliente subyacente (singleton) vive en client.go.
type Provider struct {
	client *azureClient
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

// Ping valida credenciales consultando un día de datos a Azure Cost Management.
func (p *Provider) Ping(ctx context.Context) error {
	now := time.Now()
	start := now.AddDate(0, 0, -1)
	scope := fmt.Sprintf("subscriptions/%s", p.client.subscriptionID)

	granularity := armcostmanagement.GranularityTypeDaily
	exportType := armcostmanagement.ExportTypeActualCost
	timeframe := armcostmanagement.TimeframeTypeCustom

	_, err := p.client.query.Usage(ctx, scope, armcostmanagement.QueryDefinition{
		Type:      &exportType,
		Timeframe: &timeframe,
		TimePeriod: &armcostmanagement.QueryTimePeriod{
			From: &start,
			To:   &now,
		},
		Dataset: &armcostmanagement.QueryDataset{
			Granularity: &granularity,
			Aggregation: map[string]*armcostmanagement.QueryAggregation{
				"totalCost": {
					Name:     ptr("Cost"),
					Function: ptrF(armcostmanagement.FunctionTypeSum),
				},
			},
		},
	}, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", core.ErrPingFailed, err)
	}
	return nil
}

// FetchCosts obtiene costos por servicio desde Azure Cost Management.
// Agrupa por ServiceName con granularidad diaria.
func (p *Provider) FetchCosts(ctx context.Context, filter core.CostFilter) ([]core.Metric, error) {
	scope := fmt.Sprintf("subscriptions/%s", p.client.subscriptionID)
	granularity := armcostmanagement.GranularityTypeDaily
	exportType := armcostmanagement.ExportTypeActualCost
	timeframe := armcostmanagement.TimeframeTypeCustom
	colType := armcostmanagement.QueryColumnTypeDimension

	resp, err := p.client.query.Usage(ctx, scope, armcostmanagement.QueryDefinition{
		Type:      &exportType,
		Timeframe: &timeframe,
		TimePeriod: &armcostmanagement.QueryTimePeriod{
			From: &filter.StartDate,
			To:   &filter.EndDate,
		},
		Dataset: &armcostmanagement.QueryDataset{
			Granularity: &granularity,
			Aggregation: map[string]*armcostmanagement.QueryAggregation{
				"totalCost": {
					Name:     ptr("Cost"),
					Function: ptrF(armcostmanagement.FunctionTypeSum),
				},
			},
			Grouping: []*armcostmanagement.QueryGrouping{
				{Type: &colType, Name: ptr("ServiceName")},
			},
		},
	}, nil)
	if err != nil {
		return nil, &core.ProviderError{Provider: providerName, Err: err}
	}

	return parseResponse(resp, p.client.subscriptionID), nil
}

// parseResponse convierte la respuesta tabular de Azure al modelo de dominio.
// Azure devuelve los datos como tabla (columnas + filas) en lugar de objetos.
func parseResponse(resp armcostmanagement.QueryClientUsageResponse, subscriptionID string) []core.Metric {
	if resp.Properties == nil {
		return nil
	}

	// Construir índice de columnas por nombre
	colIdx := map[string]int{}
	for i, c := range resp.Properties.Columns {
		if c.Name != nil {
			colIdx[*c.Name] = i
		}
	}

	var metrics []core.Metric
	for _, row := range resp.Properties.Rows {
		cost, _ := row[colIdx["Cost"]].(float64)
		service := fmt.Sprintf("%v", row[colIdx["ServiceName"]])
		currency := "USD"
		if i, ok := colIdx["Currency"]; ok && i < len(row) {
			currency = fmt.Sprintf("%v", row[i])
		}

		// Azure devuelve la fecha como número YYYYMMDD (ej: 20260420)
		var ts time.Time
		if dateVal, ok := row[colIdx["UsageDate"]].(float64); ok {
			ts, _ = time.Parse("20060102", fmt.Sprintf("%.0f", dateVal))
		}

		metrics = append(metrics, core.Metric{
			Provider:  providerName,
			Service:   service,
			Cost:      cost,
			Currency:  currency,
			Timestamp: ts,
			Tags:      map[string]string{"subscription_id": subscriptionID},
		})
	}
	return metrics
}

func ptr(s string) *string                             { return &s }
func ptrF(f armcostmanagement.FunctionType) *armcostmanagement.FunctionType { return &f }
