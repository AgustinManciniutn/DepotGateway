package app

import (
	"gateway-application/Services"
	"gateway-core/IServices"
	"gateway-server/Middleware"
	"github.com/google/wire"
)

// wire.go
type Application struct {
	IAuthService   IServices.IAuthService
	AuthMiddleware *authMiddleware.AuthMiddleware
}

func InitializeApplication() (*Application, error) {
	wire.Build(
		// Services
		Services.NewAuthService,

		// Handlers

		// Middleware
		authMiddleware.NewAuthMiddleware,

		// Wire bindings
		wire.Bind(new(IServices.IAuthService), new(*Services.AuthService)),

		wire.Struct(new(Application), "*"),
	)
	return nil, nil
}
