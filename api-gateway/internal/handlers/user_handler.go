package handlers

import (
	"errors"
	"net/http"

	_ "github.com/Acad600-TPA/WEB-PL-242/api-gateway/docs"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/user"
	pb "github.com/Acad600-TPA/WEB-PL-242/pkg/proto/user"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	UserClient user.Client
}

func NewUserHandler(userClient user.Client) *UserHandler {
	return &UserHandler{
		UserClient: userClient,
	}
}

type User struct {
	ID       string `json:"id" gorm:"primary_key;"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// FindUserByUsername godoc
// @Summary Find user by username
// @Description Get a user by their username
// @Tags users
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} User
// @Router /find-user/{username} [get]
func (h *UserHandler) FindUserByUsername(c *gin.Context) {
	username := c.Param("username")

	if username == "" {
		c.JSON(http.StatusBadRequest, errors.New("Username field is required!"))
		return
	}

	grpcRequest := &pb.FindUserByUsernameRequest{
		Username: username,
	}

	userProto, err := h.UserClient.FindUserByUsername(c.Request.Context(), grpcRequest)

	userModel := User{
		ID:       userProto.Id,
		Username: userProto.Username,
		Password: userProto.Password,
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, userModel)
}
