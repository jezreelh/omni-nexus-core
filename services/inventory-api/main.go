package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Variable global para la conexión (en arquitecturas avanzadas esto se inyecta, pero para MVP está bien aquí)
var db *sql.DB

// Estructura del producto (Modelo)
type Inventory struct {
	SKU         string    `json:"sku"`
	Quantity    int       `json:"quantity"`
	LastUpdated time.Time `json:"last_updated"`
}

func main() {
	// 1. CONEXIÓN A BASE DE DATOS
	// ⚠️ AJUSTA TU PUERTO AQUÍ SI ES NECESARIO (5432 o 5435)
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
	log.Println("✅ DB Conectada y lista.")

	// 2. CONFIGURAR SERVIDOR WEB (GIN)
	r := gin.Default() // Crea el router con logs y manejo de errores por defecto

	// 3. DEFINIR RUTAS (ENDPOINTS)
	// GET /inventory -> Ejecuta la función getInventory
	r.GET("/inventory", getInventory)

	// 4. ARRANCAR SERVIDOR EN PUERTO 8080
	log.Println("🚀 Servidor corriendo en http://localhost:8080")
	r.Run(":8080")
}

// Handler: La función que maneja la petición web
func getInventory(c *gin.Context) {
	// A. Consultar SQL
	rows, err := db.Query("SELECT sku, quantity, last_updated FROM inventory")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error consultando DB"})
		return
	}
	defer rows.Close()

	// B. Convertir Filas a Estructuras (Slice)
	var items []Inventory
	for rows.Next() {
		var i Inventory
		// Escaneamos las columnas en variables de Go
		if err := rows.Scan(&i.SKU, &i.Quantity, &i.LastUpdated); err != nil {
			log.Println("Error escaneando fila:", err)
			continue
		}
		items = append(items, i)
	}

	// C. Responder JSON al cliente
	c.JSON(http.StatusOK, items)
}