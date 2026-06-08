package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func main() {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 {
		log.Fatalf("invalid port:%s", port)
	}

	router := chi.NewRouter()
	router.Mount("/", http.FileServer(http.Dir("web")))

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal(err.Error())
	}
}
