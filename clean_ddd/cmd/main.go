package main

import (
	api "clean_ddd_module/api"
	rg_command_handlers "clean_ddd_module/application/users"
	memory_repos "clean_ddd_module/persistence/memory/users"
	"clean_ddd_module/persistence/server_configs"
	"clean_ddd_module/pkg"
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
			func() (pkg.PasswordHasher, error) {
				hasher, err := pkg.NewHMACPasswordHasher("my-super-secret-key")

				return hasher, err
			},
			server_configs.NewGinEngine,
			server_configs.NewHTTPServer,
			memory_repos.NewMemoryUserRepo,
			rg_command_handlers.NewRegisterUserHandler,
			api.NewUserHandler,
		),
		fx.Invoke(
			server_configs.RegisterRoutes,
			func(*http.Server) {},
		),
	).Run()
}
