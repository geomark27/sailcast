package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"

	"github.com/geomark27/sailcast/core"
	"github.com/geomark27/sailcast/providers"
)

const providerName = "aws"

// Provider implementa core.CostProvider para AWS usando Cost Explorer API.
// El cliente subyacente (singleton) vive en client.go.
type Provider struct {
	client *awsClient
	region string
}

// init registra el provider en el registry global.
// El CLI lo activa con: import _ "github.com/geomark27/sailcast/providers/aws"
func init() {
	providers.Register(providerName, func(opts map[string]string) (core.CostProvider, error) {
		// La región se resuelve en getClient con la prioridad correcta:
		// sailcast.yaml > userconfig > "us-east-1"
		region := opts["region"]
		c, err := getClient(context.Background(), region)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", core.ErrInvalidConfig, err)
		}
		return &Provider{client: c, region: region}, nil
	})
}

func (p *Provider) Name() string { return providerName }

// Ping valida credenciales y conectividad con un request mínimo a Cost Explorer.
func (p *Provider) Ping(ctx context.Context) error {
	now := time.Now()
	_, err := p.client.ce.GetCostAndUsage(ctx, &costexplorer.GetCostAndUsageInput{
		TimePeriod: &types.DateInterval{
			Start: aws.String(now.AddDate(0, 0, -1).Format("2006-01-02")),
			End:   aws.String(now.Format("2006-01-02")),
		},
		Granularity: types.GranularityDaily,
		Metrics:     []string{"BlendedCost"},
	})
	if err != nil {
		return fmt.Errorf("%w: %v", core.ErrPingFailed, err)
	}
	return nil
}

// FetchCosts obtiene costos por servicio desde AWS Cost Explorer.
// Agrupa por SERVICE con granularidad diaria.
func (p *Provider) FetchCosts(ctx context.Context, filter core.CostFilter) ([]core.Metric, error) {
	out, err := p.client.ce.GetCostAndUsage(ctx, &costexplorer.GetCostAndUsageInput{
		TimePeriod: &types.DateInterval{
			Start: aws.String(filter.StartDate.Format("2006-01-02")),
			End:   aws.String(filter.EndDate.Format("2006-01-02")),
		},
		Granularity: types.GranularityDaily,
		Metrics:     []string{"BlendedCost"},
		GroupBy: []types.GroupDefinition{
			{Type: types.GroupDefinitionTypeDimension, Key: aws.String("SERVICE")},
		},
	})
	if err != nil {
		return nil, &core.ProviderError{Provider: providerName, Err: err}
	}

	var metrics []core.Metric
	for _, result := range out.ResultsByTime {
		ts, _ := time.Parse("2006-01-02", aws.ToString(result.TimePeriod.Start))
		for _, group := range result.Groups {
			amount := group.Metrics["BlendedCost"]
			metrics = append(metrics, core.Metric{
				Provider:  providerName,
				Service:   group.Keys[0],
				Cost:      parseFloat(aws.ToString(amount.Amount)),
				Currency:  aws.ToString(amount.Unit),
				Timestamp: ts,
				Tags:      map[string]string{},
			})
		}
	}
	return metrics, nil
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}
