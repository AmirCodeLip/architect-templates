package api

import (
	userUC "clean_ddd_module/application/users"
	rgCommands "clean_ddd_module/application/users/commands"
	rgResponses "clean_ddd_module/application/users/responses"
	uerrors "clean_ddd_module/domain/users/errors"
	uvo "clean_ddd_module/domain/users/value_objects"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	register *userUC.RegisterUserHandler
}

func NewUserHandler(register *userUC.RegisterUserHandler) *UserHandler {
	return &UserHandler{register: register}
}

// RegisterHandler creates a new user
// @Summary      Create a user
// @Description  Register a new user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body  body  rg_commands.RegisterUserCommand  true  "User payload"
// @Success      201   {object}  rg_responses.CreateUserResponse
// @Router       /users [post]
func (h *UserHandler) RegisterHandler(c *gin.Context) {
	var req rgCommands.RegisterUserCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	userID, err := h.register.Handle(c.Request.Context(), req)
	if errors.Is(err, uerrors.ErrUserAlreadyRegistered) {
		c.JSON(http.StatusConflict, gin.H{"error": "user already registered"})
		return
	}
	if errors.Is(err, uvo.ErrInvalidUsername) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid identifier"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not register user"})
		return
	}

	c.JSON(http.StatusCreated, rgResponses.CreateUserResponse{UserID: userID.String()})
}
