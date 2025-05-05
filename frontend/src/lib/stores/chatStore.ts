import { writable, get } from 'svelte/store';
import type { 
  NewMessagePayload, 
  MessagesPayload, 
  ChatCreatedPayload, 
  UnsendMessagePayload, 
  ChatsListPayload, 
  ChatDeletedPayload, 
  ParticipantAddedPayload, 
  ParticipantRemovedPayload,
  UserSummary, // Import UserSummary
} from './websocketStore';
import { websocketActions } from './websocketStore';
import type { ChatState, ChatDetails, Message } from '../models/chatModels';
import { sortMessages } from '../models/chatModels';
import { JwtUtil } from '$lib/utils/jwt'; // Import JwtUtil to get user ID

// Initialize with empty state
const initialState: ChatState = {
    chats: {},
    active_chat_id: null,
    is_loading: false,
    error: null,
};

const { subscribe, update, set } = writable<ChatState>(initialState);

/**
 * Transform backend message to frontend format
 * Handles inconsistent field casing from backend
 */
function normalizeMessage(msg: any): Message {
    // Convert any field casing to snake_case
    return {
        id: msg.id || msg.ID,
        chat_id: msg.chat_id || msg.ChatID || msg.chatId,
        sender_id: msg.sender_id || msg.SenderID || msg.senderId,
        content: msg.content || msg.Content,
        created_at: msg.created_at || msg.CreatedAt || msg.createdAt,
        updated_at: msg.updated_at || msg.UpdatedAt || msg.updatedAt,
        unsent_at: msg.unsent_at || msg.UnsentAt || msg.unsentAt,
        media: msg.media || msg.MediaURL || msg.media_url, // Add media field
        media_type: msg.media_type || msg.MediaType || msg.mediaType, // Add media_type field
    };
}

// --- Store Actions ---

// Process the list of chats
function processChatList(payload: ChatsListPayload) {
    update(state => {
        const updatedChats = { ...state.chats };
        let activeChatIdChanged = false;

        // Update chats with the received chat list
        payload.chats.forEach(chatSummary => {
            const chatId = chatSummary.id;
            const existingChat = updatedChats[chatId];

            // Convert participants array to Record for easier access
            const participantsMap: Record<string, any> = {};
            chatSummary.participants?.forEach(p => {
                if (p) participantsMap[p.id] = p;
            });

            // Create or update chat details
            updatedChats[chatId] = {
                ...(existingChat || {}),
                id: chatSummary.id,
                is_group: chatSummary.is_group || chatSummary.is_group,
                group_name: chatSummary.group_name || chatSummary.group_name,
                group_image_url: chatSummary.group_image_url || chatSummary.group_image_url,
                last_message_timestamp: chatSummary.last_message_timestamp || chatSummary.last_message_timestamp,
                created_at: chatSummary.created_at || chatSummary.created_at,
                updated_at: chatSummary.updated_at || chatSummary.updated_at,
                participants: { ...(existingChat?.participants || {}), ...participantsMap },
                messages: existingChat?.messages || [],
                has_more_messages: existingChat?.has_more_messages ?? true,
                is_fetching_messages: existingChat?.is_fetching_messages ?? false,
            };

            // Auto-select the first chat if none is selected
            if (!state.active_chat_id && !activeChatIdChanged) {
                state.active_chat_id = chatId;
                activeChatIdChanged = true;
            }
        });

        return { 
            ...state, 
            chats: updatedChats, 
            is_loading: false 
        };
    });
}

// Process a newly created chat
function processChatCreated(payload: ChatCreatedPayload) {
    update(state => {
        const chatId = payload.id;
        const existingChat = state.chats[chatId];
        const updatedChats = { ...state.chats };

        // Convert participants array to Record
        const participantsMap: Record<string, any> = {};
        payload.participants?.forEach(p => {
            if (p) participantsMap[p.id] = p;
        });

        // Create or update the chat
        updatedChats[chatId] = {
            ...(existingChat || {}),
            id: payload.id,
            is_group: payload.is_group || payload.is_group,
            group_name: payload.group_name || payload.group_name,
            group_image_url: payload.group_image_url || payload.group_image_url,
            last_message_timestamp: payload.last_message_timestamp || payload.last_message_timestamp,
            created_at: payload.created_at || payload.created_at,
            updated_at: payload.updated_at || payload.updated_at,
            participants: { ...(existingChat?.participants || {}), ...participantsMap },
            messages: existingChat?.messages || [],
            has_more_messages: existingChat?.has_more_messages ?? true,
            is_fetching_messages: existingChat?.is_fetching_messages ?? false,
        };

        // Automatically select the newly created chat
        return { 
            ...state, 
            chats: updatedChats,
            active_chat_id: chatId 
        };
    });
}

