package gcp

import (
	"context"
	"fmt"

	"google.golang.org/api/cloudbilling/v1"
	"google.golang.org/api/option"

	"github.com/geomark27/sailcast/internal/userconfig"
	"github.com/geomark27/sailcast/providers"
)

// billingService abstrae las operaciones que usamos de la GCP Billing API.
// Permite inyectar un mock en tests sin tocar el Provider — DIP aplicado.
type billingService interface {
	GetProjectBillingInfo(ctx context.Context, projectID string) (*cloudbilling.ProjectBillingInfo, error)
}

// gcpBillingWrapper adapta el cliente REST de GCP a nuestra interfaz.
// *cloudbilling.ProjectsService no cumple billingService directamente
// porque usa el patrón builder (.Context(ctx).Do()), así que lo envolvemos.
type gcpBillingWrapper struct {
	projects *cloudbilling.ProjectsService
}

func (w *gcpBillingWrapper) GetProjectBillingInfo(ctx context.Context, projectID string) (*cloudbilling.ProjectBillingInfo, error) {
	return w.projects.GetBillingInfo("projects/" + projectID).Context(ctx).Do()
}

// gcpClient depende de la abstracción billingService, no del tipo concreto del SDK.
type gcpClient struct {
	billing   billingService
	projectID string
}

var singleton providers.Singleton[*gcpClient]

// getClient devuelve la instancia única del cliente GCP.
//
// Prioridad de credenciales:
//  1. ~/.config/sailcast/config.yaml → gcp.credentials_file  (sailcast init)
//  2. sailcast.yaml → providers.gcp.options.credentials_file
//  3. Variable de entorno GOOGLE_APPLICATION_CREDENTIALS
func getClient(ctx context.Context, opts map[string]string) (*gcpClient, error) {
	return singleton.Get(func() (*gcpClient, error) {
		ucfg, _ := userconfig.Load()

		resolve := func(key, fallback string) string {
			if v := opts[key]; v != "" {
				return v
			}
			return fallback
		}

		projectID := resolve("project_id", ucfg.GCP.ProjectID)
		credFile := resolve("credentials_file", ucfg.GCP.CredentialsFile)

		if projectID == "" {
			return nil, fmt.Errorf("gcp: project_id requerido — ejecuta: sailcast init")
		}

		var clientOpts []option.ClientOption
		if credFile != "" {
			clientOpts = append(clientOpts, option.WithCredentialsFile(credFile))
		}
		// Si no hay credFile, el SDK usa GOOGLE_APPLICATION_CREDENTIALS o ADC automáticamente.

		svc, err := cloudbilling.NewService(ctx, clientOpts...)
		if err != nil {
			return nil, fmt.Errorf("gcp: no se pudo crear el cliente: %w", err)
		}

		return &gcpClient{
			billing:   &gcpBillingWrapper{projects: svc.Projects},
			projectID: projectID,
		}, nil
	})
}
