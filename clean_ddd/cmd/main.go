package main

import (
	api "clean_ddd_module/api"
	rg_command_handlers "clean_ddd_module/application/users"
	"clean_ddd_module/infrastructure/security"
	memory_repos "clean_ddd_module/persistence/memory/users"
	"net/http"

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
				hasher, err := security.NewHMACPasswordHasher("my-super-secret-key")

				return hasher, err
			},
			api.NewGinEngine,
			api.NewHTTPServer,
			memory_repos.NewMemoryUserRepo,
			rg_command_handlers.NewRegisterUserHandler,
			api.NewUserHandler,
		),
		fx.Invoke(
			api.RegisterRoutes,
			func(*http.Server) {},
		),
	).Run()
}
