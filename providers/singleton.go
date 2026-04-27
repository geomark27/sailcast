package providers

import "sync"

type Singleton[T any] struct {
	mu       sync.Once
	instance T
	err      error
}

// Get devuelve la instancia. Si es la primera llamada ejecuta init y guarda el resultado.
// Las llamadas siguientes devuelven el valor cacheado sin volver a ejecutar init.
func (s *Singleton[T]) Get(init func() (T, error)) (T, error) {
	s.mu.Do(func() {
		s.instance, s.err = init()
	})
	return s.instance, s.err
}
