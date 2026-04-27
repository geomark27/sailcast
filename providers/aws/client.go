package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/sts"

	"github.com/geomark27/sailcast/internal/userconfig"
	"github.com/geomark27/sailcast/providers"
)

// costAPI abstrae el cliente de AWS Cost Explorer.
// *costexplorer.Client lo satisface implícitamente — DIP aplicado.
// En tests se puede inyectar un mock sin tocar el Provider.
type costAPI interface {
	GetCostAndUsage(ctx context.Context, params *costexplorer.GetCostAndUsageInput, optFns ...func(*costexplorer.Options)) (*costexplorer.GetCostAndUsageOutput, error)
}

// stsAPI abstrae el cliente de AWS STS (usado en Ping).
type stsAPI interface {
	GetCallerIdentity(ctx context.Context, params *sts.GetCallerIdentityInput, optFns ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error)
}

// awsClient depende de abstracciones (costAPI, stsAPI), no de tipos concretos del SDK.
type awsClient struct {
	ce  costAPI
	sts stsAPI
}

var singleton providers.Singleton[*awsClient]

// getClient devuelve la instancia única del cliente AWS.
//
// Prioridad de credenciales:
//  1. ~/.config/sailcast/config.yaml  (sailcast init)
//  2. Variables de entorno            (AWS_ACCESS_KEY_ID / AWS_SECRET_ACCESS_KEY)
//  3. ~/.aws/credentials              (aws configure)
//  4. IAM Role / Instance Profile
//
// Prioridad de región:
//  1. sailcast.yaml → providers.aws.options.region
//  2. ~/.config/sailcast/config.yaml → aws.region
//  3. "us-east-1" (default)
func getClient(ctx context.Context, region string) (*awsClient, error) {
	return singleton.Get(func() (*awsClient, error) {
		ucfg, _ := userconfig.Load()

		if region == "" && ucfg != nil && ucfg.AWS.Region != "" {
			region = ucfg.AWS.Region
		}
		if region == "" {
			region = "us-east-1"
		}

		opts := []func(*awsconfig.LoadOptions) error{
			awsconfig.WithRegion(region),
		}

		if ucfg != nil && ucfg.AWS.IsConfigured() {
			opts = append(opts, awsconfig.WithCredentialsProvider(
				aws.NewCredentialsCache(
					credentials.NewStaticCredentialsProvider(
						ucfg.AWS.AccessKeyID,
						ucfg.AWS.SecretAccessKey,
						"",
					),
				),
			))
		}

		cfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
		if err != nil {
			return nil, fmt.Errorf("aws: no se pudo cargar la configuración: %w", err)
		}

		// *costexplorer.Client satisface costAPI implícitamente (duck typing).
		// *sts.Client satisface stsAPI implícitamente.
		return &awsClient{
			ce:  costexplorer.NewFromConfig(cfg),
			sts: sts.NewFromConfig(cfg),
		}, nil
	})
}
