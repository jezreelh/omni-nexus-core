package domain

import "time"

// Inventory: El objeto puro de negocio
type Inventory struct {
	SKU         string    `json:"sku"`
	Quantity    int       `json:"quantity"`
	LastUpdated time.Time `json:"last_updated"`
}

// OrderRequest: Lo que necesitamos para vender
type OrderRequest struct {
	SKU      string `json:"sku" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,gt=0"`
}