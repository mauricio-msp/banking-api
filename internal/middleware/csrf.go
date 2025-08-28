package middleware

import (
	"net/http"

	"github.com/gorilla/csrf"
)

func CSRFMiddleware(secretToken string) func(http.Handler) http.Handler {
	return csrf.Protect(
		[]byte(secretToken),
		csrf.Secure(false),
	)
}
