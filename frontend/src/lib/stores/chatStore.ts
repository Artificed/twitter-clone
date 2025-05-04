import { writable, get } from 'svelte/store';
import type { Chat, Message, UserSummary, NewMessagePayload, MessagesPayload, ChatCreatedPayload, UnsendMessagePayload, ChatsListPayload, ChatSummary as WsChatSummary } from './websocketStore'; // Import types from websocketStore

// Define the structure for storing chat data
interface ChatState {
    chats: Record<string, ChatDetails>; // Store chats by their ID
    activeChatId: string | null;       // ID of the currently viewed chat
    isLoading: boolean;
    error: string | null;
}

export interface ChatDetails {
    id: string;
    isGroup: boolean;
    groupName?: string;
    groupImageURL?: string;
    lastMessageTimestamp?: string | null;
    createdAt: string;
    updatedAt: string;
    participants: Record<string, UserSummary>; // Participants by UserID
    messages: Message[];                     // Messages sorted by time
    hasMoreMessages: boolean;                // Indicator for pagination
    isFetchingMessages: boolean;
}

const initialState: ChatState = {
    chats: {},
    activeChatId: null,
    isLoading: false,
    error: null,
};

const { subscribe, update, set } = writable<ChatState>(initialState);

// --- Helper Functions ---

function sortMessages(messages: Message[]): Message[] {
    return messages.sort((a, b) => new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime());
}

// --- Store Actions ---

// Called by websocketStore when a CHATS_LIST message arrives
function processChatList(payload: ChatsListPayload) {
    update(state => {
        console.log("Processing CHATS_LIST payload:", payload);
        payload.chats.forEach(chatSummary => {
            const chatId = chatSummary.id;
            const existingChat = state.chats[chatId];

            const participantsMap: Record<string, UserSummary> = {};
            chatSummary.participants?.forEach(p => {
                if (p) participantsMap[p.id] = p;
            });

            // Create or update chat details from the summary
            state.chats[chatId] = {
                ...(existingChat || {}), // Keep existing messages/state if any
                id: chatSummary.id,
                isGroup: chatSummary.isGroup,
                groupName: chatSummary.groupName,
                groupImageURL: chatSummary.groupImageURL,
                lastMessageTimestamp: chatSummary.lastMessageTimestamp,
                createdAt: chatSummary.createdAt,
                updatedAt: chatSummary.updatedAt,
                participants: { ...(existingChat?.participants || {}), ...participantsMap }, // Merge participants
                // Only initialize messages/flags if it's a truly new chat entry
                messages: existingChat?.messages || [],
                hasMoreMessages: existingChat?.hasMoreMessages ?? true,
                isFetchingMessages: existingChat?.isFetchingMessages ?? false,
            };
        });
        state.isLoading = false; // Mark loading as complete after processing list
        console.log("Updated chat store state:", state.chats);
        return state;
    });
}

// Called by websocketStore when a CHAT_CREATED message arrives
function processChatCreated(payload: ChatCreatedPayload) {
    update(state => {
        const chatId = payload.id;
        const existingChat = state.chats[chatId];

        const participantsMap: Record<string, UserSummary> = {};
        payload.participants?.forEach(p => {
            if (p) participantsMap[p.id] = p;
        });

        // Create or update chat details
        state.chats[chatId] = {
            ...(existingChat || {}), // Keep existing messages if any
            id: payload.id,
            isGroup: payload.isGroup,
            groupName: payload.groupName,
            groupImageURL: payload.groupImageURL,
            lastMessageTimestamp: payload.lastMessageTimestamp,
            createdAt: payload.createdAt,
            updatedAt: payload.updatedAt,
            participants: { ...(existingChat?.participants || {}), ...participantsMap }, // Merge participants
            messages: existingChat?.messages || [], // Keep existing messages
            hasMoreMessages: existingChat?.hasMoreMessages ?? true, // Assume more unless told otherwise
            isFetchingMessages: existingChat?.isFetchingMessages ?? false,
        };

        // Maybe set as active chat if it's the first one or based on context?
        // if (!state.activeChatId) {
        //     state.activeChatId = chatId;
        // }

        return state;
    });
}

