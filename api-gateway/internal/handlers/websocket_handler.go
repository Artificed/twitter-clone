package handlers

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
	"github.com/gin-gonic/gin"
)

type WebsocketHandler struct {
	cfg *config.Config
}

func NewWebsocketHandler(cfg *config.Config) *WebsocketHandler {
	return &WebsocketHandler{cfg: cfg}
}

func (h *WebsocketHandler) HandleChatConnection(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		log.Println("[WebSocket Proxy] Error: user_id not found in context. Auth middleware might not have run.")
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated for WebSocket"})
		return
	}
	userIDStr, ok := userID.(string)
	if !ok {
		log.Printf("[WebSocket Proxy] Error: user_id in context is not a string: %T\n", userID)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error processing user ID"})
		return
	}

	// Target URL for the chat service (e.g., "chat-service:8081")
	target := h.cfg.ChatServiceAddress

	// Ensure target has scheme for URL parsing, default to http for internal service
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		target = "http://" + target // Use http for internal service communication
	}

	remote, err := url.Parse(target)
	if err != nil {
		log.Printf("[WebSocket Proxy] Error parsing target URL '%s': %v\n", target, err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to configure WebSocket proxy target"})
		return
	}

	proxy := httputil.NewSingleHostReverseProxy(remote)

	// Modify the request director to handle WebSocket upgrade headers and add UserID
	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = remote.Scheme // Use target scheme (http)
		req.URL.Host = remote.Host     // Use target host (chat-service:8081)
		req.URL.Path = "/ws"           // Target path on chat service
		req.Host = remote.Host         // Set Host header

		// Add the authenticated User ID (now guaranteed to exist)
		req.Header.Set("X-User-ID", userIDStr)

		// Required headers for WebSocket upgrade
		if _, ok := req.Header["User-Agent"]; !ok {
			// Explicitly disable User-Agent so it's not set to default value
			req.Header.Set("User-Agent", "")
		}
		req.Header.Set("Connection", "Upgrade")
		req.Header.Set("Upgrade", "websocket")
		req.Header.Set("Sec-WebSocket-Version", c.Request.Header.Get("Sec-WebSocket-Version"))
		req.Header.Set("Sec-WebSocket-Key", c.Request.Header.Get("Sec-WebSocket-Key"))
		req.Header.Set("Sec-WebSocket-Extensions", c.Request.Header.Get("Sec-WebSocket-Extensions"))
		req.Header.Set("Origin", c.Request.Header.Get("Origin")) // Pass origin for CheckOrigin on chat-service

		log.Printf("[WebSocket Proxy] Forwarding WebSocket request for user %s to %s%s\n", userIDStr, req.URL.Scheme, req.URL.Host+req.URL.Path)
	}

	// Modify response (optional, usually not needed for basic proxying)
	// proxy.ModifyResponse = func(resp *http.Response) error { ... }

	// Handle potential errors during proxying
	proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
		log.Printf("[WebSocket Proxy] Error during proxying to %s: %v\n", target, err)
		// Avoid writing JSON error if headers already sent (likely during WebSocket handshake)
		if _, ok := rw.(http.Hijacker); ok {
			// If connection can be hijacked, assume WebSocket upgrade failed mid-way
			// Close the connection abruptly if possible
			conn, _, hijackErr := rw.(http.Hijacker).Hijack()
			if hijackErr == nil {
				conn.Close()
			}
			return // Don't write further response
		}
		// If headers not sent, return a standard gateway error
		http.Error(rw, "Error connecting to chat service", http.StatusBadGateway)
	}

	proxy.ServeHTTP(c.Writer, c.Request)
	log.Printf("[WebSocket Proxy] Connection handler finished for user %s\n", userIDStr) // This might log before connection closes
}