// Process a batch of messages
function processMessagesBatch(payload: MessagesPayload) {
    update(state => {
        const chatId = payload.chat_id;
        const chat = state.chats[chatId];
        
        if (!chat) {
            console.warn(`Received messages for unknown chat ID: ${chatId}`);
            // Request the chat list to get this chat
            setTimeout(() => websocketActions.requestChatList(), 0);
            return state;
        }

        // Transform messages from payload to our Message format using normalizeMessage
        const newMessages: Message[] = (payload.messages || []).map(msgPayload => normalizeMessage(msgPayload));

        // Update participants with sender info
        const updatedParticipants = { ...chat.participants };
        (payload.messages || []).forEach(msgPayload => {
            const senderId = msgPayload.sender_id || msgPayload.sender_id || msgPayload.sender_id;
            if (msgPayload.sender && senderId && !updatedParticipants[senderId]) {
                updatedParticipants[senderId] = msgPayload.sender;
            }
        });

        // Merge messages avoiding duplicates
        const messageMap = new Map(chat.messages.map(m => [m.id, m]));
        newMessages.forEach(m => messageMap.set(m.id, m));

        // Sort messages by timestamp
        const updatedMessages = sortMessages(Array.from(messageMap.values()));

        // Create updated chat
        const updatedChat = {
            ...chat,
            messages: updatedMessages,
            participants: updatedParticipants,
            has_more_messages: payload.has_more,
            is_fetching_messages: false,
        };

        return {
            ...state,
            chats: {
                ...state.chats,
                [chatId]: updatedChat,
            },
        };
    });
}

// Process a new message
function processNewMessage(payload: NewMessagePayload) {
    update(state => {
        // Handle both camelCase and snake_case field names
        const chatId = payload.chat_id || payload.chat_id || payload.chat_id;
        const chat = state.chats[chatId];
        
        // If chat doesn't exist, request chat list
        if (!chat) {
            setTimeout(() => websocketActions.requestChatList(), 0);
            return state;
        }

        // Update participants if new sender
        const updatedParticipants = { ...chat.participants };
        const senderId = payload.sender_id || payload.sender_id || payload.sender_id;
        if (payload.sender && senderId && !updatedParticipants[senderId]) {
            updatedParticipants[senderId] = payload.sender;
        }

        // Create message from payload with normalized fields
        const newMessage = normalizeMessage(payload); // Use the updated normalizeMessage

        // Check if message already exists
        const messageExists = chat.messages.some(m => m.id === newMessage.id);
        
        // Only add if it doesn't exist already
        const updatedMessages = messageExists 
            ? chat.messages 
            : sortMessages([...chat.messages, newMessage]);

        // Create updated chat
        const updatedChat = {
            ...chat,
            messages: updatedMessages,
            participants: updatedParticipants,
            last_message_timestamp: !messageExists ? newMessage.created_at : chat.last_message_timestamp,
        };

        return {
            ...state,
            chats: {
                ...state.chats,
                [chatId]: updatedChat,
            },
        };
    });
}

// Process an unsent message
function processMessageUnsent(payload: UnsendMessagePayload) {
    update(state => {
        const chatId = payload.chat_id || payload.chat_id;
        const chat = state.chats[chatId];
        if (!chat) return state;

        // Update the message that was unsent
        const updatedMessages = chat.messages.map(m => 
            m.id === (payload.message_id || payload.message_id)
                ? { ...m, deleted_at: new Date().toISOString(), unsent_at: new Date().toISOString() } 
                : m
        );

        if (JSON.stringify(updatedMessages) === JSON.stringify(chat.messages)) {
            return state;
        }

        const updatedChat = {
            ...chat,
            messages: updatedMessages,
        };

        return {
            ...state,
            chats: {
                ...state.chats,
                [chatId]: updatedChat,
            },
        };
    });
}

function processChatDeleted(payload: ChatDeletedPayload) {
    update((state) => {
        const updatedChats = { ...state.chats };
        const deleted = delete updatedChats[payload.chat_id];

        if (deleted) {
            console.log(`Chat ${payload.chat_id} removed from store.`);

            if (state.active_chat_id === payload.chat_id) {
                const remainingChatIds = Object.keys(updatedChats);
                const nextActiveChatId = remainingChatIds.length > 0 ? remainingChatIds[0] : null;
                
                return {
                    ...state,
                    chats: updatedChats,
                    active_chat_id: nextActiveChatId,
                    is_loading: false,
                };
            }
        }
        return { ...state, chats: updatedChats };
    });
}

