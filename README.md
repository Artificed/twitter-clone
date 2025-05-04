# TPA-Web

## Chat Feature Architecture Notes

*   **Entry Point:** API Gateway (`/ws/chat`)
*   **Authentication:** Handled by API Gateway middleware before WebSocket upgrade.
*   **Connection Flow:** Frontend <-> WebSocket <-> API Gateway (Auth + Proxy) <-> WebSocket <-> Chat Service
*   **Internal Communication:** Chat Service uses gRPC to communicate with User Service, Auth Service, etc.
*   **Chat Service Responsibilities:** Manages WebSocket connections, handles real-time message logic, interacts with chat-related DB tables, calls other services via gRPC for user data/validation.

## Chat Feature Implementation Checklist

**Foundation & Setup:**
- [x] Set up basic WebSocket server (Hub, Client, Handler) in Chat Service
- [ ] Define WebSocket message structure (JSON) (`internal/websocket/message.go`)
- [ ] Configure API Gateway to authenticate and proxy `/ws/chat` requests to Chat Service
- [ ] Implement mechanism to pass authenticated UserID from API Gateway to Chat Service (e.g., header during proxy)
- [ ] Implement gRPC client(s) in Chat Service (e.g., for User Service)
- [ ] Define and migrate DB models in Chat Service (`chats`, `chat_participants`, `messages`, `message_medias`)
- [ ] Implement DB repositories in Chat Service for chat models

**Core Chat Logic (Chat Service):**
- [ ] Handle incoming WebSocket messages (parsing JSON based on `type`)
- [ ] Associate incoming WebSocket connections with authenticated UserIDs
- [ ] Implement authorization checks (e.g., user is participant, not blocked)
- [ ] Implement `HandleCreateChat` service logic (1-to-1 and group)
- [ ] Implement `HandleSendMessage` service logic (saving text/media messages)
- [ ] Implement intelligent message broadcasting (Hub sends only to relevant, connected participants)
- [ ] Implement `HandleGetChatHistory` / `HandleLoadOlderMessages` service logic

**Features (Backend - Chat Service):**
- [ ] Send/receive text messages with timestamps
- [ ] Send/receive media (images, GIFs, videos) - *Requires storage integration strategy (e.g., frontend uploads, service saves URL)*
- [ ] Implement `HandleAddParticipant` service logic
- [ ] Implement `HandleRemoveParticipant` service logic
- [ ] Implement `HandleUnsendMessage` service logic (with 1-minute check)
- [ ] Implement `HandleDeleteConversation` service logic (user-specific view)
- [ ] Implement chat/message search logic (if handled by backend)
- [ ] Implement typing indicators logic
- [ ] Implement read receipts logic

**Frontend Integration (Svelte):**
- [ ] Establish and manage WebSocket connection
- [ ] Send/receive structured JSON messages
- [ ] Build UI for chat list (fetching user's chats)
- [ ] Build UI for chat window (displaying messages, input field, timestamps, media)
- [ ] Build UI for creating new chats (1-to-1 user search, group participant selection)
- [ ] Build UI for managing group participants (add/remove)
- [ ] Build UI for media upload/display
- [ ] Build UI for message actions (unsend, delete - if applicable)
- [ ] Build UI for chat search
- [ ] Handle real-time updates (new messages, typing indicators, read receipts, participant changes)

