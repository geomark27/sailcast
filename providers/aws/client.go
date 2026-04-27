package aws

import (
	"context"
	"fmt"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/sts"

	"github.com/geomark27/sailcast/internal/userconfig"
)

type awsClient struct {
	ce  *costexplorer.Client
	sts *sts.Client
}

var (
	instance *awsClient
	once     sync.Once
	initErr  error
)

// getClient inicializa el singleton la primera vez que se llama.
//
// Prioridad de credenciales:
//  1. ~/.config/sailcast/config.yaml  (sailcast init)
//  2. Variables de entorno (AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)
//  3. ~/.aws/credentials  (aws configure)
//  4. IAM Role / Instance Profile
//
// Prioridad de región:
//  1. sailcast.yaml → providers.aws.options.region
//  2. ~/.config/sailcast/config.yaml → aws.region
//  3. "us-east-1" (default)
func getClient(ctx context.Context, region string) (*awsClient, error) {
	once.Do(func() {
		ucfg, _ := userconfig.Load()

		// Región: sailcast.yaml > userconfig > default
		if region == "" && ucfg != nil && ucfg.AWS.Region != "" {
			region = ucfg.AWS.Region
		}
		if region == "" {
			region = "us-east-1"
		}

		opts := []func(*awsconfig.LoadOptions) error{
			awsconfig.WithRegion(region),
		}

		// Si hay credenciales en userconfig, usarlas directamente.
		// De lo contrario el SDK busca en env vars y ~/.aws/credentials.
		if ucfg != nil && ucfg.AWS.IsConfigured() {
			opts = append(opts, awsconfig.WithCredentialsProvider(
				aws.NewCredentialsCache(
					credentials.NewStaticCredentialsProvider(
						ucfg.AWS.AccessKeyID,
						ucfg.AWS.SecretAccessKey,
						"", // session token — no requerido con keys estáticas
					),
				),
			))
		}

		cfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
		if err != nil {
			initErr = fmt.Errorf("aws: no se pudo cargar la configuración: %w", err)
			return
		}
		instance = &awsClient{
			ce:  costexplorer.NewFromConfig(cfg),
			sts: sts.NewFromConfig(cfg),
		}
	})
	return instance, initErr
}
