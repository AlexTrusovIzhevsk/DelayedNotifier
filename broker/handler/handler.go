package handler

import (
	"DelayedNotifier/dal"
	"fmt"
	"github.com/streadway/amqp"
	"log"
)

func Handle(connection *amqp.Connection, name string) {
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

	messages, err := ch.Consume(
		name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	for message := range messages {
		fmt.Printf("Get message: %s\n", string(message.Body))

		repository := dal.GetNotifyRepository()
		err := repository.SendNotify(message.Body)
		if err != nil {
			return
		}

		err = message.Ack(false)
		if err != nil {
			return
		}
	}
}
