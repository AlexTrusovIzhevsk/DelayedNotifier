package publisher

import (
	"DelayedNotifier/broker"
	"github.com/streadway/amqp"
	"log"
)

func Publish(connection *amqp.Connection, name string, channel chan broker.Message) {
	ch, err := connection.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer func(ch *amqp.Channel) {
		err := ch.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(ch)

	for message := range channel {
		err = ch.Publish(
			name,
			name,
			false,
			false,
			amqp.Publishing{
				ContentType: "text/plain",
				Body:        message.Body,
				Headers: amqp.Table{
					"x-delay": message.Delay,
				},
			})
		if err != nil {
			log.Fatal(err)
		}
	}
}
