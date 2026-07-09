package messaging

import (
	"context"
	"fmt"
	"log"

	"github.com/eubrunocase/cronos/api-core/config"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher interface {
	Publish(ctx context.Context, routingKey string, body []byte) error
	Close()
}

type RabbitMQPublisher struct {
	conn 		*amqp.Connection
	channel 	*amqp.Channel
	exchange	string
	url			string
}

func NewRabbitMQPublisher(cfg config.RabbitMQConfig) (*RabbitMQPublisher, error) {
	conn, err := amqp.Dial(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to conect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	return &RabbitMQPublisher{
		conn:		conn,
		channel: 	ch,
		exchange: 	cfg.Exchange,
		url:		cfg.URL,
	}, nil
}

func (p *RabbitMQPublisher) Publish(ctx context.Context, routingKey string, body []byte) error {
	err := p.channel.PublishWithContext(
		ctx,
		p.exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			DeliveryMode: amqp.Persistent,
			Body: body,
		},
	)
	if err != nil {
		log.Printf("publish failed, attempting reconnect: %w", err)
		if reconnErr := p.conn.Reconnect(); reconnErr != nil {
			return fmt.Errorf("publish failed and reconnect failed: %w", reconnErr)
		}
		return p.channel.PublishWithContext(ctx, p.exchange, routingKey, false, false, 
			amqp.Publishing{
				ContentType: "application/json",
				DeliveryMode: amqp.Persistent,
				Body: body,
			},
		)
	}
	return nil
}

func (p *RabbitMQPublisher) reconnect() error {
	p.channel.Close()
	p.conn.Close()

	conn, err := amqp.Dial(p.url)
	if err != nil {
		return fmt.Errorf("reconnect failed: %w")
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to reopen channel: %w")
	}

	p.conn = conn
	p.channel = ch
	return nil
}

func (p *RabbitMQPublisher) Close() {
	if p.channel != nil {
		p.channel.Close()
	}
	if p.conn != nil {
		p.conn.Close()
	}
}