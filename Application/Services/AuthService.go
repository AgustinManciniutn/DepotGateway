package Services

import (
	"fmt"
	"gateway-core/IServices"
	"math/rand"
	"strconv"
)

type AuthService struct {
	GUID string
}

func NewAuthService() IServices.IAuthService {
	source := rand.NewSource(rand.Int63())
	r := rand.New(source)
	randomNumber := r.Intn(10000) + 1

	return &AuthService{
		GUID: strconv.Itoa(randomNumber),
	}
}

func (s *AuthService) AuthorizeApiKey(publicKey string, secretKey string) (bool, error) {
	fmt.Println(s.GUID)
	return true, nil
}
