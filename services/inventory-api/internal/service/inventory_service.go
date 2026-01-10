package service

import (
	"log"
	"github.com/jezreelh/omni-nexus-core/inventory/internal/domain"
	"github.com/jezreelh/omni-nexus-core/inventory/internal/event" // <--- IMPORTANTE
	"github.com/jezreelh/omni-nexus-core/inventory/internal/repository"
)

type InventoryService interface {
	GetInventory() ([]domain.Inventory, error)
	ProcessOrder(sku string, quantity int) (int, error)
}

type inventoryService struct {
	repo     repository.InventoryRepository
	publisher event.EventSender // <--- Nuevo ingrediente
}

// Constructor actualizado: Ahora pide un Publisher
func NewInventoryService(repo repository.InventoryRepository, pub event.EventSender) InventoryService {
	return &inventoryService{
		repo:      repo,
		publisher: pub,
	}
}

func (s *inventoryService) GetInventory() ([]domain.Inventory, error) {
	return s.repo.GetAll()
}

func (s *inventoryService) ProcessOrder(sku string, quantity int) (int, error) {
	// 1. Lógica Transaccional (DB)
	newStock, err := s.repo.DecreaseStock(sku, quantity)
	if err != nil {
		return 0, err
	}

	// 2. Fire and Forget (RabbitMQ)
	// Si falla el evento, NO cancelamos la venta (solo logueamos el error).
	// En un sistema enterprise real, usaríamos "Outbox Pattern" aquí, pero para MVP esto basta.
	go func() {
		err := s.publisher.PublishOrderCreated(sku, quantity)
		if err != nil {
			log.Printf("⚠️ Error enviando evento a RabbitMQ: %v", err)
		}
	}()

	return newStock, nil
}