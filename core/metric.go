package core

import "time"

// Metric representa una métrica de costo normalizada de cualquier provider cloud.
type Metric struct {
	Provider   string
	Service    string
	ResourceID string
	Cost       float64
	Currency   string
	Timestamp  time.Time
	Tags       map[string]string
}

// CostFilter es un Value Object inmutable que describe el rango y filtros de una consulta.
type CostFilter struct {
	StartDate time.Time
	EndDate   time.Time
	Services  []string          // filtro opcional por servicio
	Tags      map[string]string // filtro opcional por tags
}
