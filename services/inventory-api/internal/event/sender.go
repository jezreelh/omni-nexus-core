package event

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// EventSender define qué puede hacer nuestro publicador
type EventSender interface {
	PublishOrderCreated(sku string, quantity int) error
}

// RabbitSender es la implementación real
type RabbitSender struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	queue   string
}

// NewRabbitSender conecta a RabbitMQ
func NewRabbitSender(url string, queueName string) (*RabbitSender, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}

	// Declaramos la cola (si no existe, la crea)
	_, err = ch.QueueDeclare(
		queueName, // nombre
		true,      // durable (si se reinicia Rabbit, no se borra la cola)
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	return &RabbitSender{
		conn:    conn,
		channel: ch,
		queue:   queueName,
	}, nil
}

// PublishOrderCreated envía el evento JSON a la cola
func (r *RabbitSender) PublishOrderCreated(sku string, quantity int) error {
	// 1. Creamos el mensaje (Payload)
	event := map[string]interface{}{
		"event_type": "ORDER_CREATED",
		"timestamp":  time.Now(),
		"data": map[string]interface{}{
			"sku":      sku,
			"quantity": quantity,
		},
	}

	// 2. Convertimos a JSON (bytes)
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	// 3. Fire and Forget! (Publicar)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = r.channel.PublishWithContext(ctx,
		"",      // exchange (default)
		r.queue, // routing key (nombre de la cola)
		false,   // mandatory
		false,   // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	log.Printf("📢 Evento enviado a RabbitMQ: %s", body)
	return nil
}

// Close cierra la conexión limpiamente
func (r *RabbitSender) Close() {
	r.channel.Close()
	r.conn.Close()
}