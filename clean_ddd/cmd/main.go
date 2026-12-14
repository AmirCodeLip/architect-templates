package main

import (
	rg_command_handlers "clean_ddd_module/internal/application/users"
	httpL "clean_ddd_module/internal/delivery/http"
	"clean_ddd_module/internal/delivery/http/handlers"
	"clean_ddd_module/internal/domain"
	memory_repos "clean_ddd_module/internal/infrastructure/persistence/memory/users"
	"clean_ddd_module/internal/infrastructure/security"
	"fmt"
	"net/http"
	"os"
	"time"

	"go.uber.org/fx"
	"gopkg.in/yaml.v2"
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
			func() (domain.Config, error) {
				return loadConfig("../config.yaml")
			},
			func(config domain.Config) (rg_command_handlers.PasswordHasher, error) {
				var hasher rg_command_handlers.PasswordHasher
				passwordHasher, err := security.NewHMACPasswordHasher(config.PasswordHashSecret)
				if err != nil {
					return nil, fmt.Errorf("create password hasher: %w", err)
				}
				hasher = passwordHasher
				return hasher, nil
			},
			func(config domain.Config) (rg_command_handlers.TokenIssuer, error) {
				return security.NewJWTTokenIssuer(config.JWTSecret, 15*time.Minute)
			},
			httpL.NewGinEngine,
			httpL.NewHTTPServer,
			memory_repos.NewMemoryUserRepo,
			rg_command_handlers.NewRegisterUserHandler,
			rg_command_handlers.NewLoginUserHandler,
			handlers.NewUserHandler,
			handlers.NewLoginHandler,
		),
		fx.Invoke(
			httpL.RegisterAllRoutes,
			func(*http.Server) {},
		),
	).Run()
}

func loadConfig(path string) (domain.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return domain.Config{}, fmt.Errorf("read config file %q: %w", path, err)
	}

	var config domain.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return domain.Config{}, fmt.Errorf("parse config file %q: %w", path, err)
	}

	if config.PasswordHashSecret == "" {
		return domain.Config{}, fmt.Errorf("PASSWORD_HASH_SECRET must be set in %q", path)
	}
	if len(config.PasswordHashSecret) < 32 {
		return domain.Config{}, fmt.Errorf("PASSWORD_HASH_SECRET must be at least 32 bytes")
	}
	if config.JWTSecret == "" {
		return domain.Config{}, fmt.Errorf("JWT_SECRET must be set in %q", path)
	}
	if len(config.JWTSecret) < 32 {
		return domain.Config{}, fmt.Errorf("JWT_SECRET must be at least 32 bytes")
	}

	return config, nil
}
