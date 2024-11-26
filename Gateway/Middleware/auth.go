package authMiddleware

import (
	"gateway-core/IServices"
	"gateway-domain/Constants"
	"net/http"
)

func NewAuthMiddleware(AuthService IServices.IAuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: AuthService,
	}
}

type AuthMiddleware struct {
	authService IServices.IAuthService
}

// authMiddleware ensures the request has a valid Authorization header
//
// Returns: weather to call next or not.
func (instance *AuthMiddleware) MiddlewareHandler(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var publicKey = r.Header.Get(ApiConstants.ClaimTypes.PublicKey)
		var secretKey = r.Header.Get(ApiConstants.ClaimTypes.SecretKey)
		publicKeyLength := len(publicKey)

		//validates integrity of PublicKey and SecretKey, if any of two is compromised, terminates with 401 status code, if both are missing, bypasses this middleware.
		if publicKeyLength > 0 {
			if len(secretKey) == 0 {
				http.Error(w, "Unauthorized: Missing or invalid API Key header.", http.StatusUnauthorized)
				return //terminates
			}
			//escapes onto end of if else block.
		} else {
			if len(secretKey) > 0 {
				http.Error(w, "Unauthorized: Missing or invalid Public Key header.", http.StatusUnauthorized)
				return //terminates
			} else {
				next.ServeHTTP(w, r) // the only bypass to this middleware.
			}
		}

		var authorized, err = instance.Authorize(publicKey, secretKey)
		if err != nil {
			http.Error(w, "Error: unable to handle authorization.", http.StatusInternalServerError)
			return //terminates
		}
		if !authorized {
			http.Error(w, "Unauthorized: Invalid credentials.", http.StatusUnauthorized)
			return //terminates
		}
		next.ServeHTTP(w, r)
	})
}

type MyEnumType int

const (
	EnumValue1 MyEnumType = iota
	EnumValue2
	EnumValue3
)

func (instance *AuthMiddleware) Authorize(publicKey string, secretKey string) (bool, error) {
	return instance.authService.AuthorizeApiKey(publicKey, secretKey)
}
