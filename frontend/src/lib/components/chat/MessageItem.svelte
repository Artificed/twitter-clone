<script lang="ts">
    // Use relative paths for imports
    import type { Message, UserSummary } from '$lib/stores/websocketStore';
    import { chatStore } from '../../stores/chatStore'; // Corrected path
    import { onDestroy } from 'svelte';
    import { derived } from 'svelte/store';

    export let message: Message;
    export let currentUserId: string; // Pass the logged-in user's ID

    let sender: UserSummary | undefined = undefined;

    // Derive sender info from the chatStore based on message.senderId
    const senderStore = derived(chatStore, ($chatStore) => {
        const activeChatId = $chatStore.activeChatId;
        if (!activeChatId) return undefined;
        const chat = $chatStore.chats[activeChatId];
        // Ensure participants object exists before accessing
        return chat?.participants?.[message.senderId];
    });

    const unsubscribe = senderStore.subscribe((value) => {
        sender = value;
    });

    onDestroy(unsubscribe);

    $: isOwnMessage = message.senderId === currentUserId;

    function formatTimestamp(isoString: string): string {
        if (!isoString) return '';
        try {
            const date = new Date(isoString);
            // Basic formatting, consider using a date formatting library like date-fns
            return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
        } catch (e) {
            console.error('Error formatting timestamp:', e);
            return 'Invalid Date';
        }
    }
</script>

<div class="message-item" class:own-message={isOwnMessage}>
    {#if !isOwnMessage && sender}
        <div class="sender-info">
            <!-- <img src={sender.profileImageUrl || '/default-avatar.png'} alt={sender.name} class="avatar" /> -->
            <span class="sender-name">{sender.name} (@{sender.username})</span>
        </div>
    {/if}
    <div class="message-bubble">
        {#if message.content}
            <p class="message-content">{message.content}</p>
        {:else if message.deletedAt}
            <p class="message-content deleted"><i>Message unsent</i></p>
        {:else}
            <p class="message-content deleted"><i>Media message (not supported yet)</i></p>
        {/if}
        <span class="timestamp">{formatTimestamp(message.createdAt)}</span>
    </div>
</div>

<style>
    .message-item {
        display: flex;
        flex-direction: column;
        margin-bottom: 10px;
        max-width: 70%;
        align-self: flex-start; /* Default alignment */
    }

    .message-item.own-message {
        align-self: flex-end; /* Align own messages to the right */
    }

    .sender-info {
        display: flex;
        align-items: center;
        margin-bottom: 4px;
        font-size: 0.8em;
        color: #555;
    }

    .avatar {
        width: 20px;
        height: 20px;
        border-radius: 50%;
        margin-right: 5px;
    }

    .sender-name {
        font-weight: bold;
    }

    .message-bubble {
        background-color: #e0e0e0; /* Default bubble color */
        border-radius: 15px;
        padding: 8px 12px;
        word-wrap: break-word;
        position: relative; /* For timestamp positioning */
    }

    .message-item.own-message .message-bubble {
        background-color: #007bff; /* Color for own messages */
        color: white;
    }

    .message-content {
        margin: 0;
        margin-bottom: 15px; /* Space for timestamp */
    }
    .message-content.deleted {
        color: #888;
        font-style: italic;
    }
    .message-item.own-message .message-content.deleted {
        color: #eee;
    }


    .timestamp {
        font-size: 0.7em;
        color: #777;
        position: absolute;
        bottom: 4px;
        right: 10px;
    }

    .message-item.own-message .timestamp {
        color: #eee;
    }
</style>