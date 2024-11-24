package ApiConstants

var ClaimTypes = struct {
	PublicKey string
	SecretKey string
}{
	PublicKey: "PublicKey",
	SecretKey: "SecretKey",
}

var Policies = struct {
	WebPolicy       string
	ApiClientPolicy string
	ResourcePolicy  string
}{
	WebPolicy:       "WebPolicy",
	ApiClientPolicy: "ApiClientPolicy",
	ResourcePolicy:  "ResourcePolicy",
}

var Authentication = struct {
	JWTBearerScheme string
	APIClientScheme string
}{
	JWTBearerScheme: "JWTBearerSheme",
	APIClientScheme: "ApiClientScheme",
}

var RequestContext = struct {
	WebContext       string
	ApiClientContext string
}{
	WebContext:       "WebContext",
	ApiClientContext: "ApiClientContext",
}
