package websocket

import (
	"bytes"
	"net/http"
	"time"

	// For UserID
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer.
	maxMessageSize = 1024 * 4 // 4KB limit for incoming messages
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

// Export the upgrader by capitalizing it
var Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// CheckOrigin should be implemented for production environments
	// to prevent CSRF attacks. For development, we can allow all origins.
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for now
	},
}

// Client is a middleman between the websocket connection and the hub.
// Export fields by capitalizing them
type Client struct {
	Hub *Hub // Exported

	// The websocket connection.
	Conn *websocket.Conn // Exported

	// Buffered channel of outbound messages.
	Send chan []byte // Exported

	// User ID associated with this client (set after authentication/identification)
	UserID string // Store as string for simplicity, parse to UUID when needed

	Logger *zap.Logger
}

// readPump pumps messages from the websocket connection to the hub.
// Export the method by capitalizing it
func (c *Client) ReadPump() {
	// Initialize logger if not passed during creation
	if c.Logger == nil {
		c.Logger = logging.GetLogger().Named("WebSocketClient").With(zap.String("userID", c.UserID))
	}

	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
		c.Logger.Info("Read pump stopped, client unregistered", zap.String("remoteAddr", c.Conn.RemoteAddr().String()))
	}()
	c.Conn.SetReadLimit(maxMessageSize)
	_ = c.Conn.SetReadDeadline(time.Now().Add(pongWait)) // Use underscore for error if not checking immediately
	c.Conn.SetPongHandler(func(string) error { _ = c.Conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.Logger.Error("WebSocket read error", zap.Error(err))
			} else {
				c.Logger.Info("WebSocket connection closed normally", zap.String("remoteAddr", c.Conn.RemoteAddr().String()))
			}
			break
		}
		message = bytes.TrimSpace(bytes.Replace(message, newline, space, -1))

		// Send the message along with the client to the Hub for processing
		c.Hub.process <- &clientMessage{
			client:  c,
			message: message,
		}
	}
}

// writePump pumps messages from the hub to the websocket connection.
// Export the method by capitalizing it
func (c *Client) WritePump() {
	// Initialize logger if not passed during creation
	if c.Logger == nil {
		c.Logger = logging.GetLogger().Named("WebSocketClient").With(zap.String("userID", c.UserID))
	}
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
		c.Logger.Info("Write pump stopped", zap.String("remoteAddr", c.Conn.RemoteAddr().String()))
	}()
	for {
		select {
		case message, ok := <-c.Send: // Use exported Send field
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait)) // Use underscore for error if not checking immediately
			if !ok {
				// The hub closed the channel.
				c.Logger.Info("Hub closed send channel, closing connection")
				_ = c.Conn.WriteMessage(websocket.CloseMessage, []byte{}) // Use underscore for error if not checking immediately
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				c.Logger.Error("Failed to get next writer", zap.Error(err))
				return
			}
			_, _ = w.Write(message) // Use underscore for error if not checking immediately

			// Add queued chat messages to the current websocket message.
			// This improves efficiency by batching messages.
			n := len(c.Send) // Use exported Send field
			for i := 0; i < n; i++ {
				_, _ = w.Write(newline)  // Write newline separator between messages
				_, _ = w.Write(<-c.Send) // Use underscore for error if not checking immediately
			}

			if err := w.Close(); err != nil {
				c.Logger.Error("Failed to close writer", zap.Error(err))
				return
			}
		case <-ticker.C:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait)) // Use underscore for error if not checking immediately
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				c.Logger.Error("Failed to write ping message", zap.Error(err))
				return
			}
			c.Logger.Debug("Sent ping")
		}
	}
}

// Helper function to send a message directly to this client
// Ensure thread safety if called from multiple goroutines (e.g., use a mutex or ensure calls only happen from Hub)
func (c *Client) sendMessage(messageType int, data []byte) error {
	// This function might need locking if accessed concurrently outside writePump
	c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
	return c.Conn.WriteMessage(messageType, data)
}

// Helper to send JSON message
func (c *Client) sendJSON(v interface{}) error {
	// This function might need locking if accessed concurrently outside writePump
	c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
	return c.Conn.WriteJSON(v)
}
