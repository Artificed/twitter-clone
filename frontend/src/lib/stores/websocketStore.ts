import { writable, get } from 'svelte/store';
import { JwtUtil } from '$lib/utils/jwt'; // Import JwtUtil
import { chatStore } from './chatStore'; // Import the chat store

// --- Message Type Constants ---
const MessageTypeSendMessage = 'SEND_MESSAGE';
const MessageTypeGetMessages = 'GET_MESSAGES';
const MessageTypeStartChat = 'START_CHAT';
const MessageTypeUnsendMessage = 'UNSEND_MESSAGE';
const MessageTypeGetChats = 'GET_CHATS'; // Client -> Server: Request chat list
const MessageTypeNewMessage = 'NEW_MESSAGE';
const MessageTypeMessages = 'MESSAGES';
const MessageTypeMessageUnsent = 'MESSAGE_UNSENT';
const MessageTypeChatCreated = 'CHAT_CREATED';
const MessageTypeChatsList = 'CHATS_LIST'; // Server -> Client: Send chat list
const MessageTypeError = 'ERROR';
const MessageTypeUserInfo = 'USER_INFO';
// Add other types like USER_PRESENCE, TYPING if needed

// --- Payload Interface Definitions ---

// Matches Go models.Message (simplified)
export interface Message {
    id: string;
    chatId: string;
    senderId: string;
    content?: string; // Optional if media exists
    // media?: any[]; // Define media structure if used
    createdAt: string; // ISO 8601 date string
    updatedAt: string; // ISO 8601 date string
    deletedAt?: string | null; // ISO 8601 date string or null
}

// Matches Go models.Chat (simplified)
export interface Chat {
    id: string;
    isGroup: boolean;
    groupName?: string;
    groupImageURL?: string;
    lastMessageTimestamp?: string | null; // ISO 8601 date string or null
    createdAt: string; // ISO 8601 date string
    updatedAt: string; // ISO 8601 date string
}

// Matches Go websocket.UserSummary
export interface UserSummary {
    id: string;
    name: string;
    username: string;
    profileImageUrl: string;
    isVerified: boolean;
}

// Client -> Server Payloads
export interface SendMessagePayload {
    chatId: string;
    content: string;
    clientMessageId?: string;
}

export interface GetMessagesPayload {
    chatId: string;
    before?: string; // ISO 8601 date string
    limit?: number;
}

export interface UnsendMessagePayload {
    messageId: string;
    chatId: string;
}

export interface StartChatPayload {
    participantIds: string[];
    isGroup?: boolean;
    groupName?: string;
    // groupImageUrl?: string;
}

// Server -> Client Payloads
export interface NewMessagePayload {
    // Embeds Message fields directly in Go, mimic here
    id: string;
    chatId: string;
    senderId: string;
    content?: string;
    createdAt: string;
    updatedAt: string;
    deletedAt?: string | null;
    sender?: UserSummary; // Added sender info
}

export interface MessagesPayload {
    chatId: string;
    messages: NewMessagePayload[];
    hasMore: boolean;
}

export interface MessageUnsentPayload {
    messageId: string;
    chatId: string;
    userId: string; // User who unsent
}

export interface ChatCreatedPayload {
    // Embeds Chat fields directly in Go, mimic here
    id: string;
    isGroup: boolean;
    groupName?: string;
    groupImageURL?: string;
    lastMessageTimestamp?: string | null;
    createdAt: string;
    updatedAt: string;
    participants?: UserSummary[]; // Added participant info
}

export interface ErrorPayload {
    code?: number;
    message: string;
    refType?: string; // Original message type causing error
}

interface UserInfoPayload {
    chatId: string;
    users: UserSummary[];
}

// Matches Go websocket.ChatSummary (used in CHATS_LIST)
export interface ChatSummary {
    id: string;
    isGroup: boolean;
    groupName?: string;
    groupImageURL?: string;
    lastMessageTimestamp?: string | null; // ISO 8601 date string or null
    createdAt: string; // ISO 8601 date string
    updatedAt: string; // ISO 8601 date string
    participants: UserSummary[]; // Array of participants
}

