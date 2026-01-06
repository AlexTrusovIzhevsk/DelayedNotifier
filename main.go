package main

import (
	"DelayedNotifier/api"
	"DelayedNotifier/broker"
	"DelayedNotifier/broker/handler"
	"DelayedNotifier/broker/publisher"
	"DelayedNotifier/sender"
	"fmt"
	"log"
	"net/http"
)

func main() {
	api.InitRoutes()

	port := "8080"
	portString := ":" + string(port)

	log.Println("Сервер запущен на порту " + portString)

	channel, connection, name := broker.CreateChanel()
	go publisher.Publish(connection, name, channel)
	go handler.Handle(connection, name)
	sender.CreateChanel()

	err := http.ListenAndServe(portString, nil)
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}
