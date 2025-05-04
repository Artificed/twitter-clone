package handlers

import (
	"context" // Import context
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
	auth_service "github.com/Acad600-TPA/WEB-PL-242/proto/auth" 
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"  
	"google.golang.org/grpc/status" 
)

type WebsocketHandler struct {
	chatServiceURL    *url.URL
	authServiceClient auth_service.AuthServiceClient
}

func NewWebsocketHandler(conf *config.Config, authClient auth_service.AuthServiceClient) *WebsocketHandler {
	chatURL, err := url.Parse(conf.ChatServiceAddress)
	if err != nil {
		log.Fatalf("Failed to parse chat service address: %v", err)
	}
	return &WebsocketHandler{
		chatServiceURL:    chatURL,
		authServiceClient: authClient, 
	}
}

func (h *WebsocketHandler) HandleChatConnection(c *gin.Context) {
	log.Println("[WebSocket Handler] Received connection attempt.")

	token := c.Query("access_token") 
	refreshToken := c.Query("refresh_token") 

	if token == "" {
		log.Println("[WebSocket Handler] Error: Missing 'access_token' query parameter.")
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: Missing authentication token in query parameters."})
		return
	}

	// Validate the token using the auth service gRPC client
	validateReq := &auth_service.VerifyTokenRequest{AuthToken: token, RefreshToken: refreshToken}
	validateResp, err := h.authServiceClient.VerifyToken(context.Background(), validateReq)

	if err != nil {
		log.Printf("[WebSocket Handler] Error validating token via gRPC: %v\n", err)
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.Unauthenticated:
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			default:
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate token"})
			}
		} else {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error during token validation"})
		}
		return
	}

	if !validateResp.Valid {
		log.Println("[WebSocket Handler] Token validation returned invalid.")
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
		return
	}

	// --- Use the VALIDATED User ID ---
	validatedUserID := validateResp.UserId
	log.Printf("[WebSocket Handler] Token validated successfully for UserID: %s\n", validatedUserID)

	// --- Set Header for Downstream Proxy ---
	// Set the X-User-Id header based on the *validated* token's user ID
	c.Request.Header.Set("X-User-Id", validatedUserID)
	log.Printf("[WebSocket Handler] Set 'X-User-Id' header for proxy: %s\n", validatedUserID)
	// --- End Auth ---

	// --- Create and Configure Reverse Proxy ---
	proxy := httputil.NewSingleHostReverseProxy(h.chatServiceURL)

	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = h.chatServiceURL.Scheme
		req.URL.Host = h.chatServiceURL.Host
		req.URL.Path = "/ws/chat" // Path for the chat service

		// Preserve essential headers for WebSocket upgrade
		req.Header.Set("Host", h.chatServiceURL.Host)
		req.Header.Set("X-Forwarded-Host", req.Header.Get("Host"))
		req.Header.Set("X-Real-IP", c.ClientIP())
		req.Header.Set("X-Forwarded-For", c.ClientIP())

		// Ensure the X-User-Id header is present (already set above)
		log.Printf("[WebSocket Proxy Director] Proxying request for UserID: %s, Target: %s://%s%s\n",
			req.Header.Get("X-User-Id"), // Log the header value being proxied
			req.URL.Scheme,
			req.URL.Host,
			req.URL.Path,
		)

		// Remove the query parameters now that auth is done, prevent them reaching chat-service
		req.URL.RawQuery = ""
	}

	proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
		log.Printf("[WebSocket Proxy] Error during proxying: %v\n", err)
		// Avoid writing header again if already written (e.g., after hijack)
		if _, ok := rw.(http.Hijacker); ok {
			log.Println("[WebSocket Proxy] Error occurred after connection hijack, cannot send standard HTTP error.")
			return
		}
		// Check if headers are already written before sending error
		// Simple check, might need refinement based on actual behavior
		if rw.Header().Get("X-Proxy-Error-Sent") != "true" {
			rw.Header().Set("X-Proxy-Error-Sent", "true") // Mark as sent
			http.Error(rw, "WebSocket proxy error", http.StatusBadGateway)
		}
	}

	// Serve the request using the proxy
	log.Println("[WebSocket Proxy] Serving HTTP request via proxy...")
	proxy.ServeHTTP(c.Writer, c.Request)
	log.Println("[WebSocket Proxy] Proxy ServeHTTP finished.")
}
