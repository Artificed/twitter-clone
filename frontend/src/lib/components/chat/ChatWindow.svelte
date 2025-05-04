<script lang="ts">
    import { onMount, onDestroy, afterUpdate } from 'svelte';
    import { chatStore } from '../../stores/chatStore';
    import type { ChatDetails } from '../../stores/chatStore';
    import { websocketStore } from '../../stores/websocketStore';
    import type { Message } from '../../stores/websocketStore';
    import MessageItem from './MessageItem.svelte';
    import { derived } from 'svelte/store';
    import { JwtUtil } from '../../utils/jwt'; // To get current user ID

    // Assume chatId is passed as a prop or determined from a route/parent component
    export let chatId: string | null = null; // Make it nullable initially

    let currentUserId: string | null = null;
    let newMessageContent: string = '';
    let chatDetails: ChatDetails | undefined = undefined;
    let messages: Message[] = [];
    let isLoadingMessages = false;
    let hasMoreMessages = true;
    let chatError: string | null = null;
    let messageListElement: HTMLElement; // To control scrolling
    let shouldScrollToBottom = true; // Flag to control auto-scroll

    // Derive the specific chat details from the store
    const currentChatDetails = derived(chatStore, ($chatStore) => {
        if (!chatId) return undefined;
        return $chatStore.chats[chatId];
    });

    const unsubscribeChatDetails = currentChatDetails.subscribe((details) => {
        if (details) {
            chatDetails = details;
            messages = details.messages || [];
            isLoadingMessages = details.isFetchingMessages;
            hasMoreMessages = details.hasMoreMessages;
            // Reset error when details update? Or handle specific error messages
            // chatError = null;
        } else {
            // Chat not found in store yet
            chatDetails = undefined;
            messages = [];
            isLoadingMessages = false; // Or true if we trigger a load?
            hasMoreMessages = true; // Assume more until loaded
        }
    });

    // Get current user ID from token
    onMount(() => {
        const token = localStorage.getItem('access_token');
        if (token) {
            const accessToken = localStorage.getItem("access_token");
            currentUserId = JwtUtil.getUserId(accessToken) || null;
        }

        // Request initial messages if chatId is set and messages are empty
        if (chatId && messages.length === 0 && hasMoreMessages && !isLoadingMessages) {
            console.log(`ChatWindow: Requesting initial messages for chat ${chatId}`);
            websocketStore.requestMessages({ chatId, limit: 30 }); // Request first batch
        }

        // Scroll to bottom initially
        scrollToBottom();
    });

    afterUpdate(() => {
        // Scroll to bottom after messages update if the flag is set
        if (shouldScrollToBottom && messageListElement) {
             scrollToBottom();
             shouldScrollToBottom = false; // Reset flag after scrolling
        }
    });

    onDestroy(() => {
        unsubscribeChatDetails();
        // Optionally clear active chat ID if this component manages it
        // chatStore.setActiveChat(null);
    });

    function handleSendMessage() {
        if (!newMessageContent.trim() || !chatId || !currentUserId) return;

        console.log(`Sending message to chat ${chatId}: ${newMessageContent}`);
        websocketStore.sendChatMessage({
            chatId: chatId,
            content: newMessageContent,
            // clientMessageId: crypto.randomUUID() // Optional: for optimistic UI
        });
        newMessageContent = ''; // Clear input
        shouldScrollToBottom = true; // Scroll down after sending
    }

    function handleLoadMoreMessages() {
        if (!chatId || isLoadingMessages || !hasMoreMessages || messages.length === 0) return;

        const oldestMessageTimestamp = messages[0]?.createdAt;
        console.log(`Requesting older messages for chat ${chatId} before ${oldestMessageTimestamp}`);
        websocketStore.requestMessages({
            chatId: chatId,
            before: oldestMessageTimestamp,
            limit: 30,
        });
        // Don't auto-scroll when loading older messages
        shouldScrollToBottom = false;
    }

    function scrollToBottom() {
        if (messageListElement) {
            // Use timeout to ensure DOM is updated before scrolling
            setTimeout(() => {
                 messageListElement.scrollTop = messageListElement.scrollHeight;
            }, 0);
        }
    }

    // Detect when new messages arrive to trigger scroll
    $: if (messages.length) {
        // This reactivity will trigger afterUpdate, where scrolling happens
        // We only set the flag if the latest message is potentially new
        // A more robust check might compare the last message ID before/after update
        shouldScrollToBottom = true;
    }

