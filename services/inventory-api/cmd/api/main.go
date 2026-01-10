package main

import (
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	
	"github.com/jezreelh/omni-nexus-core/inventory/internal/event" // <--- Import
	"github.com/jezreelh/omni-nexus-core/inventory/internal/handler"
	"github.com/jezreelh/omni-nexus-core/inventory/internal/repository"
	"github.com/jezreelh/omni-nexus-core/inventory/internal/service"
)

func main() {
	// 1. Database
	connStr := "postgres://admin:password123@127.0.0.1:5435/omninexus?sslmode=disable"
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 2. RabbitMQ Connection
	// user: guest, pass: guest, port: 5672 (interno de Docker mapped to localhost)
	rabbitURL := "amqp://guest:guest@localhost:5672/"
	rabbitClient, err := event.NewRabbitSender(rabbitURL, "orders_queue")
	if err != nil {
		log.Fatal("❌ No se pudo conectar a RabbitMQ:", err)
	}
	defer rabbitClient.Close()
	log.Println("✅ Conectado a RabbitMQ Exitosamente")

	// 3. Inyección de Dependencias
	repo := repository.NewInventoryRepo(db)
	
	// Ahora el servicio recibe el Repo Y el RabbitClient
	svc := service.NewInventoryService(repo, rabbitClient)
	
	h := handler.NewInventoryHandler(svc)

	// 4. Router
	r := gin.Default()
	r.GET("/inventory", h.GetInventory)
	r.POST("/orders", h.CreateOrder)

	log.Println("🚀 Enterprise Server running on port 8080")
	r.Run(":8080")
}