package core

import "context"

// CostProvider es la interfaz que debe implementar cada provider cloud.
// Strategy: AWS, Azure y GCP son intercambiables para el resto del sistema.
type CostProvider interface {
	Name() string
	Ping(ctx context.Context) error
	FetchCosts(ctx context.Context, filter CostFilter) ([]Metric, error)
}

// MetricStore abstrae el motor de persistencia. Repository pattern.
type MetricStore interface {
	Save(ctx context.Context, metrics []Metric) error
	Query(ctx context.Context, filter CostFilter) ([]Metric, error)
}

// CacheLayer abstrae el mecanismo de caché.
type CacheLayer interface {
	Get(ctx context.Context, key string) ([]Metric, bool)
	Set(ctx context.Context, key string, metrics []Metric) error
}

// MetricsExporter serializa métricas al formato de salida. Strategy pattern.
type MetricsExporter interface {
	Export(metrics []Metric) error
}
