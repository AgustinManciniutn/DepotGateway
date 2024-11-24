package Services

import (
	"gateway-core/IServices"
)

type AuthService struct {
}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) AuthorizeApiKey(publicKey string, secretKey string) (bool, error) {
	return true, nil
}
