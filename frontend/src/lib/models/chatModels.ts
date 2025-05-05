// Models and types for the chat functionality
export interface UserSummary {
    id: string;
    name: string;
    username: string;
    profile_image_url: string;
    is_verified: boolean;
}

// Chat message model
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

// Chat details model for storing in the chatStore
export interface ChatDetails {
    id: string;
    is_group: boolean;
    group_name?: string;
    group_image_url?: string;
    last_message_timestamp?: string | null;
    created_at: string;
    updated_at: string;
    participants: Record<string, UserSummary>;
    messages: Message[];
    has_more_messages: boolean;
    is_fetching_messages: boolean;
}

// Chat store state interface
export interface ChatState {
    chats: Record<string, ChatDetails>;
    active_chat_id: string | null;
    is_loading: boolean;
    error: string | null;
}

// Helper functions
export function sortMessages(messages: Message[]): Message[] {
    // Fixed message sorting to properly sort by timestamp
    return [...messages].sort((a, b) => {
        // Convert to milliseconds for reliable comparison
        const timeA = new Date(a.created_at).getTime();
        const timeB = new Date(b.created_at).getTime();
        
        // Use a fallback to id comparison if timestamps are equal
        if (timeA === timeB) {
            return a.id.localeCompare(b.id);
        }
        
        return timeA - timeB;
    });
}

export function formatMessageTime(isoString: string | null | undefined): string {
    if (!isoString) return '';
    try {
        const date = new Date(isoString);
        return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    } catch (e) {
        console.error('Error formatting timestamp:', e);
        return 'Invalid Date';
    }
}

export function getChatDisplayName(chat: ChatDetails, currentUserId: string | null): string {
    if (chat.is_group) {
        return chat.group_name || `Group Chat (${chat.id.substring(0, 6)})`;
    }
    
    // For direct chats, show the other person's name
    const otherParticipant = Object.values(chat.participants || {}).find(
        (p) => p.id !== currentUserId
    );
    
    return (
        otherParticipant?.name ||
        `Chat with ${otherParticipant?.username || "Unknown"}` ||
        `Chat (${chat.id.substring(0, 6)})`
    );
}