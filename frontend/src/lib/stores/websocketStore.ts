import { writable, get } from 'svelte/store';
import { JwtUtil } from '$lib/utils/jwt'; // Import JwtUtil
import { chatStore } from './chatStore'; // Import the chat store
import { toastStore } from './toastStore';
import { notificationStore } from './notificationStore'; // Import the notification store

// --- Message Type Constants ---
const MessageTypeSendMessage = 'SEND_MESSAGE';
const MessageTypeGetMessages = 'GET_MESSAGES';
const MessageTypeStartChat = 'START_CHAT';
const MessageTypeUnsendMessage = 'UNSEND_MESSAGE';
const MessageTypeGetChats = 'GET_CHATS'; // Client -> Server: Request chat list
const MessageTypeDeleteChat = 'DELETE_CHAT'; // Client -> Server: Request chat deletion
const MessageTypeAddParticipant = 'ADD_PARTICIPANT'; // Client -> Server: Request adding participant
const MessageTypeRemoveParticipant = 'REMOVE_PARTICIPANT'; // Client -> Server: Request removing participant

const MessageTypeNewMessage = 'NEW_MESSAGE';
const MessageTypeMessages = 'MESSAGES';
const MessageTypeMessageUnsent = 'MESSAGE_UNSENT';
const MessageTypeChatCreated = 'CHAT_CREATED';
const MessageTypeChatsList = 'CHATS_LIST'; // Server -> Client: Send chat list
const MessageTypeChatDeleted = 'CHAT_DELETED'; // Server -> Client: Notify chat deletion
const MessageTypeError = 'ERROR';
const MessageTypeUserInfo = 'USER_INFO';
const MessageTypeParticipantAdded = 'PARTICIPANT_ADDED'; // Server -> Client: Notify participant added
const MessageTypeParticipantRemoved = 'PARTICIPANT_REMOVED'; // Server -> Client: Notify participant removed

const MessageTypeGetNotifications = 'GET_NOTIFICATIONS';
const MessageTypeNotificationsList = 'NOTIFICATIONS_LIST';
const MessageTypeNewNotification = 'NEW_NOTIFICATION';

// --- Payload Interface Definitions ---

// Matches Go user.UserSummary (snake_case)
export interface UserSummary {
    id: string;
    name: string;
    username: string;
    profile_image_url: string;
    is_verified: boolean;
}

// Matches Go models.Message (snake_case)
export interface Message {
    id: string;
    chat_id: string;
    sender_id: string;
    content?: string;
    unsent_at?: string | null;
    created_at: string;
    updated_at: string;
    media?: string;
    media_type?: string;
}

// Matches Go models.Chat (snake_case)
export interface Chat {
    id: string;
    is_group: boolean;
    group_name?: string;
    group_image_url?: string;
    last_message_timestamp?: string | null;
    created_at: string;
    updated_at: string;
}

export interface Notification {
    id: string;
    receiver_id: string;
    sender_id: string;
    type: string; // e.g., "Like", "Follow"
    message?: string;
    thread_id?: string;
    community_id?: string;
    is_read: boolean;
    created_at: string;
    updated_at: string;
}

// Matches Go websocket.NotificationWithSender (snake_case)
export interface NotificationWithSender {
    id: string;
    receiver_id: string;
    sender_id: string;
    type: string;
    message?: string;
    thread_id?: string;
    community_id?: string;
    is_read: boolean;
    created_at: string;
    updated_at: string;
    sender?: UserSummary; // Embed sender details
}

// Client -> Server Payloads (snake_case)
export interface SendMessagePayload {
    chat_id: string;
    content: string;
    client_message_id?: string;
}

export interface GetMessagesPayload {
    chat_id: string;
    before?: string;
    limit?: number;
}

// Client -> Server: Delete Chat
export interface DeleteChatPayload {
    chat_id: string;
}

// Client -> Server: Add Participant
export interface AddParticipantPayload {
    chat_id: string;
    user_id: string;
}

// Client -> Server: Remove Participant
export interface RemoveParticipantPayload {
    chat_id: string;
    user_id: string;
}

export interface UnsendMessagePayload {
    message_id: string;
    chat_id: string;
}

export interface StartChatPayload {
    participant_ids: string[];
    is_group?: boolean;
    group_name?: string;
}

// Server -> Client Payloads (snake_case)
export interface NewMessagePayload {
    id: string;
    chat_id: string;
    sender_id: string;
    content?: string;
    created_at: string;
    updated_at: string;
    deleted_at?: string | null;
    sender?: UserSummary;
}

export interface MessagesPayload {
    chat_id: string;
    messages: NewMessagePayload[];
    has_more: boolean;
}

export interface MessageUnsentPayload {
    message_id: string;
    chat_id: string;
    user_id: string;
}

export interface ChatCreatedPayload {
    id: string;
    is_group: boolean;
    group_name?: string;
    group_image_url?: string;
    last_message_timestamp?: string | null;
    created_at: string;
    updated_at: string;
    participants?: UserSummary[];
}

export interface ChatDeletedPayload {
    chat_id: string;
    user_id: string; 
}