export interface ChatsListPayload {
    chats: ChatSummary[];
}

// Union type for all possible payloads
type MessagePayload =
    | SendMessagePayload
    | GetMessagesPayload
    | UnsendMessagePayload
    | StartChatPayload
    | GetMessagesPayload // Added GetMessagesPayload here, assuming it was missing
    | null // Payload for GET_CHATS is null/empty
    | NewMessagePayload
    | MessagesPayload
    | MessageUnsentPayload
    | ChatCreatedPayload
    | ChatsListPayload // Added ChatsListPayload
    | ErrorPayload
    | UserInfoPayload
    | Record<string, unknown>; // Fallback for unknown types


// --- Base Message Structure ---
interface BaseMessage {
    type: string; // Use string and switch/guard, or use discriminated union with literal types
    payload: MessagePayload; // Use the union type
}


// --- WebSocket Store State ---
type WebSocketStatus = 'disconnected' | 'connecting' | 'connected' | 'error';

interface WebSocketState {
    socket: WebSocket | null;
    status: WebSocketStatus;
    lastError: Event | null;
}

const initialState: WebSocketState = {
    socket: null,
    status: 'disconnected',
    lastError: null,
};

const { subscribe, set, update } = writable<WebSocketState>(initialState);

let reconnectAttempts = 0;
const MAX_RECONNECT_ATTEMPTS = 5;
const RECONNECT_DELAY_MS = 3000;

// --- Configuration ---
// TODO: Make this configurable (e.g., via a config file or global variable)
// Use ws:// for local dev, wss:// for production with HTTPS
const WEBSOCKET_URL = 'ws://localhost:8080/ws/chat';
// --- End Configuration ---

// --- Authentication Check Helper ---
function isAuthenticated(): boolean {
    if (typeof window === 'undefined') return false; // Not authenticated server-side
    const token = localStorage.getItem('access_token');
    if (!token) {
        return false;
    }
    // Check if token is expired
    return !JwtUtil.isTokenExpired(token);
}
// --- End Authentication Check Helper ---


function connectWebSocket() {
    // Check if running in a browser environment
    if (typeof window === 'undefined') return;

    const currentState = get(websocketStore);
    if (currentState.socket && currentState.status === 'connected') {
        console.log('WebSocket already connected.');
        return;
    }
    if (currentState.status === 'connecting') {
        console.log('WebSocket connection attempt already in progress.');
        return;
    }

    // Check authentication status using the helper
    if (!isAuthenticated()) {
        console.warn('WebSocket connection requires authentication. Please log in.');
        // Ensure state is disconnected if we explicitly check and fail
        if (currentState.status !== 'disconnected') {
             set({ ...initialState, status: 'disconnected' });
        }
        return;
    }

    const accessToken = localStorage.getItem('access_token');
    const refreshToken = localStorage.getItem('refresh_token');

    // --- Build URL with Query Parameters ---
    let wsUrl = WEBSOCKET_URL; // e.g., 'ws://localhost:8080/ws/chat'
    const params = new URLSearchParams();
    if (accessToken) {
        params.append('access_token', accessToken);
    }
    if (refreshToken) {
        params.append('refresh_token', refreshToken);
    }

    // Only append query string if there are parameters
    const queryString = params.toString();
    if (queryString) {
        wsUrl += `?${queryString}`;
    }
    // --- End URL building ---

    update((state) => ({ ...state, status: 'connecting', lastError: null }));

    try {
        // --- Use the constructed wsUrl ---
        const socket = new WebSocket(wsUrl);
        // --- End URL usage change ---

        socket.onopen = () => {
            console.log('WebSocket connection established.');
            update((state) => ({ ...state, socket: socket, status: 'connected' }));
            reconnectAttempts = 0; 
            // --- Automatically request chat list on connection ---
            requestChatList();
            // --- End auto-request ---
        };

        socket.onmessage = (event) => {
            console.log('WebSocket message received:', event.data);
            try {
                const message: BaseMessage = JSON.parse(event.data);
                handleIncomingMessage(message);
            } catch (error) {
                console.error('Failed to parse WebSocket message:', error);
            }
        };

        socket.onerror = (error) => {
            console.error('WebSocket error:', error);
            update((state) => ({ ...state, status: 'error', lastError: error }));
            // Don't automatically close here, let onclose handle it
        };

        socket.onclose = (event) => {
            console.log(`WebSocket connection closed: Code=${event.code}, Reason=${event.reason}`);
            const currentStateBeforeClose = get(websocketStore); // Get state before update

            // Only update state if this is the currently active socket closing
            if (currentStateBeforeClose.socket === socket) {
                update((state) => ({ ...state, socket: null, status: 'disconnected' }));

                // Check auth status again before attempting reconnect
                const stillAuthenticated = isAuthenticated();

                // Attempt to reconnect if not closed intentionally and user is still logged in
                if (stillAuthenticated && event.code !== 1000 && reconnectAttempts < MAX_RECONNECT_ATTEMPTS) { // 1000 = Normal Closure
                    reconnectAttempts++;
                    console.log(`Attempting to reconnect WebSocket (Attempt ${reconnectAttempts}/${MAX_RECONNECT_ATTEMPTS})...`);
                    setTimeout(connectWebSocket, RECONNECT_DELAY_MS);
                } else if (stillAuthenticated && reconnectAttempts >= MAX_RECONNECT_ATTEMPTS) {
                    console.error('Max WebSocket reconnect attempts reached.');
                } else if (!stillAuthenticated) {
                    console.log('User logged out, not attempting WebSocket reconnect.');
                }
            } else {
                 console.log('Ignoring close event from an old socket instance.');
            }
        };

    } catch (error) {
        console.error('Failed to create WebSocket:', error);
        update((state) => ({ ...initialState, status: 'error', lastError: error instanceof Event ? error : null }));
    }
}

