package server

import (
	"net/http"
)

func Run(addr string, handler http.Handler) error {
	return http.ListenAndServe(":"+addr, handler)
}
