import { writable, get } from 'svelte/store';
import type { 
  NewMessagePayload, 
  MessagesPayload, 
  ChatCreatedPayload, 
  UnsendMessagePayload, 
  ChatsListPayload, 
  ChatDeletedPayload, 
  ParticipantAddedPayload, 
  ParticipantRemovedPayload
} from './websocketStore';
import { websocketActions } from './websocketStore';
import type { ChatState, ChatDetails, Message } from '../models/chatModels';
import { sortMessages } from '../models/chatModels';
import { JwtUtil } from '$lib/utils/jwt'; 

const initialState: ChatState = {
    chats: {},
    active_chat_id: null,
    is_loading: false,
    error: null,
};

const { subscribe, update, set } = writable<ChatState>(initialState);

function normalizeMessage(msg: any): Message {
    return {
        id: msg.id || msg.ID,
        chat_id: msg.chat_id || msg.ChatID || msg.chatId,
        sender_id: msg.sender_id || msg.SenderID || msg.senderId,
        content: msg.content || msg.Content,
        created_at: msg.created_at || msg.CreatedAt || msg.createdAt,
        updated_at: msg.updated_at || msg.UpdatedAt || msg.updatedAt,
        unsent_at: msg.unsent_at || msg.UnsentAt || msg.unsentAt,
        media: msg.media || msg.MediaURL || msg.media_url, 
        media_type: msg.media_type || msg.MediaType || msg.mediaType,
    };
}

function processChatList(payload: ChatsListPayload) {
    update(state => {
        const updatedChats = { ...state.chats };
        let activeChatIdChanged = false;

        payload.chats.forEach(chatSummary => {
            const chatId = chatSummary.id;
            const existingChat = updatedChats[chatId];

            const participantsMap: Record<string, any> = {};
            chatSummary.participants?.forEach(p => {
                if (p) participantsMap[p.id] = p;
            });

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

function processChatCreated(payload: ChatCreatedPayload) {
    update(state => {
        const chatId = payload.id;
        const existingChat = state.chats[chatId];
        const updatedChats = { ...state.chats };

        const participantsMap: Record<string, any> = {};
        payload.participants?.forEach(p => {
            if (p) participantsMap[p.id] = p;
        });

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

        return { 
            ...state, 
            chats: updatedChats,
            active_chat_id: chatId 
        };
    });
}

function processMessagesBatch(payload: MessagesPayload) {
    update(state => {
        const chatId = payload.chat_id;
        const chat = state.chats[chatId];
        
        if (!chat) {
            console.warn(`Received messages for unknown chat ID: ${chatId}`);
            setTimeout(() => websocketActions.requestChatList(), 0);
            return state;
        }

        const newMessages: Message[] = (payload.messages || []).map(msgPayload => normalizeMessage(msgPayload));

        const updatedParticipants = { ...chat.participants };
        (payload.messages || []).forEach(msgPayload => {
            const senderId = msgPayload.sender_id || msgPayload.sender_id || msgPayload.sender_id;
            if (msgPayload.sender && senderId && !updatedParticipants[senderId]) {
                updatedParticipants[senderId] = msgPayload.sender;
            }
        });

        const messageMap = new Map(chat.messages.map(m => [m.id, m]));
        newMessages.forEach(m => messageMap.set(m.id, m));

        const updatedMessages = sortMessages(Array.from(messageMap.values()));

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

function processNewMessage(payload: NewMessagePayload) {
    update(state => {
        const chatId = payload.chat_id || payload.chat_id || payload.chat_id;
        const chat = state.chats[chatId];
        
        if (!chat) {
            setTimeout(() => websocketActions.requestChatList(), 0);
            return state;
        }

        const updatedParticipants = { ...chat.participants };
        const senderId = payload.sender_id || payload.sender_id || payload.sender_id;
        if (payload.sender && senderId && !updatedParticipants[senderId]) {
            updatedParticipants[senderId] = payload.sender;
        }

        const newMessage = normalizeMessage(payload);

        const messageExists = chat.messages.some(m => m.id === newMessage.id);
        
        const updatedMessages = messageExists 
            ? chat.messages 
            : sortMessages([...chat.messages, newMessage]);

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

function processMessageUnsent(payload: UnsendMessagePayload) {
    update(state => {
        const chatId = payload.chat_id || payload.chat_id;
        const chat = state.chats[chatId];
        if (!chat) return state;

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

function getCurrentUserId(): string | null {
    if (typeof window === 'undefined') return null;
    const token = localStorage.getItem('access_token');
    if (!token) return null;
    const decoded = JwtUtil.decode(token); 
    return decoded?.sub || null; 
}

function processParticipantAdded(payload: ParticipantAddedPayload) {
    update(state => {
        const chatId = payload.chat_id;
        const chat = state.chats[chatId];
        const newUser = payload.user;

        if (!chat) {
            console.log(`Chat ${chatId} not found locally, requesting chat list after being added.`);
            setTimeout(() => websocketActions.requestChatList(), 0);
            return state;
        }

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

        return state;
    });
}

function processParticipantRemoved(payload: ParticipantRemovedPayload) {
    update(state => {
        const chatId = payload.chat_id;
        const userIdToRemove = payload.user_id;
        const currentUserId = getCurrentUserId();

        if (userIdToRemove === currentUserId) {
            console.log(`Current user removed from chat ${chatId}. Removing chat from store.`);
            const updatedChats = { ...state.chats };
            const deleted = delete updatedChats[chatId];

            if (deleted) {
                if (state.active_chat_id === chatId) {
                    const remainingChatIds = Object.keys(updatedChats);
                    const nextActiveChatId = remainingChatIds.length > 0 ? remainingChatIds[0] : null;
                    return {
                        ...state,
                        chats: updatedChats,
                        active_chat_id: nextActiveChatId,
                    };
                }
                return { ...state, chats: updatedChats };
            }
            return state;
        }

        const chat = state.chats[chatId];
        if (!chat || !chat.participants[userIdToRemove]) {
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
    deleteChat 
};