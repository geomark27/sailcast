package providers

import (
	"context"
	"fmt"

	"github.com/geomark27/sailcast/core"
)

// CachedProvider es un Decorator: añade caché a cualquier CostProvider sin modificarlo.
// Implementa el patrón cache-aside: primero busca en caché; si no hay, llama al provider real.
type CachedProvider struct {
	inner core.CostProvider
	cache core.CacheLayer
}

func NewCachedProvider(p core.CostProvider, c core.CacheLayer) *CachedProvider {
	return &CachedProvider{inner: p, cache: c}
}

func (cp *CachedProvider) Name() string { return cp.inner.Name() }

func (cp *CachedProvider) Ping(ctx context.Context) error { return cp.inner.Ping(ctx) }

func (cp *CachedProvider) FetchCosts(ctx context.Context, filter core.CostFilter) ([]core.Metric, error) {
	key := fmt.Sprintf("%s:%s:%s",
		cp.inner.Name(),
		filter.StartDate.Format("2006-01-02"),
		filter.EndDate.Format("2006-01-02"),
	)

	if metrics, ok := cp.cache.Get(ctx, key); ok {
		return metrics, nil
	}

	metrics, err := cp.inner.FetchCosts(ctx, filter)
	if err != nil {
		return nil, err
	}

	_ = cp.cache.Set(ctx, key, metrics) // error de caché no es fatal
	return metrics, nil
}
