package middlewares

import (
	"crypto/subtle"
	"net/http"
	"os"
	"sync"

	"go.laravel.com/web"

	"app/response"
)

var secret = sync.OnceValue(func() string {
	return os.Getenv("API_TOKEN")
})

type Token struct{}

func (Token) Handle(r *web.Request, next web.Next) *web.Response {
	given := r.Header.Get("Token")

	switch {
	case given == "":
		return deny("Token header required, please fill in the token")
	case !valid(given):
		return deny("Invalid token")
	}

	return next(r)
}

func valid(given string) bool {
	s := secret()
	return s != "" && subtle.ConstantTimeCompare([]byte(given), []byte(s)) == 1
}

func deny(reason string) *web.Response {
	return response.Error(http.StatusForbidden, reason, "Unauthenticated")
}