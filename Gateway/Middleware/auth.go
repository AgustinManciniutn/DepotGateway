package Middleware

import (
	"net/http"
)

// authMiddleware ensures the request has a valid Authorization header
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || len(authHeader) < 7 || authHeader[:7] != "Bearer " {
			http.Error(w, "Unauthorized: Missing or invalid Bearer token", http.StatusUnauthorized)
			return
		}
		// Call the next handler in the pipeline
		next.ServeHTTP(w, r)
	})
}

func GetRequestContext() {

}
