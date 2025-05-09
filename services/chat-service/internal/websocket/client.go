package websocket

import (
	"bytes"
	"net/http"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 1024 * 4
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

var Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	Hub    *Hub
	Conn   *websocket.Conn
	Send   chan []byte
	UserID string
	Logger *zap.Logger
}

func (c *Client) ReadPump() {
	if c.Logger == nil {
		c.Logger = logging.GetLogger().Named("WebSocketClient").With(zap.String("userID", c.UserID))
	}

	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
		c.Logger.Info("Read pump stopped, client unregistered", zap.String("remoteAddr", c.Conn.RemoteAddr().String()))
	}()
	c.Conn.SetReadLimit(maxMessageSize)
	_ = c.Conn.SetReadDeadline(time.Now().Add(pongWait))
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
		c.Hub.process <- &clientMessage{
			client:  c,
			message: message,
		}
	}
}

func (c *Client) WritePump() {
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
		case message, ok := <-c.Send:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.Logger.Info("Hub closed send channel, closing connection")
				_ = c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				c.Logger.Error("Failed to get next writer", zap.Error(err))
				return
			}
			_, _ = w.Write(message)
			n := len(c.Send)
			for i := 0; i < n; i++ {
				_, _ = w.Write(newline)
				_, _ = w.Write(<-c.Send)
			}

			if err := w.Close(); err != nil {
				c.Logger.Error("Failed to close writer", zap.Error(err))
				return
			}
		case <-ticker.C:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				c.Logger.Error("Failed to write ping message", zap.Error(err))
				return
			}
			c.Logger.Debug("Sent ping")
		}
	}
}

func (c *Client) sendMessage(messageType int, data []byte) error {
	c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
	return c.Conn.WriteMessage(messageType, data)
}

func (c *Client) sendJSON(v interface{}) error {
	c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
	return c.Conn.WriteJSON(v)
}
