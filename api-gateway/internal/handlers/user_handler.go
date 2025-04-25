package handlers

import (
	"errors"
	"net/http"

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
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, userProto)
}
