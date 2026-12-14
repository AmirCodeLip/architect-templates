package test

import (
	"encoding/json"
	"net/http"
	"testing"

	userUC "clean_ddd_module/internal/application/users"
	httpL "clean_ddd_module/internal/delivery/http"
	"clean_ddd_module/internal/delivery/http/handlers"
	memoryUsers "clean_ddd_module/internal/infrastructure/persistence/memory/users"

	"github.com/gin-gonic/gin"
)

func TestSwaggerDocument(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := memoryUsers.NewMemoryUserRepo()
	hasher := apiTestPasswordHasher{}
	register := userUC.NewRegisterUserHandler(repo, hasher)
	login := userUC.NewLoginUserHandler(repo, hasher, apiTestTokenIssuer{})
	engine := httpL.NewGinEngine()
	httpL.RegisterAllRoutes(engine, handlers.NewUserHandler(register), handlers.NewLoginHandler(login))

	response := requestJSON(t, engine, http.MethodGet, "/swagger/doc.json", "")
	if response.Code != http.StatusOK {
		t.Fatalf("Swagger status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}

	var swagger struct {
		Swagger  string                                `json:"swagger"`
		BasePath string                                `json:"basePath"`
		Paths    map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &swagger); err != nil {
		t.Fatalf("decode Swagger document: %v", err)
	}
	if swagger.Swagger != "2.0" {
		t.Fatalf("Swagger version = %q, want %q", swagger.Swagger, "2.0")
	}
	if swagger.BasePath != "/api" {
		t.Fatalf("Swagger basePath = %q, want %q", swagger.BasePath, "/api")
	}
	for _, path := range []string{"/users", "/auth/login"} {
		if _, ok := swagger.Paths[path]["post"]; !ok {
			t.Errorf("Swagger document does not include POST %q", path)
		}
	}
}
