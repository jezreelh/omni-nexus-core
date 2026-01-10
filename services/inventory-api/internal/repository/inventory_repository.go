package repository

import (
	"database/sql"
	"errors"
	"github.com/jezreelh/omni-nexus-core/inventory/internal/domain"
)

// Definimos la interfaz (Contrato)
type InventoryRepository interface {
	GetAll() ([]domain.Inventory, error)
	DecreaseStock(sku string, quantity int) (int, error)
}

// Implementación concreta con SQL
type inventoryRepo struct {
	db *sql.DB
}

// Constructor
func NewInventoryRepo(db *sql.DB) InventoryRepository {
	return &inventoryRepo{db: db}
}

func (r *inventoryRepo) GetAll() ([]domain.Inventory, error) {
	rows, err := r.db.Query("SELECT sku, quantity, last_updated FROM inventory")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.Inventory
	for rows.Next() {
		var i domain.Inventory
		if err := rows.Scan(&i.SKU, &i.Quantity, &i.LastUpdated); err != nil {
			continue
		}
		items = append(items, i)
	}
	return items, nil
}

func (r *inventoryRepo) DecreaseStock(sku string, quantity int) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	query := `
		UPDATE inventory 
		SET quantity = quantity - $1, last_updated = NOW()
		WHERE sku = $2 AND quantity >= $1
		RETURNING quantity`

	var newQuantity int
	err = tx.QueryRow(query, quantity, sku).Scan(&newQuantity)

	if err != nil {
		if err == sql.ErrNoRows {
			return 0, errors.New("insufficient_stock")
		}
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return newQuantity, nil
}