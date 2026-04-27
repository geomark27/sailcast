package azure

import (
	"context"
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/costmanagement/armcostmanagement"

	"github.com/geomark27/sailcast/internal/userconfig"
	"github.com/geomark27/sailcast/providers"
)

// queryAPI abstrae el cliente de Azure Cost Management.
// *armcostmanagement.QueryClient lo satisface implícitamente — DIP aplicado.
type queryAPI interface {
	Usage(ctx context.Context, scope string, parameters armcostmanagement.QueryDefinition, options *armcostmanagement.QueryClientUsageOptions) (armcostmanagement.QueryClientUsageResponse, error)
}

// azureClient depende de la abstracción queryAPI, no del tipo concreto del SDK.
type azureClient struct {
	query          queryAPI
	subscriptionID string
}

var singleton providers.Singleton[*azureClient]

// getClient devuelve la instancia única del cliente Azure.
//
// Prioridad de credenciales:
//  1. ~/.config/sailcast/config.yaml  (sailcast init)
//  2. opts del sailcast.yaml (subscription_id, tenant_id, client_id, client_secret)
func getClient(_ context.Context, opts map[string]string) (*azureClient, error) {
	return singleton.Get(func() (*azureClient, error) {
		ucfg, _ := userconfig.Load()

		// sailcast.yaml tiene prioridad sobre userconfig
		resolve := func(key, fallback string) string {
			if v := opts[key]; v != "" {
				return v
			}
			return fallback
		}

		subscriptionID := resolve("subscription_id", ucfg.Azure.SubscriptionID)
		tenantID := resolve("tenant_id", ucfg.Azure.TenantID)
		clientID := resolve("client_id", ucfg.Azure.ClientID)
		clientSecret := resolve("client_secret", ucfg.Azure.ClientSecret)

		if subscriptionID == "" {
			return nil, fmt.Errorf("azure: subscription_id requerido — ejecuta: sailcast init")
		}
		if tenantID == "" || clientID == "" || clientSecret == "" {
			return nil, fmt.Errorf("azure: credenciales incompletas — ejecuta: sailcast init")
		}

		cred, err := azidentity.NewClientSecretCredential(tenantID, clientID, clientSecret, nil)
		if err != nil {
			return nil, fmt.Errorf("azure: credenciales inválidas: %w", err)
		}

		// *armcostmanagement.QueryClient satisface queryAPI implícitamente.
		client, err := armcostmanagement.NewQueryClient(cred, nil)
		if err != nil {
			return nil, fmt.Errorf("azure: no se pudo crear el cliente: %w", err)
		}

		return &azureClient{
			query:          client,
			subscriptionID: subscriptionID,
		}, nil
	})
}
