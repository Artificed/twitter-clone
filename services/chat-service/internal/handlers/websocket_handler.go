package handlers

import (
	"net/http"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/websocket"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"go.uber.org/zap"
)

func ServeWs(hub *websocket.Hub, w http.ResponseWriter, r *http.Request) {
	logger := logging.GetLogger() 

	userID := r.Header.Get("X-User-Id")
	if userID == "" {
		logger.Error("WebSocket connection attempt missing X-User-Id header")
		http.Error(w, "Unauthorized: Missing user identification", http.StatusUnauthorized)
		return
	}

	conn, err := websocket.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Error("Failed to upgrade connection", zap.String("userID", userID), zap.Error(err))
		return
	}

	logger.Info("WebSocket connection upgraded", zap.String("remoteAddr", conn.RemoteAddr().String()), zap.String("userID", userID))

	client := &websocket.Client{
		Hub:    hub,
		Conn:   conn,
		Send:   make(chan []byte, 256), 
		Logger: logger,
		UserID: userID,
	}
	client.Hub.Register <- client

	go client.WritePump()
	go client.ReadPump()
}
