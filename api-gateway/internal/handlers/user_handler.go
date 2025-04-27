package handlers

import (
	"errors"
	"net/http"

	_ "github.com/Acad600-TPA/WEB-PL-242/api-gateway/docs"
	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/client/user"
	userdto "github.com/Acad600-TPA/WEB-PL-242/api-gateway/internal/dtos/user"
	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserHandler struct {
	UserClient user.Client
}

func NewUserHandler(userClient user.Client) *UserHandler {
	return &UserHandler{
		UserClient: userClient,
	}
}

// FindUserByUsername godoc
// @Summary Find user by username
// @Description Get a user by their username
// @Tags users
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} userdto.FindUserByUsernameResponse
// @Failure 400 {object} map[string]string "error": "Username field is required!" or gRPC InvalidArgument message
// @Failure 404 {object} map[string]string "error": "User not found"
// @Failure 500 {object} map[string]string "error": "Internal server error"
// @Failure 503 {object} map[string]string "error": "User service unavailable"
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
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.NotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
			case codes.Unavailable:
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "User service is temporarily unavailable"})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred communicating with the user service"})
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An internal server error occurred"})
		}
		return
	}

	userModel := userdto.FindUserByUsernameResponse{
		ID:       userProto.Id,
		Username: userProto.Username,
		Password: userProto.PasswordHash,
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, userModel)
}
