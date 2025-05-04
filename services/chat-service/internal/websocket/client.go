// filepath: /Users/paultsai/Desktop/SLC/TPA/Web/TPA-Web/services/chat-service/internal/websocket/client.go
package websocket

import (
	"bytes"
	"net/http"
	"time"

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
	maxMessageSize = 512 // Adjust as needed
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

	Logger *zap.Logger // Exported

	// Add UserID or other identifying information here
	UserID string
}

// readPump pumps messages from the websocket connection to the hub.
// Export the method by capitalizing it
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c                                                                             // Use exported Hub field
		c.Conn.Close()                                                                                    // Use exported Conn field
		c.Logger.Info("Client ReadPump finished", zap.String("remoteAddr", c.Conn.RemoteAddr().String())) // Use exported Logger and Conn fields
	}()
	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error { c.Conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.Logger.Error("Unexpected WebSocket close error", zap.Error(err))
			} else {
				c.Logger.Info("WebSocket closed normally or expected error", zap.Error(err))
			}
			break
		}
		message = bytes.TrimSpace(bytes.Replace(message, newline, space, -1))
		// Here, you would typically parse the message (e.g., JSON)
		// and potentially route it based on content (e.g., target chat ID)
		// before broadcasting. For now, we just broadcast raw bytes.
		c.Hub.Broadcast <- message // Use exported Hub field
		c.Logger.Debug("Message received", zap.ByteString("message", message))
	}
}

// writePump pumps messages from the hub to the websocket connection.
// Export the method by capitalizing it
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()                                                                                     // Use exported Conn field
		c.Logger.Info("Client WritePump finished", zap.String("remoteAddr", c.Conn.RemoteAddr().String())) // Use exported Logger and Conn fields
	}()
	for {
		select {
		case message, ok := <-c.Send: // Use exported Send field
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait)) // Use exported Conn field
			if !ok {
				// The hub closed the channel.
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				c.Logger.Info("Hub closed channel, sending close message") // Use exported Logger field
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				c.Logger.Error("Failed to get next writer", zap.Error(err)) // Use exported Logger field
				return
			}
			w.Write(message)

			// Add queued chat messages to the current websocket message.
			n := len(c.Send) // Use exported Send field
			for i := 0; i < n; i++ {
				w.Write(newline)
				w.Write(<-c.Send) // Use exported Send field
			}

			if err := w.Close(); err != nil {
				c.Logger.Error("Failed to close writer", zap.Error(err)) // Use exported Logger field
				return
			}
			c.Logger.Debug("Message sent", zap.ByteString("message", message)) // Use exported Logger field
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait)) // Use exported Conn field
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				c.Logger.Error("Failed to send ping", zap.Error(err)) // Use exported Logger field
				return
			}
			c.Logger.Debug("Ping sent") // Use exported Logger field
		}
	}
}
