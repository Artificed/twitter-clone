<script lang="ts">
    import { chatStore, type ChatDetails } from '../../stores/chatStore';
    import { onDestroy, onMount } from 'svelte';
    import { derived, get } from 'svelte/store';
    // Remove websocketStore import if not directly used for sending messages from here
    // import { websocketStore } from '../../stores/websocketStore';
    import { JwtUtil } from '../../utils/jwt'; // Import JwtUtil

    let chats: ChatDetails[] = [];
    let activeChatId: string | null = null;
    let currentUserId: string | null = null; // Variable to hold user ID

    // Derive sorted chat list from the store
    const sortedChats = derived(chatStore, ($chatStore) => {
        // Convert chats object to array and sort (e.g., by last message timestamp)
        return Object.values($chatStore.chats).sort((a, b) => {
            const timeA = a.lastMessageTimestamp ? new Date(a.lastMessageTimestamp).getTime() : 0;
            const timeB = b.lastMessageTimestamp ? new Date(b.lastMessageTimestamp).getTime() : 0;
            return timeB - timeA; // Sort descending (newest first)
        });
    });

    // Subscribe to activeChatId
    const unsubscribeActiveId = chatStore.subscribe(($chatStore) => {
        activeChatId = $chatStore.activeChatId;
    });

    const unsubscribeChats = sortedChats.subscribe((value) => {
        chats = value;
        console.log("ChatList updated. Current chats:", chats.length);
    });

    onMount(() => {
        // Get current user ID
        const token = localStorage.getItem('access_token');
        if (token) {
            currentUserId = JwtUtil.getUserId(token);
        }

        // Chat list is now requested automatically by websocketStore on connect.
        // No need to manually request it here.
        // const currentChats = get(chatStore).chats;
        // const wsStatus = get(websocketStore).status;
        // if (Object.keys(currentChats).length === 0 && wsStatus === 'connected') {
        //     console.log('ChatList: Requesting initial chat list...');
        //     websocketStore.requestChatList(); // Use the new function
        // }
        console.log("ChatList mounted. Initial chat count from store:", chats.length);
    });

    onDestroy(() => {
        unsubscribeChats();
        unsubscribeActiveId();
    });

    function selectChat(chatId: string) {
        console.log('Selecting chat:', chatId);
        chatStore.setActiveChat(chatId);
    }

    function getChatDisplayName(chat: ChatDetails): string {
        if (chat.isGroup) {
            return chat.groupName || `Group Chat (${chat.id.substring(0, 6)})`;
        }
        // Use currentUserId to find the other participant
        const otherParticipant = Object.values(chat.participants || {}).find(p => p.id !== currentUserId);
        // Add null check for otherParticipant
        return otherParticipant?.name || `Chat with ${otherParticipant?.username || 'Unknown'}` || `Chat (${chat.id.substring(0, 6)})`;
    }

</script>

<div class="chat-list-container">
    <h4>Chats</h4>
    <ul class="chat-list">
        {#each chats as chat (chat.id)}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role -->
            <li
                class="chat-list-item"
                class:active={chat.id === activeChatId}
                on:click={() => selectChat(chat.id)}
                role="button"
                tabindex="0"
                on:keypress={(e) => e.key === 'Enter' && selectChat(chat.id)}
            >
                <!-- Basic display, improve later with avatars, last message snippet -->
                <span class="chat-name">{getChatDisplayName(chat)}</span>
                {#if chat.lastMessageTimestamp}
                    <span class="last-message-time">
                        {new Date(chat.lastMessageTimestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                    </span>
                {/if}
            </li>
        {:else}
            <p class="no-chats">No active chats.</p>
        {/each}
    </ul>
</div>

<style>
    .chat-list-container {
        border-right: 1px solid #ccc;
        height: 100%;
        display: flex;
        flex-direction: column;
        min-width: 250px; /* Ensure minimum width */
        background-color: #f9f9f9;
    }
    .chat-list-container h4 {
        margin: 0;
        padding: 15px;
        border-bottom: 1px solid #eee;
        font-size: 1.1em;
        background-color: #f1f1f1;
    }

    .chat-list {
        list-style: none;
        padding: 0;
        margin: 0;
        flex-grow: 1;
        overflow-y: auto;
    }

    .chat-list-item {
        padding: 12px 15px;
        border-bottom: 1px solid #eee;
        cursor: pointer;
        display: flex;
        justify-content: space-between;
        align-items: center;
    }

    .chat-list-item:hover {
        background-color: #f0f0f0;
    }
    .chat-list-item.active {
        background-color: #e0e0e0;
        font-weight: bold;
    }

    .chat-name {
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
        margin-right: 10px;
    }

    .last-message-time {
        font-size: 0.8em;
        color: #666;
        white-space: nowrap;
    }

    .no-chats {
        padding: 20px;
        text-align: center;
        color: #888;
    }
</style>