// Helper function to get current user ID from token
function getCurrentUserId(): string | null {
    if (typeof window === 'undefined') return null;
    const token = localStorage.getItem('access_token');
    if (!token) return null;
    const decoded = JwtUtil.decode(token); // Corrected: use decode instead of decodeToken
    return decoded?.sub || null; // Use 'sub' field for user ID
}

function processParticipantAdded(payload: ParticipantAddedPayload) {
    update(state => {
        const chatId = payload.chat_id;
        const chat = state.chats[chatId];
        const newUser = payload.user; // UserSummary of the added user

        // If the chat doesn't exist locally for this user, refresh the chat list
        // This typically happens for the user who was just added.
        if (!chat) {
            console.log(`Chat ${chatId} not found locally, requesting chat list after being added.`);
            // Use setTimeout to avoid calling action within update loop
            setTimeout(() => websocketActions.requestChatList(), 0);
            return state;
        }

        // If chat exists and user details are provided, update the participant list
        if (newUser && !chat.participants[newUser.id]) {
            const updatedParticipants = {
                ...chat.participants,
                [newUser.id]: newUser,
            };

            const updatedChat = {
                ...chat,
                participants: updatedParticipants,
            };

            return {
                ...state,
                chats: {
                    ...state.chats,
                    [chatId]: updatedChat,
                },
            };
        }

        // No changes needed if user already exists or payload is incomplete
        return state;
    });
}

function processParticipantRemoved(payload: ParticipantRemovedPayload) {
    update(state => {
        const chatId = payload.chat_id;
        const userIdToRemove = payload.user_id;
        const currentUserId = getCurrentUserId();

        // If the removed user is the current user, treat it as chat deletion
        if (userIdToRemove === currentUserId) {
            console.log(`Current user removed from chat ${chatId}. Removing chat from store.`);
            const updatedChats = { ...state.chats };
            const deleted = delete updatedChats[chatId];

            if (deleted) {
                // If the removed chat was the active one, select a new active chat
                if (state.active_chat_id === chatId) {
                    const remainingChatIds = Object.keys(updatedChats);
                    const nextActiveChatId = remainingChatIds.length > 0 ? remainingChatIds[0] : null;
                    return {
                        ...state,
                        chats: updatedChats,
                        active_chat_id: nextActiveChatId,
                    };
                }
                // Otherwise, just update the chats list
                return { ...state, chats: updatedChats };
            }
            // If deletion failed (e.g., chat didn't exist), return current state
            return state;
        }

        // If the removed user is someone else, update the participant list in the existing chat
        const chat = state.chats[chatId];
        if (!chat || !chat.participants[userIdToRemove]) {
            // Chat doesn't exist or participant already removed, no change needed
            return state;
        }

        const updatedParticipants = { ...chat.participants };
        delete updatedParticipants[userIdToRemove];

        const updatedChat = {
            ...chat,
            participants: updatedParticipants,
        };

        return {
            ...state,
            chats: {
                ...state.chats,
                [chatId]: updatedChat,
            },
        };
    });
}

function setActiveChat(chatId: string | null) {
    update(state => {
        if (state.active_chat_id === chatId) return state;
        
        return { ...state, active_chat_id: chatId };
    });
}

function setFetchingMessages(chatId: string, isFetching: boolean) {
    update(state => {
        const chat = state.chats[chatId];
        if (!chat || chat.is_fetching_messages === isFetching) return state;
        
        const updatedChat = { ...chat, is_fetching_messages: isFetching };
        return {
            ...state,
            chats: {
                ...state.chats,
                [chatId]: updatedChat,
            },
        };
    });
}

function clearChats() {
    set(initialState);
}

function deleteChat(chatId: string) {
    console.log(`Requesting deletion of chat: ${chatId}`);
    websocketActions.deleteChat({ chat_id: chatId });
}

export const chatStore = {
    subscribe,
    set,
    update,
    setActiveChat,
    setFetchingMessages,
    processChatList,
    processChatCreated,
    processMessagesBatch,
    processNewMessage,
    processMessageUnsent,
    processChatDeleted, 
    processParticipantAdded, 
    processParticipantRemoved,
    clearChats,
    deleteChat // Removed trailing comma
};