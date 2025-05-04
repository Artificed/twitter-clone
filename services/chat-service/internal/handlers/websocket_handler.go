// filepath: /Users/paultsai/Desktop/SLC/TPA/Web/TPA-Web/services/chat-service/internal/handlers/websocket_handler.go
package handlers

import (
	"net/http"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/websocket"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"go.uber.org/zap"
)

// ServeWs handles websocket requests from the peer.
func ServeWs(hub *websocket.Hub, w http.ResponseWriter, r *http.Request) {
	logger := logging.GetLogger() // Get logger instance

	// Here you would typically authenticate the user (e.g., via JWT in headers/query params)
	// and get their UserID before upgrading the connection.
	// For now, we'll skip authentication for simplicity.
	// Example: userID, err := authenticateUser(r)
	// if err != nil {
	//     http.Error(w, "Unauthorized", http.StatusUnauthorized)
	//     logger.Warn("WebSocket connection attempt failed authentication", zap.Error(err))
	// 	   return
	// }

	// Use the exported Upgrader
	conn, err := websocket.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Error("Failed to upgrade connection", zap.Error(err))
		return
	}
	logger.Info("WebSocket connection upgraded", zap.String("remoteAddr", conn.RemoteAddr().String()))

	// Use exported fields when creating the client
	client := &websocket.Client{
		Hub:    hub,
		Conn:   conn,
		Send:   make(chan []byte, 256), // Buffered channel
		Logger: logger,
		// UserID: userID, // Assign the authenticated UserID here
	}
	// Use exported Hub field to access the register channel
	client.Hub.Register <- client

	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines.
	// Call exported methods
	go client.WritePump()
	go client.ReadPump()
}