// Called by websocketStore when a MESSAGES payload arrives
function processMessagesBatch(payload: MessagesPayload) {
    update(state => {
        const chatId = payload.chatId;
        const chat = state.chats[chatId];
        if (!chat) {
            console.warn(`Received messages for unknown chat ID: ${chatId}`);
            // Optionally request chat info here if needed
            return state;
        }

        // Add sender info to messages and convert to Message type
        const newMessages: Message[] = payload.messages.map(msgPayload => ({
            id: msgPayload.id,
            chatId: msgPayload.chatId,
            senderId: msgPayload.senderId,
            content: msgPayload.content,
            createdAt: msgPayload.createdAt,
            updatedAt: msgPayload.updatedAt,
            deletedAt: msgPayload.deletedAt,
            // Add sender info if available
            // sender: msgPayload.sender // Or store sender info separately if preferred
        }));

        // Add sender summaries to participants map if not already there
        payload.messages.forEach(msgPayload => {
            if (msgPayload.sender && !chat.participants[msgPayload.senderId]) {
                chat.participants[msgPayload.senderId] = msgPayload.sender;
            }
        });

        // Merge new messages with existing ones, avoiding duplicates
        const messageMap = new Map(chat.messages.map(m => [m.id, m]));
        newMessages.forEach(m => messageMap.set(m.id, m));

        chat.messages = sortMessages(Array.from(messageMap.values()));
        chat.hasMoreMessages = payload.hasMore;
        chat.isFetchingMessages = false; // Mark fetching as complete

        return state;
    });
}

// Called by websocketStore when a NEW_MESSAGE payload arrives
function processNewMessage(payload: NewMessagePayload) {
    update(state => {
        const chatId = payload.chatId;
        const chat = state.chats[chatId];
        if (!chat) {
            console.warn(`Received new message for unknown chat ID: ${chatId}`);
            // Optionally request chat info here
            return state;
        }

        // Add sender info if available and not present
        if (payload.sender && !chat.participants[payload.senderId]) {
            chat.participants[payload.senderId] = payload.sender;
        }

        // Convert to Message type
        const newMessage: Message = {
            id: payload.id,
            chatId: payload.chatId,
            senderId: payload.senderId,
            content: payload.content,
            createdAt: payload.createdAt,
            updatedAt: payload.updatedAt,
            deletedAt: payload.deletedAt,
        };

        // Add message if not already present
        if (!chat.messages.some(m => m.id === newMessage.id)) {
            chat.messages = sortMessages([...chat.messages, newMessage]);
            // Update last message timestamp on the chat itself
            chat.lastMessageTimestamp = newMessage.createdAt;
        }

        return state;
    });
}

// Called by websocketStore when a MESSAGE_UNSENT payload arrives
function processMessageUnsent(payload: UnsendMessagePayload) {
     update(state => {
        const chat = state.chats[payload.chatId];
        if (chat) {
            // Find the message and mark it as deleted or remove it
            // Option 1: Mark as deleted (keeps placeholder)
            // chat.messages = chat.messages.map(m =>
            //     m.id === payload.messageId ? { ...m, content: undefined, deletedAt: new Date().toISOString() } : m
            // );
            // Option 2: Remove completely
            chat.messages = chat.messages.filter(m => m.id !== payload.messageId);
        }
        return state;
    });
}

// Action to set the currently active chat
function setActiveChat(chatId: string | null) {
    update(state => {
        state.activeChatId = chatId;
        // Potentially trigger loading messages for the new active chat here
        // if (chatId && state.chats[chatId]?.messages.length === 0) {
        //     // Need access to websocketStore.requestMessages here or dispatch an event
        // }
        return state;
    });
}

// Action to indicate message fetching is in progress
function setFetchingMessages(chatId: string, isFetching: boolean) {
     update(state => {
        const chat = state.chats[chatId];
        if (chat) {
            chat.isFetchingMessages = isFetching;
        }
        return state;
    });
}


export const chatStore = {
    subscribe,
    set, // Allow external setting if needed, e.g., for initialization
    setActiveChat,
    setFetchingMessages,
    // Functions called by websocketStore
    processChatList, // Add the new function here
    processChatCreated,
    processMessagesBatch,
    processNewMessage,
    processMessageUnsent,
};

export {}