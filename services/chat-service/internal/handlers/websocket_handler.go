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

	// --- Read UserID from header ---
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		// This should ideally not happen if the API Gateway is configured correctly
		logger.Error("WebSocket connection attempt missing X-User-ID header")
		http.Error(w, "Unauthorized: Missing user identification", http.StatusUnauthorized)
		return
	}
	// --- End Read UserID ---

	// Use the exported Upgrader
	conn, err := websocket.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Error("Failed to upgrade connection", zap.String("userID", userID), zap.Error(err))
		return
	}
	// Include UserID in logs
	logger.Info("WebSocket connection upgraded", zap.String("remoteAddr", conn.RemoteAddr().String()), zap.String("userID", userID))

	// Use exported fields when creating the client
	client := &websocket.Client{
		Hub:    hub,
		Conn:   conn,
		Send:   make(chan []byte, 256), // Buffered channel
		Logger: logger,
		UserID: userID, // Assign the authenticated UserID here
	}
	// Use exported Hub field to access the register channel
	client.Hub.Register <- client

	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines.
	// Call exported methods
	go client.WritePump()
	go client.ReadPump()
}
