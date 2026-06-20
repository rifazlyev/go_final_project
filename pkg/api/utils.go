package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/rifazlyev/go_final_project/pkg/db"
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

func SendEmptyResponse(w http.ResponseWriter) {
	var responseDate = map[string]string{}
	WriteJson(w, http.StatusOK, responseDate)
}

func GetIdFromQuery(r *http.Request) (int, error) {
	data := r.FormValue("id")
	id, err := strconv.Atoi(data)
	if err != nil {
		err = TaskIdErr
	}
	return id, err
}

func HandleDbError(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	if errors.Is(err, db.TaskNotFoundErr) {
		code = http.StatusNotFound
	}
	SendError(w, code, err.Error())
}

func getTaskFromResponse(r *http.Request) (db.Task, error) {
	var task db.Task
	var err error

	if err = json.NewDecoder(r.Body).Decode(&task); err != nil {
		return task, err
	}

	if task.Title == "" {
		err = NoTitleError
	} else {
		err = CheckDate(&task)
	}
	return task, err
}
