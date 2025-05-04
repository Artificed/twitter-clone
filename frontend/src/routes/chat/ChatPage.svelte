<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import ChatList from '../../lib/components/chat/ChatList.svelte';
    import ChatWindow from '../../lib/components/chat/ChatWindow.svelte';
    import { chatStore } from '../../lib/stores/chatStore';
    import { websocketStore } from '../../lib/stores/websocketStore';
    import { get } from 'svelte/store'; 

    let activeChatId: string | null = null;

    const unsubscribe = chatStore.subscribe(($chatStore) => {
        activeChatId = $chatStore.activeChatId;
    });

    onMount(() => {
        const currentChats = get(chatStore).chats;
        const wsStatus = get(websocketStore).status;

        if (Object.keys(currentChats).length === 0 && wsStatus === 'connected') {
            console.log('ChatPage: Requesting initial chat list...');
        } else if (wsStatus !== 'connected') {
             console.warn('ChatPage: WebSocket not connected, cannot request chat list.');
        }
    });

    onDestroy(() => {
        unsubscribe();
    });

</script>

<div class="chat-page-layout">
    <div class="chat-list-panel">
        <ChatList />
    </div>
    <div class="chat-window-panel">
        <!-- Pass activeChatId to ChatWindow -->
        <ChatWindow chatId={activeChatId} />
    </div>
</div>

<style>
    .chat-page-layout {
        display: flex;
        height: calc(100vh - 60px);
        width: 100%;
        overflow: hidden; 
    }

    .chat-list-panel {
        flex: 0 0 300px; 
        height: 100%;
        overflow-y: auto;
    }

    .chat-window-panel {
        flex: 1 1 auto;
        height: 100%;
        display: flex; 
        flex-direction: column;
    }
</style>