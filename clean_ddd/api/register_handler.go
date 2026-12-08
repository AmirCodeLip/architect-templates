package api

import (
	userUC "clean_ddd_module/application/users"
	rgCommands "clean_ddd_module/application/users/commands"
	rgResponses "clean_ddd_module/application/users/responses"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	r *userUC.RegisterUserHandler
}

func NewUserHandler(
	r *userUC.RegisterUserHandler,
	// httpErrorUtils *utils.HttpErrorUtils,
) *UserHandler {
	return &UserHandler{r: r}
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
	var response rgResponses.CreateUserResponse
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}
	h.r.Handle(c.Request.Context(), req)
	_ = response
	c.JSON(http.StatusCreated, gin.H{
		"message": "user registered successfully",
		"user": gin.H{
			"name":  req.Name,
			"email": req.Identifier,
		},
	})
}
