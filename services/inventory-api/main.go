package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

// Inventory: Lo que tenemos en el almacén
type Inventory struct {
	SKU         string    `json:"sku"`
	Quantity    int       `json:"quantity"`
	LastUpdated time.Time `json:"last_updated"`
}

// OrderRequest: Lo que el cliente nos envía para comprar
type OrderRequest struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

func main() {
	// 1. CONEXIÓN (Asegúrate de que el puerto sea el tuyo, ej: 5435 o 5432)
	connStr := "postgres://admin:password123@127.0.0.1:5435/omninexus?sslmode=disable"
	
	var err error
	db, err = sql.Open("pgx", connStr)
	if err != nil {
		log.Fatalf("❌ Error configuración DB: %v", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatalf("❌ No hay conexión a DB: %v", err)
	}
	
	r := gin.Default()

	// RUTAS
	r.GET("/inventory", getInventory)
	r.POST("/orders", createOrder) // <--- ¡NUEVA RUTA!

	log.Println("🚀 Servidor corriendo en http://localhost:8080")
	r.Run(":8080")
}

// getInventory: Lista todos los productos
func getInventory(c *gin.Context) {
	rows, err := db.Query("SELECT sku, quantity, last_updated FROM inventory")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error consultando DB"})
		return
	}
	defer rows.Close()

	var items []Inventory
	for rows.Next() {
		var i Inventory
		if err := rows.Scan(&i.SKU, &i.Quantity, &i.LastUpdated); err != nil {
			continue
		}
		items = append(items, i)
	}
	c.JSON(http.StatusOK, items)
}

// createOrder: Intenta vender un producto de forma segura
func createOrder(c *gin.Context) {
	var order OrderRequest
	// 1. Leemos el JSON que envía el cliente
	if err := c.BindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido"})
		return
	}

	// 2. INICIO DE TRANSACCIÓN (Senior Move)
	// Una transacción asegura que nadie modifique esta fila mientras nosotros trabajamos
	tx, err := db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error iniciando transacción"})
		return
	}
	// Si algo falla al final, hacemos Rollback (deshacer cambios)
	defer tx.Rollback()

	// 3. ESTRATEGIA ATÓMICA: UPDATE condicional
	// "Resta 1 SOLO SI la cantidad actual es suficiente"
	// Esto ocurre en un solo paso dentro del motor de base de datos.
	query := `
		UPDATE inventory 
		SET quantity = quantity - $1, last_updated = NOW()
		WHERE sku = $2 AND quantity >= $1
		RETURNING quantity`
	
	var newQuantity int
	err = tx.QueryRow(query, order.Quantity, order.SKU).Scan(&newQuantity)

	if err != nil {
		if err == sql.ErrNoRows {
			// Si no devolvió filas, es porque la condición (quantity >= compra) falló
			c.JSON(http.StatusConflict, gin.H{"error": "Stock insuficiente o producto no existe"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error ejecutando venta"})
		return
	}

	// 4. CONFIRMAR CAMBIOS
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error confirmando transacción"})
		return
	}

	// 5. ¡Venta Exitosa!
	c.JSON(http.StatusOK, gin.H{
		"message": "Venta exitosa",
		"sku": order.SKU,
		"remaining_stock": newQuantity,
	})
}