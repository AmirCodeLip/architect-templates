package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	userUC "clean_ddd_module/internal/application/users"
	memoryUsers "clean_ddd_module/internal/infrastructure/persistence/memory/users"

	"github.com/gin-gonic/gin"
)

type apiTestPasswordHasher struct{}

func (apiTestPasswordHasher) Hash(password string) (string, error) {
	return "hashed:" + password, nil
}

func (apiTestPasswordHasher) Verify(password, storedHash string) (bool, error) {
	return storedHash == "hashed:"+password, nil
}

type apiTestTokenIssuer struct{}

func (apiTestTokenIssuer) Issue(userID string) (string, error) {
	return "token:" + userID, nil
}

func TestRegisterAndLoginEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := memoryUsers.NewMemoryUserRepo()
	hasher := apiTestPasswordHasher{}
	register := userUC.NewRegisterUserHandler(repo, hasher)
	login := userUC.NewLoginUserHandler(repo, hasher, apiTestTokenIssuer{})
	engine := NewGinEngine()
	_ = login
	RegisterRoutes(engine, NewUserHandler(register)) // , NewLoginHandler(login)

	swaggerResponse := requestJSON(t, engine, http.MethodGet, "/swagger/doc.json", "")
	if swaggerResponse.Code != http.StatusOK {
		t.Fatalf("Swagger status = %d, want %d", swaggerResponse.Code, http.StatusOK)
	}
	var swagger struct {
		Paths map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(swaggerResponse.Body.Bytes(), &swagger); err != nil {
		t.Fatalf("decode Swagger document: %v", err)
	}
	if _, ok := swagger.Paths["/users/login"]; !ok {
		t.Fatal("Swagger document does not include the login endpoint")
	}

	registerResponse := requestJSON(t, engine, http.MethodPost, "/api/users",
		`{"identifier":"person@example.com","password":"correct-password","name":"Person"}`)
	if registerResponse.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d: %s", registerResponse.Code, http.StatusCreated, registerResponse.Body)
	}
	var created struct {
		UserID string `json:"user_id"`
	}
	if err := json.Unmarshal(registerResponse.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.UserID == "" {
		t.Fatal("registration response did not include user_id")
	}

	duplicateRegistration := requestJSON(t, engine, http.MethodPost, "/api/users",
		`{"identifier":"person@example.com","password":"correct-password","name":"Person"}`)
	if duplicateRegistration.Code != http.StatusConflict {
		t.Fatalf("duplicate registration status = %d, want %d", duplicateRegistration.Code, http.StatusConflict)
	}

	loginResponse := requestJSON(t, engine, http.MethodPost, "/api/users/login",
		`{"identifier":"person@example.com","password":"correct-password"}`)
	if loginResponse.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d: %s", loginResponse.Code, http.StatusOK, loginResponse.Body)
	}
	var authenticated struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(loginResponse.Body.Bytes(), &authenticated); err != nil {
		t.Fatal(err)
	}
	if authenticated.Token != "token:"+created.UserID {
		t.Fatalf("unexpected login token: %q", authenticated.Token)
	}

	invalidLogin := requestJSON(t, engine, http.MethodPost, "/api/users/login",
		`{"identifier":"person@example.com","password":"wrong-password"}`)
	if invalidLogin.Code != http.StatusUnauthorized {
		t.Fatalf("invalid login status = %d, want %d", invalidLogin.Code, http.StatusUnauthorized)
	}
}

func TestAuthEndpointsRejectInvalidRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := memoryUsers.NewMemoryUserRepo()
	hasher := apiTestPasswordHasher{}
	engine := NewGinEngine()
	RegisterRoutes(engine,
		NewUserHandler(userUC.NewRegisterUserHandler(repo, hasher)),
		// NewLoginHandler(userUC.NewLoginUserHandler(repo, hasher, apiTestTokenIssuer{})),
	)

	for _, endpoint := range []struct {
		name   string
		path   string
		fields map[string]string
	}{
		{"register", "/api/users", map[string]string{"identifier": "person@example.com", "password": "password", "name": "Person"}},
		{"login", "/api/users/login", map[string]string{"identifier": "person@example.com", "password": "password"}},
	} {
		t.Run(endpoint.name, func(t *testing.T) {
			for field := range endpoint.fields {
				for _, invalidValue := range []string{"missing", "empty", "null"} {
					t.Run(field+"/"+invalidValue, func(t *testing.T) {
						payload := make(map[string]any)
						for key, value := range endpoint.fields {
							payload[key] = value
						}
						switch invalidValue {
						case "missing":
							delete(payload, field)
						case "empty":
							payload[field] = ""
						case "null":
							payload[field] = nil
						}
						body, err := json.Marshal(payload)
						if err != nil {
							t.Fatal(err)
						}
						response := requestJSON(t, engine, http.MethodPost, endpoint.path, string(body))
						if response.Code != http.StatusBadRequest {
							t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body)
						}
					})
				}
			}
			t.Run("malformed JSON", func(t *testing.T) {
				response := requestJSON(t, engine, http.MethodPost, endpoint.path, "{")
				if response.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
				}
			})
		})
	}
}

func requestJSON(t *testing.T, engine http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)
	return response
}

var _ userUC.PasswordHasher = apiTestPasswordHasher{}
var _ userUC.TokenIssuer = apiTestTokenIssuer{}
