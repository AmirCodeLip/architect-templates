package handlers

import (
	userUC "clean_ddd_module/internal/application/users"
	userCommands "clean_ddd_module/internal/application/users/commands"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginUserRequest struct {
	Identifier string `json:"identifier" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

type LoginHandler struct {
	login *userUC.LoginUserHandler
}

func NewLoginHandler(login *userUC.LoginUserHandler) *LoginHandler {
	return &LoginHandler{login: login}
}

// LoginHandler authenticates a user and returns a bearer token.
// @Summary      Log in a user
// @Description  Authenticate with an email or phone number and password
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body  body  LoginUserRequest  true  "Login credentials"
// @Success      200   {object}  responses.LoginUserResponse
// @Failure      401   {object}  map[string]string
// @Router       /users/login [post]
func (h *LoginHandler) LoginHandler(c *gin.Context) {
	var req LoginUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	response, err := h.login.Handle(c.Request.Context(), userCommands.LoginUserCommand{
		Identifier: req.Identifier,
		Password:   req.Password,
	})
	if errors.Is(err, userUC.ErrInvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not log in"})
		return
	}

	c.JSON(http.StatusOK, response)
}
