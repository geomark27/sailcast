package providers

import "fmt"

// ParseFloat convierte el string de costo que devuelven las APIs cloud a float64.
// Las tres APIs (AWS Cost Explorer, Azure Cost Management, GCP Billing)
// devuelven el monto como string. Esta función es compartida por los 3 providers.
func ParseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}
