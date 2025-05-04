<script lang="ts">
  import { chatStore } from "../../stores/chatStore";
  import type { ChatDetails } from "../../models/chatModels";
  import { getChatDisplayName } from "../../models/chatModels";
  import { onDestroy, onMount } from "svelte";
  import { derived, get } from "svelte/store";
  import { JwtUtil } from "../../utils/jwt";
  import { websocketStore, websocketActions } from "../../stores/websocketStore";

  let chats: ChatDetails[] = [];
  let activeChatId: string | null = null;
  let currentUserId: string | null = null;
  let wsStatus: 'disconnected' | 'connecting' | 'connected' | 'error' = 'disconnected';

  // Sort chats by most recent message first
  const sortedChats = derived(chatStore, ($chatStore) => {
    return Object.values($chatStore.chats).sort((a, b) => {
      const timeA = new Date(a.last_message_timestamp).getTime()
        ? new Date(a.last_message_timestamp).getTime()
        : 0;
      const timeB = b.last_message_timestamp
        ? new Date(b.last_message_timestamp).getTime()
        : 0;
      return timeB - timeA;
    });
  });

  const unsubscribeActiveId = chatStore.subscribe(($chatStore) => {
    activeChatId = $chatStore.active_chat_id;
  });

  const unsubscribeChats = sortedChats.subscribe((value) => {
    chats = value;
  });

  // Monitor WebSocket connection status
  const unsubscribeWs = websocketStore.subscribe(($wsStore) => {
    wsStatus = $wsStore.status;
    
    // Only request chat list once when WebSocket connects and we have no chats
    if (wsStatus === 'connected' && chats.length === 0) {
      websocketActions.requestChatList();
    }
  });

  onMount(() => {
    const token = localStorage.getItem("access_token");
    if (token) {
      currentUserId = JwtUtil.getUserId(token);
    }
    
    // If chats are empty but WebSocket is already connected, request chats
    // This avoids duplicate requests from both components
    const currentWsStatus = get(websocketStore).status;
    if (chats.length === 0 && currentWsStatus === 'connected') {
      websocketActions.requestChatList();
    }
  });

  onDestroy(() => {
    unsubscribeChats();
    unsubscribeActiveId();
    unsubscribeWs();
  });

  function selectChat(chatId: string) {
    chatStore.setActiveChat(chatId);
  }
</script>

<div class="chat-list-container">
  <div class="chat-list-header">
    <h4>Chats</h4>
    {#if wsStatus !== 'connected'}
      <div class="connection-status {wsStatus}">
        {wsStatus === 'connecting' ? 'Connecting...' : 
         wsStatus === 'error' ? 'Connection Error' : 'Disconnected'}
      </div>
    {/if}
  </div>
  
  {#if chats.length === 0}
    <div class="loading-container">
      {#if wsStatus === 'connected'}
        <p class="no-chats">No active chats.</p>
      {:else}
        <p class="loading">Connecting to chat service...</p>
      {/if}
    </div>
  {:else}
    <ul class="chat-list">
      {#each chats as chat (chat.id)}
        <!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role -->
        <li
          class="chat-list-item"
          class:active={chat.id === activeChatId}
          on:click={() => selectChat(chat.id)}
          role="button"
          tabindex="0"
          on:keypress={(e) => e.key === "Enter" && selectChat(chat.id)}
        >
          <div class="chat-item-content">
            <span class="chat-name">{getChatDisplayName(chat, currentUserId)}</span>
            {#if chat.last_message_timestamp}
              <span class="last-message-time">
                {new Date(chat.last_message_timestamp).toLocaleTimeString([], {
                  hour: "2-digit",
                  minute: "2-digit",
                })}
              </span>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .chat-list-container {
    border-right: 1px solid #ccc;
    height: 100%;
    display: flex;
    flex-direction: column;
    min-width: 250px;
    background-color: #f9f9f9;
  }
  
  .chat-list-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 15px;
    border-bottom: 1px solid #eee;
    background-color: #f1f1f1;
  }
  
  .chat-list-header h4 {
    margin: 0;
    font-size: 1.1em;
  }
  
  .connection-status {
    font-size: 0.8em;
    padding: 2px 6px;
    border-radius: 4px;
  }
  
  .connection-status.connecting {
    background-color: #fff6dd;
    color: #856404;
  }
  
  .connection-status.disconnected {
    background-color: #f8d7da;
    color: #721c24;
  }
  
  .connection-status.error {
    background-color: #f8d7da;
    color: #721c24;
  }

  .loading-container {
    display: flex;
    justify-content: center;
    align-items: center;
    flex-grow: 1;
  }
  
  .loading, .no-chats {
    padding: 20px;
    text-align: center;
    color: #888;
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
  }
  
  .chat-item-content {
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
</style>

