import { writable, get } from 'svelte/store';
import { JwtUtil } from '$lib/utils/jwt';
import { chatStore } from './chatStore';
import { toastStore } from './toastStore';
import { notificationStore } from './notificationStore';

const MessageTypeSendMessage = 'SEND_MESSAGE';
const MessageTypeGetMessages = 'GET_MESSAGES';
const MessageTypeStartChat = 'START_CHAT';
const MessageTypeUnsendMessage = 'UNSEND_MESSAGE';
const MessageTypeGetChats = 'GET_CHATS';
const MessageTypeDeleteChat = 'DELETE_CHAT';
const MessageTypeAddParticipant = 'ADD_PARTICIPANT';
const MessageTypeRemoveParticipant = 'REMOVE_PARTICIPANT';

const MessageTypeNewMessage = 'NEW_MESSAGE';
const MessageTypeMessages = 'MESSAGES';
const MessageTypeMessageUnsent = 'MESSAGE_UNSENT';
const MessageTypeChatCreated = 'CHAT_CREATED';
const MessageTypeChatsList = 'CHATS_LIST';
const MessageTypeChatDeleted = 'CHAT_DELETED';
const MessageTypeError = 'ERROR';
const MessageTypeUserInfo = 'USER_INFO';
const MessageTypeParticipantAdded = 'PARTICIPANT_ADDED';
const MessageTypeParticipantRemoved = 'PARTICIPANT_REMOVED';

const MessageTypeGetNotifications = 'GET_NOTIFICATIONS';
const MessageTypeNotificationsList = 'NOTIFICATIONS_LIST';
const MessageTypeNewNotification = 'NEW_NOTIFICATION';

export interface UserSummary {
    id: string;
    name: string;
    username: string;
    profile_image_url: string;
    is_verified: boolean;
}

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
    type: string;
    message?: string;
    thread_id?: string;
    community_id?: string;
    is_read: boolean;
    created_at: string;
    updated_at: string;
}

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
    sender?: UserSummary;
}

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

export interface DeleteChatPayload {
    chat_id: string;
}

export interface AddParticipantPayload {
    chat_id: string;
    user_id: string;
}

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

export interface ParticipantAddedPayload {
    chat_id: string;
    user: UserSummary;
}

