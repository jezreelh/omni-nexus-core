package service

import (
	"github.com/jezreelh/omni-nexus-core/inventory/internal/domain"
	"github.com/jezreelh/omni-nexus-core/inventory/internal/repository"
)

type InventoryService interface {
	GetInventory() ([]domain.Inventory, error)
	ProcessOrder(sku string, quantity int) (int, error)
}

type inventoryService struct {
	repo repository.InventoryRepository
}

func NewInventoryService(repo repository.InventoryRepository) InventoryService {
	return &inventoryService{repo: repo}
}

func (s *inventoryService) GetInventory() ([]domain.Inventory, error) {
	return s.repo.GetAll()
}

func (s *inventoryService) ProcessOrder(sku string, quantity int) (int, error) {
	// Aquí podríamos agregar reglas extra (ej: "No vender más de 5 unidades por persona")
	return s.repo.DecreaseStock(sku, quantity)
}