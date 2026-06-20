package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/rifazlyev/go_final_project/pkg/api"
	"github.com/rifazlyev/go_final_project/pkg/db"
)

func main() {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 {
		log.Fatalf("invalid port:%s", port)
	}

	dbFilePath := os.Getenv("TODO_DBFILE")
	if dbFilePath == "" {
		dbFilePath = "scheduler.db"
	}

	if err := db.Init(dbFilePath); err != nil {
		log.Fatal(err.Error())
	}

	router := chi.NewRouter()
	router.Get("/api/nextdate", api.NextDayHandler)
	router.Get("/api/tasks", api.GetTasksHandler)
	router.Get("/api/task", api.GetTaskHandler)
	router.Post("/api/task", api.AddTaskHandler)
	router.Put("/api/task", api.UpdateTaskHandler)
	router.Post("/api/task/done", api.DoneTaskHandler)
	router.Delete("/api/task", api.DeleteTaskHandler)
	router.Mount("/", http.FileServer(http.Dir("web")))

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal(err.Error())
	}
}
