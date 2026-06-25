package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(password string) *chi.Mux {
	router := chi.NewRouter()
	router.Post("/api/signin", SignHandler(password))
	router.Get("/api/nextdate", NextDayHandler)
	router.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(password))
		r.Get("/api/tasks", GetTasksHandler)
		r.Get("/api/task", GetTaskHandler)
		r.Post("/api/task", AddTaskHandler)
		r.Put("/api/task", UpdateTaskHandler)
		r.Post("/api/task/done", DoneTaskHandler)
		r.Delete("/api/task", DeleteTaskHandler)
	})
	router.Mount("/", http.FileServer(http.Dir("web")))
	return router
}