// Server -> Client: Participant Added
export interface ParticipantAddedPayload {
    chat_id: string;
    user: UserSummary; // Details of the user added
}

// Server -> Client: Participant Removed
export interface ParticipantRemovedPayload {
    chat_id: string;
    user_id: string; // ID of the user removed
}

export interface ErrorPayload {
    code?: number;
    message: string;
    ref_type?: string;
}

interface UserInfoPayload {
    chat_id: string;
    users: UserSummary[];
}

// Matches Go websocket.ChatSummary (snake_case)
export interface ChatSummary {
    id: string;
    is_group: boolean;
    group_name?: string;
    group_image_url?: string;
    last_message_timestamp?: string | null;
    created_at: string;
    updated_at: string;
    participants: UserSummary[];
}

export interface ChatsListPayload {
    chats: ChatSummary[];
}

export interface GetNotificationsPayload {
}

export interface NotificationsListPayload {
    notifications: NotificationWithSender[];
}

export interface NewNotificationPayload {
    id: string;
    receiver_id: string;
    sender_id: string;
    type: string;
    message?: string;
    thread_id?: string;
    community_id?: string;
    is_read: boolean;
    created_at: string;
    updated_at: string;
    sender?: UserSummary;
}

// Union type for all possible payloads
type MessagePayload =
    | SendMessagePayload
    | GetMessagesPayload
    | UnsendMessagePayload
    | StartChatPayload
    | GetMessagesPayload 
    | DeleteChatPayload 
    | AddParticipantPayload // Add new payload type
    | RemoveParticipantPayload // Add new payload type
    | GetNotificationsPayload
    | null 
    | NewMessagePayload
    | MessagesPayload
    | MessageUnsentPayload
    | ChatCreatedPayload
    | ChatsListPayload
    | ChatDeletedPayload
    | ParticipantAddedPayload // Add new payload type
    | ParticipantRemovedPayload // Add new payload type
    | NotificationsListPayload
    | NewNotificationPayload
    | ErrorPayload
    | UserInfoPayload
    | Record<string, unknown>; 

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

    const currentState = get(websocketStoreObject);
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
            _requestChatListInternal(); // Use internal function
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
            const currentStateBeforeClose = get(websocketStoreObject); // Get state before update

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

function disconnectWebSocketInternal() { // Rename internal function
    const currentState = get(websocketStoreObject); // Use exported store object
    if (currentState.socket) {
        console.log('Closing WebSocket connection intentionally.');
        reconnectAttempts = MAX_RECONNECT_ATTEMPTS; // Prevent reconnection attempts
        currentState.socket.close(1000, 'User disconnected'); // 1000 = Normal closure
        set(initialState); // Reset state immediately
    }
}

// Update sendMessage to accept the specific payload types
function _sendMessageInternal<T extends MessagePayload>(type: string, payload: T) {
    const currentState = get(websocketStoreObject); // Use exported store object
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
                chatStore.setFetchingMessages(getMessagesPayload.chat_id, true);
            }

        } catch (error) {
            console.error('Failed to stringify or send WebSocket message:', error);
        }
    } else {
        console.error('Cannot send message: WebSocket is not connected.');
    }
}

// Internal function to request chat list
function _requestChatListInternal() {
    console.log('Requesting chat list (internal)...');
    _sendMessageInternal(MessageTypeGetChats, null); // No payload needed for GET_CHATS
}

