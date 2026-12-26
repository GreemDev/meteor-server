package auth

import (
	"meteor-server/pkg/core"
	"net/http"
)

func TokenAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")

		if token == core.GetPrivateConfig().Token {
			next(w, r)
			return
		}

		core.Unauthorized(w)
	}
}
