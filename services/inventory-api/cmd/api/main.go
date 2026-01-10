package main

import (
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	
	"github.com/jezreelh/omni-nexus-core/inventory/internal/handler"
	"github.com/jezreelh/omni-nexus-core/inventory/internal/repository"
	"github.com/jezreelh/omni-nexus-core/inventory/internal/service"
)

func main() {
	// 1. Infraestructura (DB)
	// AJUSTA TU PUERTO AQUÍ (5435 o 5432)
	connStr := "postgres://admin:password123@127.0.0.1:5435/omninexus?sslmode=disable"
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	if err := db.Ping(); err != nil {
		log.Fatal("❌ Fallo DB:", err)
	}

	// 2. Inyección de Dependencias (Wiring)
	// Repo -> Service -> Handler
	repo := repository.NewInventoryRepo(db)
	svc := service.NewInventoryService(repo)
	h := handler.NewInventoryHandler(svc)

	// 3. Router
	r := gin.Default()
	r.GET("/inventory", h.GetInventory)
	r.POST("/orders", h.CreateOrder)

	// 4. Start
	log.Println("🚀 Enterprise Server running on port 8080")
	r.Run(":8080")
}