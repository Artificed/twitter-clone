package main

import (
	"net/http"
	"os"
	"os/signal"
	"syscall"

	// "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/config"
	// "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/db"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/handlers"  // Import handlers
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/websocket" // Import websocket
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"go.uber.org/zap"
)

func main() {
	logger := logging.GetLogger()
	defer logger.Sync()

	// conf := config.GetInstance()
	// logger.Info("Listening on port", zap.String("port", conf.GRPCPort)) // Keep gRPC port info if needed, but we'll add HTTP port

	// logger.Info("Attempting database migration...")
	// db.Migrate()
	// logger.Info("Migration attempted.")

	// Initialize and run the WebSocket Hub
	hub := websocket.NewHub(logger)
	go hub.Run()

	// Setup HTTP server for WebSocket connections
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handlers.ServeWs(hub, w, r)
	})

	// Start HTTP server in a goroutine
	httpPort := "8081" // Choose a port for WebSocket, ensure it's different from gRPC if running both
	logger.Info("Starting WebSocket server", zap.String("port", httpPort))
	go func() {
		if err := http.ListenAndServe(":"+httpPort, nil); err != nil {
			logger.Fatal("WebSocket server failed to start", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down chat service...")
	logger.Info("Chat service shut down gracefully.")
}
