package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/jezreelh/omni-nexus-core/inventory/internal/domain"
	"github.com/jezreelh/omni-nexus-core/inventory/internal/service"
)

type InventoryHandler struct {
	service service.InventoryService
}

func NewInventoryHandler(svc service.InventoryService) *InventoryHandler {
	return &InventoryHandler{service: svc}
}

func (h *InventoryHandler) GetInventory(c *gin.Context) {
	items, err := h.service.GetInventory()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *InventoryHandler) CreateOrder(c *gin.Context) {
	var order domain.OrderRequest
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	newStock, err := h.service.ProcessOrder(order.SKU, order.Quantity)
	if err != nil {
		if err.Error() == "insufficient_stock" {
			c.JSON(http.StatusConflict, gin.H{"error": "Stock insuficiente"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error processing order"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Venta exitosa",
		"sku": order.SKU,
		"remaining_stock": newStock,
	})
}