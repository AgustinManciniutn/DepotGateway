package Services

import (
	"Globals/cache/SyncMap"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
)

type AuthService struct {
	ApiKeyAuthURI string
	HttpClient    http.Client
	GUID          string
	KeyCache      SyncMap.Cache[string, bool]
}

func NewAuthService(httpClient http.Client) *AuthService {
	source := rand.NewSource(rand.Int63())
	r := rand.New(source)
	randomNumber := r.Intn(10000) + 1
	var config = GetConfiguration()
	return &AuthService{
		ApiKeyAuthURI: config.Server.BaseUri,
		HttpClient:    httpClient,
		GUID:          strconv.Itoa(randomNumber),
	}
}

func (s *AuthService) AuthorizeApiKey(publicKey string, secretKey string) (bool, error) {

	_, exists := s.KeyCache.Get(publicKey + secretKey)

	if !exists {
		s.requestAuthorization(publicKey, secretKey)
	} else {
		return true, nil
	}
	s.KeyCache.Set(publicKey+secretKey, true)
	fmt.Println("Authorizing valid key pair: " + publicKey + secretKey)
	fmt.Println(s.GUID)
	return true, nil
}

type KeyPair struct {
	PublicKey string `json:"publicKey"`
	ApiKey    string `json:"apiKey"`
}

func (s *AuthService) requestAuthorization(publicKey string, secretKey string) (bool, error) {
	var uri = s.ApiKeyAuthURI + "/api/apikey/authorize"
	var keypair = &KeyPair{
		PublicKey: publicKey,
		ApiKey:    secretKey,
	}

	payload, err := json.Marshal(keypair)

	if err != nil {
		return false, err
	}

	request, _ := http.NewRequest("POST", uri, bytes.NewBuffer(payload))
	request.Header.Add("Content-type", "application/json")

	resp, err := s.HttpClient.Do(request)

	if err != nil {
		return false, err
	}

	if resp.StatusCode > 500 {
		return false, errors.New("the Api Key authorization resource is unavailable")
	}

	if resp.StatusCode == 401 {
		return false, errors.New("invalid credentials")
	}
	if resp.StatusCode == 200 {
		return true, nil
	}
	return false, errors.New("unexpected response from authorization resource")
}
