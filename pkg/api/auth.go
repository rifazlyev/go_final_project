package api

import (
	"errors"
	"net/http"

	"github.com/rifazlyev/go_final_project/pkg/auth"
)

var ErrUnauthorized = errors.New("authentification required")

func AuthMiddleware(password string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if password != "" {
				var jwt string
				cookie, err := request.Cookie("token")
				if err == nil {
					jwt = cookie.Value
				}
				valid := auth.TokenIsValid(jwt, []byte(password))
				if !valid {
					SendError(writer, http.StatusUnauthorized, ErrUnauthorized.Error())
					return
				}
			}
			next.ServeHTTP(writer, request)
		})
	}
}
