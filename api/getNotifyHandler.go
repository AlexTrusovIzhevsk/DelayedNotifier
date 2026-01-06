package api

import (
	"DelayedNotifier/bl/queries"
	"DelayedNotifier/common"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

type GetNotifyDto struct {
	Id int
}

type GetNotifyResultDto struct {
	Id                   int
	SendDate             time.Time
	Text                 string
	MethodSendingMessage common.MethodSendingMessage
	IsSend               bool
}

func getNotifyHandler(writer http.ResponseWriter, request *http.Request) {
	log.Println("Get notify handler")

	if request.Method != http.MethodGet {
		http.Error(writer, "Method is not supported", http.StatusMethodNotAllowed)
		return
	}

	idPath := request.PathValue("id")
	id, err := strconv.Atoi(idPath)
	if err != nil {
		http.Error(writer, "Invalid path", http.StatusBadRequest)
		fmt.Printf("Error path: %v\n", err)
		return
	}
	dto := GetNotifyDto{Id: id}

	query := queries.NewGetNotifyHandler()

	notify, err := query.GetNotifyDate(queries.GetNotifyQuery(dto))
	if err != nil {
		returnError(err, writer)
		return
	}

	jsonBytes, _ := json.Marshal(notify)
	writer.Write(jsonBytes)

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
}
