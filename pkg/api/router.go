package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter() *chi.Mux {
	router := chi.NewRouter()
	router.Get("/api/nextdate", NextDayHandler)
	router.Get("/api/tasks", GetTasksHandler)
	router.Get("/api/task", GetTaskHandler)
	router.Post("/api/task", AddTaskHandler)
	router.Put("/api/task", UpdateTaskHandler)
	router.Post("/api/task/done", DoneTaskHandler)
	router.Delete("/api/task", DeleteTaskHandler)
	router.Mount("/", http.FileServer(http.Dir("web")))
	return router
}
