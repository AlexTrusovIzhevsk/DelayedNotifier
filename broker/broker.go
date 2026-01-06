package broker

import (
	"DelayedNotifier/common"
	"github.com/streadway/amqp"
	"log"
)

type Message struct {
	Body  []byte
	Delay int64
}

var channel = make(chan Message)

func GetChanel() chan Message {
	return channel
}

func CreateChanel() (chan Message, *amqp.Connection, string) {
	user, password := getUserPassword()

	connection, err := amqp.Dial("amqp://" + user + ":" + password + "@rabbitmq:5672/")
	if err != nil {
		log.Fatal(err)
	} else {
		log.Println("Connected to RabbitMQ")
	}

	name := "dn.notify"
	initExchange(connection, name)
	initQueue(connection, name)
	initBind(connection, name)

	return channel, connection, name
}

func initExchange(connection *amqp.Connection, name string) {
	ch, err := connection.Channel()
	if err != nil {
		panic(err)
	}

	err = ch.ExchangeDeclare(
		name,
		"x-delayed-message",
		true,
		false,
		false,
		false,
		amqp.Table{
			"x-delayed-type": "direct",
		},
	)
	if err != nil {
		panic(err)
	} else {
		log.Println("Exchange declared successfully")
	}
}

func initQueue(connection *amqp.Connection, name string) {
	ch, err := connection.Channel()
	if err != nil {
		panic(err)
	}

	_, err = ch.QueueDeclare(
		name,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		panic(err)
	} else {
		log.Println("Queue declared successfully")
	}
}

func initBind(connection *amqp.Connection, name string) {
	ch, err := connection.Channel()
	if err != nil {
		panic(err)
	}

	err = ch.QueueBind(
		name,
		name,
		name,
		true,
		nil,
	)
	if err != nil {
		panic(err)
	} else {
		log.Println("Bind declared successfully")
	}
}

func getUserPassword() (string, string) {
	userEnvName := "DN_RABBIT_MQ_USER"
	user := common.GetMastEnv(userEnvName)

	passwordEnvName := "DN_RABBIT_MQ_PASSWORD"
	password := common.GetMastEnv(passwordEnvName)

	return user, password
}