// Update handleIncomingMessage to call chatStore and notificationStore functions
function handleIncomingMessage(message: BaseMessage) {
    console.log('Handling incoming message:', message.type, message.payload);

    // Use type guards based on message.type to safely access payload properties
    switch (message.type) {
        // --- Chat Message Handling ---
        case MessageTypeNewMessage:
            if (message.payload && typeof message.payload === 'object') {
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
            if (message.payload && typeof message.payload === 'object' && 'message_id' in message.payload) {
                // Cast is safe after check
                chatStore.processMessageUnsent(message.payload as MessageUnsentPayload);
            }
            break;
        case MessageTypeChatCreated:
            if (message.payload && typeof message.payload === 'object' && 'id' in message.payload) {
                // Cast is safe after check
                chatStore.processChatCreated(message.payload as ChatCreatedPayload);
            }
            break;
        case MessageTypeChatsList: // Handle chat list
            if (message.payload && typeof message.payload === 'object' && 'chats' in message.payload) {
                // Cast is safe after check
                chatStore.processChatList(message.payload as ChatsListPayload);
            }
            break;
        case MessageTypeChatDeleted: // Handle chat deletion notification
            if (message.payload && typeof message.payload === 'object' && 'chat_id' in message.payload) {
                // Cast is safe after check
                chatStore.processChatDeleted(message.payload as ChatDeletedPayload);
            }
            break;
        case MessageTypeParticipantAdded: // Handle participant added notification
            if (message.payload && typeof message.payload === 'object' && 'chat_id' in message.payload && 'user' in message.payload) {
                chatStore.processParticipantAdded(message.payload as ParticipantAddedPayload);
            }
            break;
        case MessageTypeParticipantRemoved: // Handle participant removed notification
            if (message.payload && typeof message.payload === 'object' && 'chat_id' in message.payload && 'user_id' in message.payload) {
                chatStore.processParticipantRemoved(message.payload as ParticipantRemovedPayload);
            }
            break;

        // --- Notification Message Handling ---
        case MessageTypeNotificationsList:
            if (message.payload && typeof message.payload === 'object' && 'notifications' in message.payload) {
                const payload = message.payload as NotificationsListPayload;
                console.log(`Received notification history: ${payload.notifications.length} items`);
                notificationStore.setNotifications(payload.notifications); // Use notificationStore
            }
            break;
        case MessageTypeNewNotification:
            if (message.payload && typeof message.payload === 'object' && 'id' in message.payload) {
                const payload = message.payload as NewNotificationPayload;
                console.log(`Received new real-time notification: Type=${payload.type}, Sender=${payload.sender?.username || payload.sender_id}`);
                notificationStore.addNotification(payload); // Use notificationStore
                toastStore.show(
                    `New Notification: ${payload.type}`,
                    `From: ${payload.sender?.name || 'System'} ${payload.message ? `- ${payload.message}` : ''}`,
                    'info' // Or map type to toast level
                );
            }
            break;

        // --- Other Message Handling ---
        case MessageTypeError:
             if (message.payload && typeof message.payload === 'object' && 'message' in message.payload) {
                toastStore.show("Error sending message!", String(message.payload.message), "error")
            }
            break;
        case MessageTypeUserInfo:
             if (message.payload && typeof message.payload === 'object' && 'users' in message.payload) {
                const payload = message.payload as UserInfoPayload;
                console.log('Received user info for chat:', payload.chat_id, payload.users.length);
            }
            break;
        default:
            console.warn('Received unhandled message type:', message.type);
    }
}

// --- Manual Connection Trigger ---
// Call this function after successful login or when auth state might have changed positively
function checkAndConnectInternal() { // Rename internal function
    if (typeof window !== 'undefined') {
        const currentState = get(websocketStoreObject); // Use exported store object
        if (isAuthenticated() && currentState.status === 'disconnected') {
            console.log('Auth state valid, attempting WebSocket connection...');
            reconnectAttempts = 0; // Reset attempts when manually triggered
            connectWebSocket(); // Call the internal connect function
        } else if (!isAuthenticated() && currentState.status !== 'disconnected') {
            console.log('Auth state invalid, ensuring WebSocket is disconnected...');
            disconnectWebSocketInternal(); // Call the internal disconnect function
        }
    }
}

// Export the store instance itself
const websocketStoreObject = {
    subscribe,
    // Expose status if needed:
    // status: derived(websocketStore, $s => $s.status),
};

// Export actions separately for components to call
const websocketActions = {
    connect: connectWebSocket, // Consider if this should be exposed or only triggered by checkAndConnect
    disconnect: disconnectWebSocketInternal,
    checkAndConnect: checkAndConnectInternal,

    // Specific message sending actions:
    sendChatMessage: (payload: SendMessagePayload) => {
        _sendMessageInternal(MessageTypeSendMessage, payload);
    },
    requestMessages: (payload: GetMessagesPayload) => {
        _sendMessageInternal(MessageTypeGetMessages, payload);
    },
    unsendMessage: (payload: UnsendMessagePayload) => {
        _sendMessageInternal(MessageTypeUnsendMessage, payload);
    },
    startChat: (payload: StartChatPayload) => {
        _sendMessageInternal(MessageTypeStartChat, payload);
    },
    requestChatList: () => { // Expose chat list request
         _requestChatListInternal();
    },
    deleteChat: (payload: DeleteChatPayload) => { // Action to delete a chat
        _sendMessageInternal(MessageTypeDeleteChat, payload);
    },
    addParticipant: (payload: AddParticipantPayload) => { // Action to add a participant
        _sendMessageInternal(MessageTypeAddParticipant, payload);
    },
    removeParticipant: (payload: RemoveParticipantPayload) => { // Action to remove a participant
        _sendMessageInternal(MessageTypeRemoveParticipant, payload);
    },
    requestNotifications: (payload: GetNotificationsPayload = {}) => { // Action to request notification history
        _sendMessageInternal(MessageTypeGetNotifications, payload);
    },
    // Add other actions as needed, e.g., sendTypingIndicator
};

// Default export (optional, depends on usage preference)
// export default websocketStore;

// Named exports are generally clearer
export { websocketStoreObject as websocketStore, websocketActions };

export type { WebSocketStatus }; // Export status enum if needed elsewhere

// --- Optional: Listen for storage changes ---
if (typeof window !== 'undefined') {
    window.addEventListener('storage', (event) => {
        // If access_token or refresh_token changed in another tab
        if (event.key === 'access_token' || event.key === 'refresh_token') {
            console.log('Storage event detected for auth token, re-checking WebSocket connection status.');
            // Give a slight delay for potential redirects or other actions
            setTimeout(checkAndConnectInternal, 500);
        }
    });

    // Initial check on load
    // Use setTimeout to ensure localStorage is definitely available and other scripts might have run
    setTimeout(checkAndConnectInternal, 100);
}
// --- End Optional Listener ---