function disconnectWebSocket() {
    const currentState = get(websocketStore);
    if (currentState.socket) {
        console.log('Closing WebSocket connection intentionally.');
        reconnectAttempts = MAX_RECONNECT_ATTEMPTS; // Prevent reconnection attempts
        currentState.socket.close(1000, 'User disconnected'); // 1000 = Normal closure
        set(initialState); // Reset state immediately
    }
}

// Update sendMessage to accept the specific payload types
function sendMessage<T extends MessagePayload>(type: string, payload: T) {
    const currentState = get(websocketStore);
    if (currentState.socket && currentState.status === 'connected') {
        try {
            // Construct the message object - type checking happens here
            const message: BaseMessage = { type, payload };
            const messageString = JSON.stringify(message);
            console.log('Sending WebSocket message:', messageString);
            currentState.socket.send(messageString);

            // If sending GET_MESSAGES, mark the chat as fetching
            if (type === MessageTypeGetMessages) {
                const getMessagesPayload = payload as GetMessagesPayload;
                chatStore.setFetchingMessages(getMessagesPayload.chatId, true);
            }

        } catch (error) {
            console.error('Failed to stringify or send WebSocket message:', error);
        }
    } else {
        console.error('Cannot send message: WebSocket is not connected.');
    }
}

// --- Add function to request chat list ---
function requestChatList() {
    console.log('Requesting chat list...');
    sendMessage(MessageTypeGetChats, null); // No payload needed for GET_CHATS
}
// --- End function ---

