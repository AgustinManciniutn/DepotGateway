package IServices

type IAuthService interface {
	AuthorizeApiKey(publicKey string, secretKey string) (bool, error)
}
