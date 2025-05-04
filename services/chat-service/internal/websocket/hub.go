package websocket

import (
	userClient "github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/client/user" // Import user client
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/logging"
	"go.uber.org/zap"
)

// Hub maintains the set of active clients and broadcasts messages to the
// clients.
type Hub struct {
	// Registered clients. Maps client pointer to boolean (true).
	clients map[*Client]bool

	// Inbound messages from the clients.
	Broadcast chan []byte // Exported

	// Register requests from the clients.
	Register chan *Client // Exported

	// Unregister requests from clients.
	Unregister chan *Client // Exported

	// Logger instance
	logger *zap.Logger

	// User Service Client
	userClient userClient.Client // Add this field
}

// NewHub creates a new Hub instance.
// Modify to accept userClient.Client
func NewHub(usrClient userClient.Client) *Hub {
	logger := logging.GetLogger().Named("WebSocketHub") // Get logger instance
	return &Hub{
		Broadcast:  make(chan []byte),  // Use exported name
		Register:   make(chan *Client), // Use exported name
		Unregister: make(chan *Client), // Use exported name
		clients:    make(map[*Client]bool),
		logger:     logger,
		userClient: usrClient, // Store the client
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register: // Use exported name
			h.clients[client] = true
			h.logger.Info("Client registered", zap.String("remoteAddr", client.Conn.RemoteAddr().String())) // Use client.Conn
		case client := <-h.Unregister: // Use exported name
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)                                                                                // Use client.Send
				h.logger.Info("Client unregistered", zap.String("remoteAddr", client.Conn.RemoteAddr().String())) // Use client.Conn
			}
		case message := <-h.Broadcast: // Use exported name
			// For now, broadcast to all clients. Later, you'll refine this
			// to send messages only to relevant chat participants.
			for client := range h.clients {
				select {
				case client.Send <- message: // Use client.Send
				default:
					// If the send buffer is full, assume the client is dead or stuck.
					close(client.Send) // Use client.Send
					delete(h.clients, client)
					h.logger.Warn("Client send buffer full, closing connection", zap.String("remoteAddr", client.Conn.RemoteAddr().String())) // Use client.Conn
				}
			}
		}
	}
}
