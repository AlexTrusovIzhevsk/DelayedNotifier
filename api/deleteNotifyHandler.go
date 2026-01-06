package api

import (
	"DelayedNotifier/bl/commands"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type DeleteNotifyDto struct {
	Id int
}

func deleteNotifyHandler(writer http.ResponseWriter, request *http.Request) {
	log.Println("Delete notify handler")

	if request.Method != http.MethodPost {
		http.Error(writer, "Method is not supported", http.StatusMethodNotAllowed)
		return
	}

	var dto DeleteNotifyDto

	decoder := json.NewDecoder(request.Body)
	err := decoder.Decode(&dto)
	if err != nil {
		http.Error(writer, "Invalid JSON", http.StatusBadRequest)
		fmt.Printf("Error decoding JSON: %v\n", err)
		return
	}

	handler := commands.NewDeleteNotifyHandler()

	result, err := handler.DeleteNotify(commands.DeleteNotifyCommand(dto))
	if err != nil {
		returnError(err, writer)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	fmt.Fprint(writer, SuccessDto{Result: result})
}
