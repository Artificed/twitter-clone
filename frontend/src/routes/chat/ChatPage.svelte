<script lang="ts">
    import { onMount, onDestroy, afterUpdate } from 'svelte';
    import ChatList from '../../lib/components/chat/ChatList.svelte';
    import ChatWindow from '../../lib/components/chat/ChatWindow.svelte';
    import { chatStore } from '../../lib/stores/chatStore';
    import { websocketStore, websocketActions } from '../../lib/stores/websocketStore';
    import { get } from 'svelte/store'; 

    let activeChatId: string | null = null;

    const unsubscribe = chatStore.subscribe(($chatStore) => {
        activeChatId = $chatStore.active_chat_id;
    });

    const unsubscribeWs = websocketStore.subscribe(($wsStore) => {});

    onMount(() => {
        const currentChats = get(chatStore).chats;
        const wsStatus = get(websocketStore).status;

        if (Object.keys(currentChats).length === 0 && wsStatus === 'connected') {
            websocketActions.requestChatList();
        }
    });

    afterUpdate(() => {});

    onDestroy(() => {
        unsubscribe();
        unsubscribeWs();
    });
</script>

<div class="chat-page-container">
    <div class="chat-content">
        <div class="chat-list-panel">
            <ChatList />
        </div>
        <div class="chat-window-panel">
            <ChatWindow chatId={activeChatId} />
        </div>
    </div>
</div>

<style>
    .chat-page-container {
        display: flex;
        flex-direction: column;
        height: calc(100vh - 60px);
        width: 100%;
        overflow: hidden; 
    }

    .chat-content {
        display: flex;
        flex: 1;
        overflow: hidden;
        height: 100%; 
    }

    .chat-list-panel {
        width: 300px; 
        height: 100%;
        overflow-y: auto;
    }

    .chat-window-panel {
        flex: 1;
        height: 100%;
        overflow: hidden;
    }
</style>