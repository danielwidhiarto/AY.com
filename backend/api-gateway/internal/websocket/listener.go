package websocket

import (
	"log"

	"github.com/rabbitmq/amqp091-go"
)

func StartRabbitListener(hub *Hub) {
	conn, err := amqp091.Dial("amqp://guest:guest@rabbitmq:5672/")
	if err != nil {
		log.Fatalf("❌ Failed to connect to RabbitMQ: %v", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("❌ Failed to open channel: %v", err)
	}

	err = ch.ExchangeDeclare("chat.exchange", "fanout", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("❌ Failed to declare exchange: %v", err)
	}

	q, err := ch.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		log.Fatalf("❌ Failed to declare queue: %v", err)
	}

	err = ch.QueueBind(q.Name, "", "chat.exchange", false, nil)
	if err != nil {
		log.Fatalf("❌ Failed to bind queue: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", true, true, false, false, nil)
	if err != nil {
		log.Fatalf("❌ Failed to consume messages: %v", err)
	}

	go func() {
		for msg := range msgs {
			hub.broadcast <- msg.Body
		}
	}()
}
