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
    let isMobileView = $state(false);
    let showChatList = $state(true);

    const unsubscribe = chatStore.subscribe(($chatStore) => {
        activeChatId = $chatStore.active_chat_id;
    });

    const unsubscribeWs = websocketStore.subscribe(($wsStore) => {});

    function checkMobileView() {
        isMobileView = window.innerWidth <= 768;
    }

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

        // Check if we're in mobile view
        checkMobileView();
        window.addEventListener('resize', checkMobileView);
    });

    onDestroy(() => {
        unsubscribe();
        unsubscribeWs();
        window.removeEventListener('resize', checkMobileView);
    });

    function handleNewMessageClick() {
        showNewMessageModal = true;
    }

    function handleChatSelected(event: CustomEvent<{ chatId: string }>) {
        console.log("Chat selected in page:", event.detail.chatId);
        // In mobile view, switch to chat window when a chat is selected
        if (isMobileView && activeChatId) {
            showChatList = false;
        }
    }

    function handleBackToList() {
        showChatList = true;
    }

</script>

<div class="chat-page-container">
    <div class="chat-list-panel" class:mobile-hidden={isMobileView && !showChatList}>
        <ChatList 
            bind:activeChatId 
            on:newMessage={handleNewMessageClick} 
            on:chatSelected={handleChatSelected} 
        />
    </div>
    <div class="chat-window-panel" class:mobile-visible={isMobileView && !showChatList}>
        {#if activeChatId}
            {#if isMobileView}
                <div class="mobile-back-button-container">
                    <button class="mobile-back-button" on:click={handleBackToList}>
                        <svg viewBox="0 0 24 24" width="24" height="24">
                            <path d="M20 11H7.83l5.59-5.59L12 4l-8 8 8 8 1.41-1.41L7.83 13H20v-2z" fill="currentColor"></path>
                        </svg>
                        Back to messages
                    </button>
                </div>
            {/if}
            <ChatWindow chatId={activeChatId} on:backToList={handleBackToList} />
        {:else}
            <div class="no-chat-selected">
                <h2>Select a message</h2>
                <p>Choose from your existing conversations, start a new one, or just keep swimming.</p>
                <button class="new-message-button-placeholder" on:click={handleNewMessageClick}>
                    New message
                </button>
            </div>
        {/if}
    </div>
</div>

{#if showNewMessageModal}
    <NewMessageModal onClose={() => showNewMessageModal = false} />
{/if}

<style>
    .chat-page-container {
        display: flex;
        height: 100%;
        width: 100%;
        overflow: hidden; 
        background-color: var(--bg-color);
        color: var(--text-color);
    }

    .chat-list-panel {
        width: 350px;
        min-width: 300px;
        max-width: 40%;
        height: 100%;
        border-right: 1px solid var(--gray-color); 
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
        color: var(--dark-gray-color); 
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

    .mobile-back-button-container {
        padding: 10px 16px;
        background-color: var(--bg-color);
        border-bottom: 1px solid var(--gray-color);
    }

    .mobile-back-button {
        display: flex;
        align-items: center;
        gap: 8px;
        background: none;
        border: none;
        color: var(--secondary-color);
        font-weight: 600;
        padding: 8px 0;
        cursor: pointer;
    }

    .mobile-hidden {
        display: none !important;
    }

    .mobile-visible {
        display: flex !important;
    }

    @media (max-width: 768px) {
        .chat-page-container {
            position: relative;
        }
        
        .chat-list-panel {
            width: 100%;
            max-width: 100%;
            border-right: none;
            position: absolute;
            top: 0;
            left: 0;
            right: 0;
            bottom: 0;
            z-index: 1;
        }
        
        .chat-window-panel {
            width: 100%;
            max-width: 100%;
            position: absolute;
            top: 0;
            left: 0;
            right: 0;
            bottom: 0;
            z-index: 2;
            display: none;
        }
    }
</style>