</script>

<div class="chat-window">
    <div class="chat-header">
        {#if chatDetails}
            <h3>{chatDetails.groupName || 'Chat'}</h3>
            <!-- Add participant info or other header details here -->
        {:else if chatId}
            <h3>Loading Chat...</h3>
        {:else}
            <h3>Select a Chat</h3>
        {/if}
    </div>

    <div class="message-list" bind:this={messageListElement}>
        {#if chatId}
            {#if isLoadingMessages && messages.length === 0}
                <p class="status-text">Loading messages...</p>
            {:else if hasMoreMessages && messages.length > 0}
                 <button class="load-more-btn" on:click={handleLoadMoreMessages} disabled={isLoadingMessages}>
                    {isLoadingMessages ? 'Loading...' : 'Load Older Messages'}
                </button>
            {/if}

            {#each messages as message (message.id)}
                {#if currentUserId}
                    <MessageItem {message} {currentUserId} />
                {/if}
            {:else}
                {#if !isLoadingMessages}
                    <p class="status-text">No messages yet. Start the conversation!</p>
                {/if}
            {/each}
        {:else}
            <p class="status-text">Please select a chat to view messages.</p>
        {/if}
        {#if chatError}
            <p class="error-text">Error: {chatError}</p>
        {/if}
    </div>

    {#if chatId && currentUserId}
        <div class="message-input-area">
            <input
                type="text"
                bind:value={newMessageContent}
                placeholder="Type your message..."
                on:keypress={(e) => e.key === 'Enter' && handleSendMessage()}
            />
            <button on:click={handleSendMessage} disabled={!newMessageContent.trim()}>Send</button>
        </div>
    {/if}
</div>

<style>
    .chat-window {
        display: flex;
        flex-direction: column;
        height: 100%; /* Make chat window fill its container */
        border: 1px solid #ccc;
        border-radius: 8px;
        overflow: hidden; /* Prevents content spillover */
    }

    .chat-header {
        padding: 10px 15px;
        border-bottom: 1px solid #eee;
        background-color: #f8f8f8;
    }
    .chat-header h3 {
        margin: 0;
        font-size: 1.1em;
    }

    .message-list {
        flex-grow: 1; /* Allows the list to take up available space */
        overflow-y: auto; /* Enables scrolling for messages */
        padding: 15px;
        display: flex;
        flex-direction: column; /* Stack messages vertically */
        background-color: #fff;
    }

    .load-more-btn {
        align-self: center;
        margin-bottom: 15px;
        padding: 5px 10px;
        border: 1px solid #ccc;
        background-color: #f0f0f0;
        border-radius: 5px;
        cursor: pointer;
    }
    .load-more-btn:disabled {
        cursor: not-allowed;
        opacity: 0.6;
    }

    .status-text {
        text-align: center;
        color: #888;
        margin-top: 20px;
    }
    .error-text {
        text-align: center;
        color: red;
        margin-top: 20px;
    }

    .message-input-area {
        display: flex;
        padding: 10px;
        border-top: 1px solid #eee;
        background-color: #f8f8f8;
    }

    .message-input-area input {
        flex-grow: 1;
        padding: 8px 10px;
        border: 1px solid #ccc;
        border-radius: 5px;
        margin-right: 10px;
    }

    .message-input-area button {
        padding: 8px 15px;
        border: none;
        background-color: #007bff;
        color: white;
        border-radius: 5px;
        cursor: pointer;
    }

    .message-input-area button:disabled {
        background-color: #aaa;
        cursor: not-allowed;
    }
</style>