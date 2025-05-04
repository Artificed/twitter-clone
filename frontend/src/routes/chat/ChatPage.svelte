<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import ChatList from '../../lib/components/chat/ChatList.svelte';
    import ChatWindow from '../../lib/components/chat/ChatWindow.svelte';
    import NewMessageModal from '../../lib/components/chat/modals/NewMessageModal.svelte';
    import { chatStore } from '../../lib/stores/chatStore';
    import { websocketStore, websocketActions } from '../../lib/stores/websocketStore';
    import { get } from 'svelte/store'; 
    import authService from '$lib/api/services/auth-service';

    let activeChatId: string | null = $state(null);
    let showNewMessageModal = $state(false);

    const unsubscribe = chatStore.subscribe(($chatStore) => {
        activeChatId = $chatStore.active_chat_id;
    });

    // Keep WS subscription for potential status display
    const unsubscribeWs = websocketStore.subscribe(($wsStore) => {});

    onMount(async () => {
        const status = await authService.checkAuthStatus();
        if (status.isAuthenticated == false) {
            authService.logout();
        }

        const currentChats = get(chatStore).chats;
        const wsStatus = get(websocketStore).status;

        if (Object.keys(currentChats).length === 0 && wsStatus === 'connected') {
            websocketActions.requestChatList();
        }
    });

    onDestroy(() => {
        unsubscribe();
        unsubscribeWs();
    });

    function handleNewMessageClick() {
        showNewMessageModal = true;
    }

    function handleChatSelected(event: CustomEvent<{ chatId: string }>) {
        // This might be handled directly by chatStore.setActiveChat in ChatList now
        // but keeping it in case direct interaction is needed
        console.log("Chat selected in page:", event.detail.chatId);
    }

</script>

<div class="chat-page-container">
    <div class="chat-list-panel">
        <ChatList 
            bind:activeChatId 
            on:newMessage={handleNewMessageClick} 
            on:chatSelected={handleChatSelected} 
        />
    </div>
    <div class="chat-window-panel">
        {#if activeChatId}
            <!-- Corrected prop name: chatId -->
            <ChatWindow chatId={activeChatId} />
        {:else}
            <!-- Corrected closing div placement -->
            <div class="no-chat-selected">
                <h2>Select a message</h2>
                <p>Choose from your existing conversations, start a new one, or just keep swimming.</p>
                <button class="new-message-button-placeholder" onclick={handleNewMessageClick}>
                    New message
                </button>
            </div>
        {/if}
    </div>
    <!-- Potential third column for details could go here -->
</div>

{#if showNewMessageModal}
    <NewMessageModal onClose={() => showNewMessageModal = false} />
{/if}

<style>
    .chat-page-container {
        display: flex;
        height: 100%; /* Fill the main content area */
        width: 100%;
        overflow: hidden; 
        background-color: var(--bg-color);
        color: var(--text-color);
    }

    .chat-list-panel {
        width: 350px; /* Typical width for chat list */
        min-width: 300px;
        max-width: 40%; /* Responsive constraint */
        height: 100%;
        border-right: 1px solid var(--gray-color); /* Use theme variable */
        display: flex;
        flex-direction: column;
    }

    .chat-window-panel {
        flex: 1;
        height: 100%;
        display: flex;
        flex-direction: column;
        overflow: hidden;
    }

    .no-chat-selected {
        display: flex;
        flex-direction: column;
        align-items: center; 
        justify-content: center;
        height: 100%;
        padding: 2rem;
        text-align: center;
    }

    .no-chat-selected h2 {
        font-size: 1.8rem;
        font-weight: 800;
        margin-bottom: 0.5rem;
    }

    .no-chat-selected p {
        color: var(--dark-gray-color); /* Adjust based on theme */
        margin-bottom: 1.5rem;
        max-width: 300px;
    }

    .new-message-button-placeholder {
        background-color: var(--secondary-color);
        color: var(--primary-color);
        border: none;
        padding: 0.8rem 1.5rem;
        border-radius: 9999px;
        font-weight: bold;
        cursor: pointer;
        transition: background-color var(--fast-transition-speed);
    }

    .new-message-button-placeholder:hover {
        opacity: 0.9;
    }

    /* Responsive adjustments */
    @media (max-width: 768px) {
        .chat-list-panel {
            width: 100%;
            max-width: 100%;
            border-right: none;
        }
        .chat-window-panel {
            display: none; /* Hide window on small screens initially */
        }
        
        /* Add logic later to show window when a chat is selected, potentially overlaying
        .chat-page-container.show-chat-window .chat-list-panel {
             display: none;
        }
        .chat-page-container.show-chat-window .chat-window-panel {
             display: flex;
             width: 100%;
        } */
    }
</style>