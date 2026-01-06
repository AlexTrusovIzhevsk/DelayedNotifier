package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func InitRoutes() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/create_notify", createNotifyHandler)
	http.HandleFunc("/delete_notify/{id}", deleteNotifyHandler)
	http.HandleFunc("/get_notify/{id}", getNotifyHandler)
}

func indexHandler(writer http.ResponseWriter, request *http.Request) {
	_, err := writer.Write([]byte("Calendar app"))
	if err != nil {
		fmt.Println(err)
	}
}

type SuccessDto struct {
	Result string
}

type ErrorDto struct {
	Error string
}

func returnError(err error, writer http.ResponseWriter) {
	errorDto := ErrorDto{Error: err.Error()}
	jsonBytes, _ := json.Marshal(errorDto)
	errorBody := string(jsonBytes)
	http.Error(writer, errorBody, http.StatusInternalServerError)
}
