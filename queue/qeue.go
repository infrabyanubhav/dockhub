package queue

import (
	"automation/v/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// failOnError logs errors but doesn't panic.
func failOnError(err error, msg string) {

	if err != nil {
		log.Printf("%s: %s", msg, err)
	}

}

// SetupRabbitMQ sets up the RabbitMQ connection, declares an exchange, and returns the channel.
func OpenExchange() (*amqp.Channel, error) {
	// Connect to RabbitMQ
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	// Open a channel
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}

	// Declare an exchange
	err = ch.ExchangeDeclare(
		"update", // name
		"fanout", // type
		true,     // durable
		false,    // auto-deleted
		false,    // internal
		false,    // no-wait
		nil,      // arguments
	)

	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare an exchange: %w", err)
	}

	return ch, nil
}

// BindQueue serializes a record and publishes it to the exchange.
func BindQueue(record *models.Records, ch *amqp.Channel) error {

	// Serialize the record into JSON
	body, err := json.Marshal(record)

	if err != nil {

		log.Printf("Failed to serialize record: %v", err)

		return err

	}

	// Create a context with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	// Publish the message
	err = ch.PublishWithContext(ctx,

		"update", // exchange
		"",       // routing key (empty for fanout)
		false,    // mandatory
		false,    // immediate
		amqp.Publishing{

			ContentType: "application/json",
			Body:        body,
		})
	if err != nil {

		log.Printf("Failed to publish a message: %v", err)
		return err

	}

	log.Printf("[x] Sent: %s", body)

	record = nil

	return nil

}
