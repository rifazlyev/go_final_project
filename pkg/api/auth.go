package api

import (
	"errors"
	"net/http"
	"os"

	"github.com/rifazlyev/go_final_project/pkg/auth"
)

var ErrUnauthorized = errors.New("authentification required")

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if pass != "" {
			var jwt string
			cookie, err := request.Cookie("token")
			if err == nil {
				jwt = cookie.Value
			}
			valid := auth.TokenIsValid(jwt, []byte(pass))
			if !valid {
				SendError(writer, http.StatusUnauthorized, ErrUnauthorized.Error())
				return
			}
		}

		next.ServeHTTP(writer, request)
	})
}