export interface ParticipantRemovedPayload {
    chat_id: string;
    user_id: string;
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

type MessagePayload =
    | SendMessagePayload
    | GetMessagesPayload
    | UnsendMessagePayload
    | StartChatPayload
    | GetMessagesPayload 
    | DeleteChatPayload 
    | AddParticipantPayload
    | RemoveParticipantPayload
    | GetNotificationsPayload
    | null 
    | NewMessagePayload
    | MessagesPayload
    | MessageUnsentPayload
    | ChatCreatedPayload
    | ChatsListPayload
    | ChatDeletedPayload
    | ParticipantAddedPayload
    | ParticipantRemovedPayload
    | NotificationsListPayload
    | NewNotificationPayload
    | ErrorPayload
    | UserInfoPayload
    | Record<string, unknown>;

interface BaseMessage {
    type: string;
    payload: MessagePayload;
}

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

const WEBSOCKET_URL = 'ws://localhost:8080/ws/chat';

function isAuthenticated(): boolean {
    if (typeof window === 'undefined') return false;
    const token = localStorage.getItem('access_token');
    if (!token) {
        return false;
    }
    return !JwtUtil.isTokenExpired(token);
}

function connectWebSocket() {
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

    if (!isAuthenticated()) {
        console.warn('WebSocket connection requires authentication. Please log in.');
        if (currentState.status !== 'disconnected') {
             set({ ...initialState, status: 'disconnected' });
        }
        return;
    }

    const accessToken = localStorage.getItem('access_token');
    const refreshToken = localStorage.getItem('refresh_token');

    let wsUrl = WEBSOCKET_URL;
    const params = new URLSearchParams();
    if (accessToken) {
        params.append('access_token', accessToken);
    }
    if (refreshToken) {
        params.append('refresh_token', refreshToken);
    }

    const queryString = params.toString();
    if (queryString) {
        wsUrl += `?${queryString}`;
    }

    update((state) => ({ ...state, status: 'connecting', lastError: null }));

    try {
        const socket = new WebSocket(wsUrl);

        socket.onopen = () => {
            console.log('WebSocket connection established.');
            update((state) => ({ ...state, socket: socket, status: 'connected' }));
            reconnectAttempts = 0; 
            _requestChatListInternal();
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
        };

        socket.onclose = (event) => {
            console.log(`WebSocket connection closed: Code=${event.code}, Reason=${event.reason}`);
            const currentStateBeforeClose = get(websocketStoreObject);

            if (currentStateBeforeClose.socket === socket) {
                update((state) => ({ ...state, socket: null, status: 'disconnected' }));

                const stillAuthenticated = isAuthenticated();

                if (stillAuthenticated && event.code !== 1000 && reconnectAttempts < MAX_RECONNECT_ATTEMPTS) {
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

function disconnectWebSocketInternal() {
    const currentState = get(websocketStoreObject);
    if (currentState.socket) {
        console.log('Closing WebSocket connection intentionally.');
        reconnectAttempts = MAX_RECONNECT_ATTEMPTS;
        currentState.socket.close(1000, 'User disconnected');
        set(initialState);
    }
}

function _sendMessageInternal<T extends MessagePayload>(type: string, payload: T) {
    const currentState = get(websocketStoreObject);
    if (currentState.socket && currentState.status === 'connected') {
        try {
            const message: BaseMessage = { type, payload };
            const messageString = JSON.stringify(message);
            console.log('Sending WebSocket message:', messageString);
            currentState.socket.send(messageString);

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

function _requestChatListInternal() {
    console.log('Requesting chat list (internal)...');
    _sendMessageInternal(MessageTypeGetChats, null);
}

function handleIncomingMessage(message: BaseMessage) {
    console.log('Handling incoming message:', message.type, message.payload);

    switch (message.type) {
        case MessageTypeNewMessage:
            if (message.payload && typeof message.payload === 'object') {
                chatStore.processNewMessage(message.payload as NewMessagePayload);
            }
            break;
        case MessageTypeMessages:
            if (message.payload && typeof message.payload === 'object' && 'messages' in message.payload) {
                chatStore.processMessagesBatch(message.payload as MessagesPayload);
            }
            break;
        case MessageTypeMessageUnsent:
            if (message.payload && typeof message.payload === 'object' && 'message_id' in message.payload) {
                chatStore.processMessageUnsent(message.payload as MessageUnsentPayload);
            }
            break;
        case MessageTypeChatCreated:
            if (message.payload && typeof message.payload === 'object' && 'id' in message.payload) {
                chatStore.processChatCreated(message.payload as ChatCreatedPayload);
            }
            break;
        case MessageTypeChatsList:
            if (message.payload && typeof message.payload === 'object' && 'chats' in message.payload) {
                chatStore.processChatList(message.payload as ChatsListPayload);
            }
            break;
        case MessageTypeChatDeleted:
            if (message.payload && typeof message.payload === 'object' && 'chat_id' in message.payload) {
                chatStore.processChatDeleted(message.payload as ChatDeletedPayload);
            }
            break;
        case MessageTypeParticipantAdded:
            if (message.payload && typeof message.payload === 'object' && 'chat_id' in message.payload && 'user' in message.payload) {
                chatStore.processParticipantAdded(message.payload as ParticipantAddedPayload);
            }
            break;
        case MessageTypeParticipantRemoved:
            if (message.payload && typeof message.payload === 'object' && 'chat_id' in message.payload && 'user_id' in message.payload) {
                chatStore.processParticipantRemoved(message.payload as ParticipantRemovedPayload);
            }
            break;
        case MessageTypeNotificationsList:
            if (message.payload && typeof message.payload === 'object' && 'notifications' in message.payload) {
                const payload = message.payload as NotificationsListPayload;
                console.log(`Received notification history: ${payload.notifications.length} items`);
                notificationStore.setNotifications(payload.notifications);
            }
            break;
        case MessageTypeNewNotification:
            if (message.payload && typeof message.payload === 'object' && 'id' in message.payload) {
                const payload = message.payload as NewNotificationPayload;
                console.log(`Received new real-time notification: Type=${payload.type}, Sender=${payload.sender?.username || payload.sender_id}`);
                notificationStore.addNotification(payload);
                toastStore.show(
                    `New Notification: ${payload.type}`,
                    `From: ${payload.sender?.name || 'System'} ${payload.message ? `- ${payload.message}` : ''}`,
                    'info'
                );
            }
            break;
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

function checkAndConnectInternal() {
    if (typeof window !== 'undefined') {
        const currentState = get(websocketStoreObject);
        if (isAuthenticated() && currentState.status === 'disconnected') {
            console.log('Auth state valid, attempting WebSocket connection...');
            reconnectAttempts = 0;
            connectWebSocket();
        } else if (!isAuthenticated() && currentState.status !== 'disconnected') {
            console.log('Auth state invalid, ensuring WebSocket is disconnected...');
            disconnectWebSocketInternal();
        }
    }
}

const websocketStoreObject = {
    subscribe,
};

const websocketActions = {
    connect: connectWebSocket,
    disconnect: disconnectWebSocketInternal,
    checkAndConnect: checkAndConnectInternal,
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
    requestChatList: () => {
         _requestChatListInternal();
    },
    deleteChat: (payload: DeleteChatPayload) => {
        _sendMessageInternal(MessageTypeDeleteChat, payload);
    },
    addParticipant: (payload: AddParticipantPayload) => {
        _sendMessageInternal(MessageTypeAddParticipant, payload);
    },
    removeParticipant: (payload: RemoveParticipantPayload) => {
        _sendMessageInternal(MessageTypeRemoveParticipant, payload);
    },
    requestNotifications: (payload: GetNotificationsPayload = {}) => {
        _sendMessageInternal(MessageTypeGetNotifications, payload);
    },
};

export { websocketStoreObject as websocketStore, websocketActions };

export type { WebSocketStatus };

if (typeof window !== 'undefined') {
    window.addEventListener('storage', (event) => {
        if (event.key === 'access_token' || event.key === 'refresh_token') {
            console.log('Storage event detected for auth token, re-checking WebSocket connection status.');
            setTimeout(checkAndConnectInternal, 500);
        }
    });

    setTimeout(checkAndConnectInternal, 100);
}
