package api

import (
	"encoding/json"
	"log"
	"net/http"
)

func SendError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set(ContentType, ApplicationJson)
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		log.Println(err)
	}
}

func WriteJson(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set(ContentType, ApplicationJson)
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println(err)
	}
}
