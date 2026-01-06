package sender

import (
	"DelayedNotifier/common"
	"encoding/json"
	"log"
	"strconv"
)

type Message struct {
	Body                 []byte
	MethodSendingMessage common.MethodSendingMessage
}

var channel = make(chan Message)

func GetChanel() chan Message {
	return channel
}

func CreateChanel() chan Message {
	go send(channel)
	return channel
}

func send(channel chan Message) {
	for message := range channel {
		var body string
		err := json.Unmarshal(message.Body, &body)
		if err != nil {
			log.Fatal(err)
		}
		emulationSendText :=
			"Send, type: " + strconv.Itoa(int(message.MethodSendingMessage)) +
				", body: " + body
		log.Println(emulationSendText)
	}
}
