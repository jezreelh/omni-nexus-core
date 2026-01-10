package main

import (
	"encoding/json"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Definimos la estructura del mensaje que esperamos recibir
type OrderEvent struct {
	EventType string `json:"event_type"`
	Timestamp time.Time `json:"timestamp"`
	Data      struct {
		SKU      string `json:"sku"`
		Quantity int    `json:"quantity"`
	} `json:"data"`
}

func main() {
	// 1. Conexión a RabbitMQ (Igual que la API)
	// user: guest, pass: guest
	rabbitURL := "amqp://guest:guest@localhost:5672/"
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatal("❌ Worker no pudo conectar a RabbitMQ:", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("❌ Error abriendo canal:", err)
	}
	defer ch.Close()

	// 2. Aseguramos que la cola exista (Idempotencia)
	q, err := ch.QueueDeclare(
		"orders_queue", // nombre
		true,           // durable
		false,          // delete when unused
		false,          // exclusive
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		log.Fatal("❌ Error declarando cola:", err)
	}

	// 3. Configurar el Consumidor
	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer tag (vacío = autogenerado)
		true,   // auto-ack (true = confirmar recibido automáticamente)
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		log.Fatal("❌ Error registrando consumidor:", err)
	}

	// 4. Bucle Infinito de Procesamiento
	forever := make(chan struct{})

	go func() {
		for d := range msgs {
			// A. Parsear el mensaje JSON
			var event OrderEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				log.Printf("⚠️ Error leyendo JSON: %v", err)
				continue
			}

			// B. Simular Trabajo Pesado (Logística, Email, Facturación)
			log.Printf("📦 [NUEVO EVENTO] Procesando Orden: %s (Cant: %d)", event.Data.SKU, event.Data.Quantity)
			log.Println("   ↳ 📧 Generando factura PDF...")
			time.Sleep(1 * time.Second) // Simulamos retardo
			log.Println("   ↳ 🚚 Avisando a almacén...")
			time.Sleep(1 * time.Second) // Simulamos retardo
			log.Println("   ✅ ¡Orden completada con éxito!")
			log.Println("------------------------------------------------")
		}
	}()

	log.Println("👷 WORKER INICIADO. Esperando mensajes en 'orders_queue'. (Ctrl+C para salir)")
	<-forever
}