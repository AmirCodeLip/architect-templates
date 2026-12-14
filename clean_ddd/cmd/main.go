package main

import (
	api "clean_ddd_module/api"
	rg_command_handlers "clean_ddd_module/internal/application/users"
	memory_repos "clean_ddd_module/internal/infrastructure/persistence/memory/users"
	"clean_ddd_module/internal/infrastructure/security"
	"fmt"
	"net/http"
	"os"
	"time"

	"go.uber.org/fx"
)

// @title           WayFind API
// @version         1.0
// @BasePath /api
// @host localhost:8080
// @description     WayFind API service
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and your JWT token.
func main() {
	fx.New(
		fx.Provide(
			func() (rg_command_handlers.PasswordHasher, error) {
				secret, err := requiredSecret("PASSWORD_HASH_SECRET")
				if err != nil {
					return nil, err
				}
				return security.NewHMACPasswordHasher(secret)
			},
			func() (rg_command_handlers.TokenIssuer, error) {
				secret, err := requiredSecret("JWT_SECRET")
				if err != nil {
					return nil, err
				}
				return security.NewJWTTokenIssuer(secret, 15*time.Minute)
			},
			api.NewGinEngine,
			api.NewHTTPServer,
			memory_repos.NewMemoryUserRepo,
			rg_command_handlers.NewRegisterUserHandler,
			rg_command_handlers.NewLoginUserHandler,
			api.NewUserHandler,
			api.NewLoginHandler,
		),
		fx.Invoke(
			api.RegisterRoutes,
			func(*http.Server) {},
		),
	).Run()
}

func requiredSecret(name string) (string, error) {
	secret, ok := os.LookupEnv(name)
	if !ok {
		return "", fmt.Errorf("%s must be set", name)
	}
	if len(secret) < 32 {
		return "", fmt.Errorf("%s must be at least 32 bytes", name)
	}
	return secret, nil
}
