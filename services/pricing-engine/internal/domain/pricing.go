package domain

import "math"

// Pricing representa la info financiera de un producto
type Pricing struct {
	SKU             string  `json:"sku"`
	BaseCost        float64 `json:"base_cost"`
	CurrentPrice    float64 `json:"current_price"`
	CompetitorPrice float64 `json:"competitor_price"`
	MinMargin       float64 `json:"min_margin"`
}

// CalculateNewPrice contiene la estrategia "Aggressive Undercut"
func (p *Pricing) CalculateNewPrice() float64 {
	// ESTRATEGIA: Ganar a la competencia por $1.00, pero respetando el margen.
	
	// 1. Objetivo: Ser $1 más barato que el vecino
	targetPrice := p.CompetitorPrice - 1.00

	// 2. Límite Inferior (Piso): Costo + Margen Mínimo
	// Ej: Costo 800 + 10% = 880. No podemos bajar de 880.
	minPrice := p.BaseCost * (1 + p.MinMargin)

	// 3. Decisión
	if targetPrice < minPrice {
		// Si igualar a la competencia nos hace perder dinero, 
		// nos quedamos en nuestro precio mínimo.
		return math.Round(minPrice*100) / 100 // Redondear a 2 decimales
	}

	return math.Round(targetPrice*100) / 100
}