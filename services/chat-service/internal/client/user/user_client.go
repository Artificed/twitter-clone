package user

import (
	"context"
	"fmt"
	"time"

	pb "github.com/Acad600-TPA/WEB-PL-242/proto/user"   
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging" 
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Client interface {
	GetUsersSummary(ctx context.Context, userIDs []string) ([]*pb.UserSummary, error)
	CheckUsersBlocked(ctx context.Context, userID_a, userID_b string) (aBlocksB bool, bBlocksA bool, err error)
	Close() error
}

type client struct {
	conn   *grpc.ClientConn
	client pb.UserServiceClient
	logger *zap.Logger
}

func NewClient(userServiceAddress string) (Client, error) {
	logger := logging.GetLogger().Named("UserServiceClient") 
	logger.Info("Attempting to connect to User Service", zap.String("address", userServiceAddress))

	conn, err := grpc.NewClient(userServiceAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		logger.Error("Failed to connect to User Service", zap.Error(err), zap.String("address", userServiceAddress))
		return nil, fmt.Errorf("did not connect: %w", err)
	}
	logger.Info("Successfully connected to User Service", zap.String("address", userServiceAddress))

	c := pb.NewUserServiceClient(conn)

	return &client{
		conn:   conn,
		client: c,
		logger: logger,
	}, nil
}

func (c *client) Close() error {
	if c.conn != nil {
		c.logger.Info("Closing connection to User Service")
		return c.conn.Close()
	}
	return nil
}

func (c *client) GetUsersSummary(ctx context.Context, userIDs []string) ([]*pb.UserSummary, error) {
	c.logger.Debug("Calling GetUsersSummary RPC", zap.Strings("userIDs", userIDs))

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req := &pb.GetUsersSummaryRequest{UserIds: userIDs}
	res, err := c.client.GetUsersSummary(ctx, req)
	if err != nil {
		c.logger.Error("GetUsersSummary RPC failed", zap.Error(err), zap.Strings("userIDs", userIDs))
		return nil, fmt.Errorf("gRPC GetUsersSummary failed: %w", err)
	}

	c.logger.Debug("GetUsersSummary RPC successful", zap.Int("count", len(res.GetUsers())), zap.Strings("userIDs", userIDs))
	return res.GetUsers(), nil
}

func (c *client) CheckUsersBlocked(ctx context.Context, userID_a, userID_b string) (aBlocksB bool, bBlocksA bool, err error) {
	c.logger.Debug("Calling CheckUsersBlocked RPC", zap.String("userID_a", userID_a), zap.String("userID_b", userID_b))

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	req := &pb.CheckUsersBlockedRequest{UserIdA: userID_a, UserIdB: userID_b}
	res, err := c.client.CheckUsersBlocked(ctx, req)
	if err != nil {
		c.logger.Error("CheckUsersBlocked RPC failed", zap.Error(err), zap.String("userID_a", userID_a), zap.String("userID_b", userID_b))
		st, ok := status.FromError(err)
		if ok {
			c.logger.Error("gRPC error details", zap.String("code", st.Code().String()), zap.String("message", st.Message()))
		}
		return false, false, fmt.Errorf("gRPC CheckUsersBlocked failed: %w", err)
	}

	c.logger.Debug("CheckUsersBlocked RPC successful", zap.String("userID_a", userID_a), zap.String("userID_b", userID_b), zap.Bool("aBlocksB", res.GetABlocksB()), zap.Bool("bBlocksA", res.GetBBlocksA()))
	return res.GetABlocksB(), res.GetBBlocksA(), nil
}
