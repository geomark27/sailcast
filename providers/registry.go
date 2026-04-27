package providers

import (
	"fmt"
	"sync"

	"github.com/geomark27/sailcast/core"
)

// Factory construye un CostProvider a partir de sus opciones de configuración.
type Factory func(options map[string]string) (core.CostProvider, error)

var (
	mu       sync.RWMutex
	registry = make(map[string]Factory)
)

// Register registra un provider. Cada provider llama a esto desde su init().
func Register(name string, f Factory) {
	mu.Lock()
	defer mu.Unlock()
	registry[name] = f
}

// Build instancia un provider por nombre usando su Factory registrada.
func Build(name string, options map[string]string) (core.CostProvider, error) {
	mu.RLock()
	f, ok := registry[name]
	mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: %s", core.ErrProviderNotFound, name)
	}
	return f(options)
}

// Available devuelve los nombres de todos los providers registrados.
func Available() []string {
	mu.RLock()
	defer mu.RUnlock()
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	return names
}
