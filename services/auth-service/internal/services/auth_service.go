package services

import (
	"context"
	"errors"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/internal/client"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/pkg/utils"
)

func Login(username, password string) (*string, error) {
	userClient, conn, err := client.NewUserServiceClient()
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	req := &pb.FindUserByUsernameRequest{Username: username}
	res, err := userClient.FindUserByUsername(context.Background(), req)
	if err != nil {
		return nil, err
	}

	user := res.GetUser()
	authenticated := utils.VerifyPassword(user.PasswordHash, password)

	if !authenticated {
		return nil, errors.New("Incorrect password!")
	}

	tokenString, err := utils.CreateToken(user.Id, user.IsAdmin)
	if err != nil {
		return nil, err
	}

	return tokenString, nil
}
