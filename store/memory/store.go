package memory

import (
	"context"
	"sync"

	"github.com/geomark27/sailcast/core"
)

// Store es una implementación in-memory de core.MetricStore.
// Útil para tests y modo local sin infraestructura externa.
type Store struct {
	mu      sync.RWMutex
	metrics []core.Metric
}

func New() *Store { return &Store{} }

func (s *Store) Save(_ context.Context, metrics []core.Metric) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.metrics = append(s.metrics, metrics...)
	return nil
}

func (s *Store) Query(_ context.Context, filter core.CostFilter) ([]core.Metric, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []core.Metric
	for _, m := range s.metrics {
		after := m.Timestamp.Equal(filter.StartDate) || m.Timestamp.After(filter.StartDate)
		before := m.Timestamp.Before(filter.EndDate)
		if after && before {
			result = append(result, m)
		}
	}
	return result, nil
}