// Update handleIncomingMessage to call chatStore functions
function handleIncomingMessage(message: BaseMessage) {
    console.log('Handling incoming message:', message.type, message.payload);

    // Use type guards based on message.type to safely access payload properties
    switch (message.type) {
        case MessageTypeNewMessage:
            if (message.payload && typeof message.payload === 'object' && 'chatId' in message.payload) {
                // Cast is safe after check
                chatStore.processNewMessage(message.payload as NewMessagePayload);
            }
            break;
        case MessageTypeMessages:
             if (message.payload && typeof message.payload === 'object' && 'messages' in message.payload) {
                // Cast is safe after check
                chatStore.processMessagesBatch(message.payload as MessagesPayload);
            }
            break;
        case MessageTypeMessageUnsent:
            if (message.payload && typeof message.payload === 'object' && 'messageId' in message.payload) {
                // Cast is safe after check
                chatStore.processMessageUnsent(message.payload as MessageUnsentPayload);
            }
            break;
        case MessageTypeChatCreated:
            if (message.payload && typeof message.payload === 'object' && 'isGroup' in message.payload) {
                // Cast is safe after check
                chatStore.processChatCreated(message.payload as ChatCreatedPayload);
            }
            break;
        case MessageTypeChatsList: // Handle the list of chats
            if (message.payload && typeof message.payload === 'object' && 'chats' in message.payload) {
                // Cast is safe after check
                chatStore.processChatList(message.payload as ChatsListPayload);
            }
            break;
        case MessageTypeError:
             if (message.payload && typeof message.payload === 'object' && 'message' in message.payload) {
                const payload = message.payload as ErrorPayload;
                console.error('Received error from WebSocket:', payload.message, 'Code:', payload.code, 'RefType:', payload.refType);
                // TODO: Update chatStore or a dedicated error store with this error
                // Example: chatStore.setError(payload.message);
                // If the error relates to fetching messages, mark fetching as false
                if (payload.refType === MessageTypeGetMessages && 'chatId' in payload) {
                    // Need chatId in error payload to know which chat failed
                    // chatStore.setFetchingMessages(payload.chatId, false);
                }
            }
            break;
        case MessageTypeUserInfo:
             if (message.payload && typeof message.payload === 'object' && 'users' in message.payload) {
                const payload = message.payload as UserInfoPayload;
                console.log('Received user info for chat:', payload.chatId, payload.users.length);
                // TODO: Update user info store/cache or potentially update participants in chatStore
                // chatStore.updateParticipants(payload.chatId, payload.users); // Example if function exists
            }
            break;
        // Add cases for other message types (USER_PRESENCE, TYPING, etc.)
        default:
            console.warn('Received unhandled WebSocket message type:', message.type);
    }
}

// --- Manual Connection Trigger ---
// Call this function after successful login or when auth state might have changed positively
function checkAndConnect() {
    if (typeof window !== 'undefined') {
        const currentState = get(websocketStore);
        if (isAuthenticated() && currentState.status === 'disconnected') {
            console.log('Auth state valid, attempting WebSocket connection...');
            reconnectAttempts = 0; // Reset attempts when manually triggered
            connectWebSocket();
        } else if (!isAuthenticated() && currentState.status !== 'disconnected') {
            console.log('Auth state invalid, ensuring WebSocket is disconnected...');
            disconnectWebSocket();
        }
    }
}
// --- End Manual Connection Trigger ---


// Export the store and actions
export const websocketStore = {
    subscribe,
    connect: connectWebSocket, // Keep direct connect available if needed
    disconnect: disconnectWebSocket,
    sendMessage,
    // Expose specific message sending functions
    sendChatMessage: (payload: SendMessagePayload) => sendMessage(MessageTypeSendMessage, payload),
    requestMessages: (payload: GetMessagesPayload) => sendMessage(MessageTypeGetMessages, payload),
    startChat: (payload: StartChatPayload) => sendMessage(MessageTypeStartChat, payload),
    unsendMessage: (payload: UnsendMessagePayload) => sendMessage(MessageTypeUnsendMessage, payload),
    requestChatList: requestChatList, // Expose the new function
    // Expose the manual check/connect function
    checkAndConnect,
};

// --- Optional: Listen for storage changes ---
if (typeof window !== 'undefined') {
    window.addEventListener('storage', (event) => {
        // If access_token or refresh_token changed in another tab
        if (event.key === 'access_token' || event.key === 'refresh_token') {
            console.log('Storage event detected for auth token, re-checking WebSocket connection status.');
            // Give a slight delay for potential redirects or other actions
            setTimeout(checkAndConnect, 500);
        }
    });

    // Initial check on load
    // Use setTimeout to ensure localStorage is definitely available and other scripts might have run
    setTimeout(checkAndConnect, 100);
}
// --- End Optional Listener ---
