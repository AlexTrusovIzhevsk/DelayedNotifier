package api

import (
	"DelayedNotifier/bl/commands"
	"DelayedNotifier/common"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type CreateNotifyDto struct {
	Date                 string
	Text                 string
	MethodSendingMessage common.MethodSendingMessage
}

func createNotifyHandler(writer http.ResponseWriter, request *http.Request) {
	log.Println("Create notify handler")

	if request.Method != http.MethodPost {
		http.Error(writer, "Method is not supported", http.StatusMethodNotAllowed)
		return
	}

	var dto CreateNotifyDto

	decoder := json.NewDecoder(request.Body)
	err := decoder.Decode(&dto)
	if err != nil {
		http.Error(writer, "Invalid JSON", http.StatusBadRequest)
		fmt.Printf("Error decoding JSON: %v\n", err)
		return
	}

	handler := commands.NewCreateNotifyHandler()

	result, err := handler.CreateNotify(commands.CreateNotifyCommand(dto))
	if err != nil {
		returnError(err, writer)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	fmt.Fprint(writer, SuccessDto{Result: result})
}
