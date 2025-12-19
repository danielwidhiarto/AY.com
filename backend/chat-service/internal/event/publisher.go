package event

import (
	"encoding/json"

	"github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	channel      *amqp091.Channel
	exchangeName string
}

func NewPublisher(conn *amqp091.Connection) (*Publisher, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	exchange := "chat.exchange"
	err = ch.ExchangeDeclare(
		exchange, "fanout", true, false, false, false, nil,
	)
	if err != nil {
		return nil, err
	}

	return &Publisher{
		channel:      ch,
		exchangeName: exchange,
	}, nil
}

func (p *Publisher) PublishMessage(message interface{}) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}

	return p.channel.Publish(
		p.exchangeName,
		"", // fanout = ignore routing key
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
