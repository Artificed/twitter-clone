package main

import (
	"fmt"
	"net/http"

	// "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/config"
	// "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/config"
	userClient "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/client/user"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/handlers" // Import handlers
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/repositories"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/websocket" // Import websocket
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"go.uber.org/zap"
)

func main() {
	logger := logging.GetLogger()
	defer logger.Sync()

	conf := config.GetInstance()

	logger.Info("Attempting database migration...")
	db.Migrate()
	logger.Info("Migration attempted.")

	chatRepo := repositories.NewChatRepository()
	messageRepo := repositories.NewMessageRepository()

	// Initialize and run the WebSocket Hub
	usrClient, err := userClient.NewClient(conf.UserServiceAddress)
	if err != nil {
		logger.Fatal("Failed to connect to User Service", zap.Error(err), zap.String("address", conf.UserServiceAddress))
	}
	defer usrClient.Close()

	hub := websocket.NewHub(usrClient, chatRepo, messageRepo)
	go hub.Run()

	// Setup HTTP server for WebSocket connections
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handlers.ServeWs(hub, w, r)
	})

	serverAddr := fmt.Sprintf(":%s", conf.GRPCPort)
	logger.Info("Starting WebSocket server", zap.String("port", conf.GRPCPort))
	err = http.ListenAndServe(serverAddr, nil)
	if err != nil {
		logger.Fatal("ListenAndServe error", zap.Error(err))
	}
}
