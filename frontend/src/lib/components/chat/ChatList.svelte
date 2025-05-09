<script lang="ts">
  import { chatStore } from "../../stores/chatStore";
  import type { ChatDetails } from "../../models/chatModels";
  import { getChatDisplayName } from "../../models/chatModels";
  import { onDestroy, onMount, createEventDispatcher } from "svelte";
  import { get } from "svelte/store"; 
  import { JwtUtil } from "../../utils/jwt";
  import { websocketStore, websocketActions } from "../../stores/websocketStore";

  let { activeChatId = $bindable(null) } = $props<{ activeChatId: string | null }>();

  const dispatch = createEventDispatcher();

  let chats: ChatDetails[] = $state([]);
  let currentUserId: string | null = $state(null);
  let wsStatus: 'disconnected' | 'connecting' | 'connected' | 'error' = $state('disconnected');
  let searchTerm = $state('');

  const sortedChats = $derived(
    Object.values(get(chatStore).chats).sort((a, b) => {
      const timeA = new Date(a.last_message_timestamp || 0).getTime();
      const timeB = new Date(b.last_message_timestamp || 0).getTime();
      return timeB - timeA;
    })
  );

  const filteredChats = $derived(
    chats.filter(chat => {
      if (!searchTerm) return true;
      const name = getChatDisplayName(chat, currentUserId).toLowerCase();
      return name.includes(searchTerm.toLowerCase());
    })
  );

  const unsubscribeChats = chatStore.subscribe(($chatStore) => {
    activeChatId = $chatStore.active_chat_id;
    
    chats = Object.values($chatStore.chats).sort((a, b) => {
      const timeA = new Date(a.last_message_timestamp || 0).getTime();
      const timeB = new Date(b.last_message_timestamp || 0).getTime();
      return timeB - timeA;
    });
  });

  const unsubscribeWs = websocketStore.subscribe(($wsStore) => {
    wsStatus = $wsStore.status;
    
    if (wsStatus === 'connected' && chats.length === 0) {
      websocketActions.requestChatList();
    }
  });

  onMount(() => {
    const token = localStorage.getItem("access_token");
    if (token) {
      currentUserId = JwtUtil.getUserId(token);
    }
    
    const currentWsStatus = get(websocketStore).status;
    if (chats.length === 0 && currentWsStatus === 'connected') {
      websocketActions.requestChatList();
    }
  });

  onDestroy(() => {
    unsubscribeChats();
    unsubscribeWs();
  });

  function selectChat(chatId: string) {
    chatStore.setActiveChat(chatId);
    dispatch('chatSelected', { chatId });
  }

  function handleDeleteChat(event: MouseEvent, chatId: string) {
    event.stopPropagation(); 
      chatStore.deleteChat(chatId);
  }

  function handleNewMessage() {
    dispatch('newMessage');
  }

  function formatTimestamp(timestamp: string | null | undefined): string {
      if (!timestamp) return '';
      const date = new Date(timestamp);
      const now = new Date();
      const diffSeconds = Math.floor((now.getTime() - date.getTime()) / 1000);
      const diffDays = Math.floor(diffSeconds / (60 * 60 * 24));

      if (diffSeconds < 60) return `${diffSeconds}s`;
      if (diffSeconds < 3600) return `${Math.floor(diffSeconds / 60)}m`;
      if (diffSeconds < 86400) return `${Math.floor(diffSeconds / 3600)}h`;
      if (diffDays < 7) return date.toLocaleDateString(undefined, { weekday: 'short' }).slice(0, 3);
      return date.toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
  }

</script>

<div class="chat-list-container">
  <div class="chat-list-header">
    <h4>Messages</h4>
    <button aria-label="new-message" class="new-message-button" title="New message" onclick={handleNewMessage}>
        <svg viewBox="0 0 24 24" aria-hidden="true"><g><path d="M19.75 3H4.25C3.01 3 2 4.01 2 5.25v13.5C2 19.99 3.01 21 4.25 21H19.75c1.24 0 2.25-1.01 2.25-2.25V5.25C22 4.01 20.99 3 19.75 3zM10 14H8v-2H6v-2h2V8h2v2h2v2h-2v2zm5.5-5H14v-2h1.5c.83 0 1.5.67 1.5 1.5s-.67 1.5-1.5 1.5z"></path></g></svg>
    </button>
  </div>

  <div class="search-bar-container">
      <input 
          type="text" 
          placeholder="Search Direct Messages" 
          class="search-input" 
          bind:value={searchTerm}
      />
      <div class="search-icon">
          <svg viewBox="0 0 24 24" aria-hidden="true"><g><path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z"></path></g></svg>
      </div>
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
      {#each filteredChats as chat (chat.id)}
      <!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role -->
      <!-- svelte-ignore a11y_click_events_have_key_events -->
        <li
          class="chat-list-item"
          class:active={chat.id === activeChatId}
          onclick={() => selectChat(chat.id)}
          role="button"
          tabindex="0"
        >
          <div class="chat-avatar">
              <img src={chat.group_image_url || "https://via.placeholder.com/40"} alt="Chat avatar" />
          </div>
          <div class="chat-item-content">
            <div class="chat-item-header">
                <span class="chat-name">{getChatDisplayName(chat, currentUserId)}</span>
                {#if chat.last_message_timestamp}
                  <span class="last-message-time">
                    · {formatTimestamp(chat.last_message_timestamp)}
                  </span>
                {/if}
            </div>
          </div>
          <button 
            class="delete-chat-button" 
            aria-label="Delete chat" 
            title="Delete chat"
            onclick={(e) => handleDeleteChat(e, chat.id)}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true"><g><path d="M16 6V4.5C16 3.12 14.88 2 13.5 2h-3C9.12 2 8 3.12 8 4.5V6H4v2h16V6h-4zm-2 0h-4V4.5C10 4.22 10.22 4 10.5 4h3c.28 0 .5.22.5.5V6zM5 20.5c0 1.38 1.12 2.5 2.5 2.5h9c1.38 0 2.5-1.12 2.5-2.5V9H5v11.5z"></path></g></svg>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .chat-list-container {
    height: 100%;
    display: flex;
    flex-direction: column;
    min-width: 250px;
    background-color: var(--bg-color);
    color: var(--text-color);
  }
  
  .chat-list-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 16px;
    background-color: var(--bg-color); 
    border-bottom: 1px solid var(--gray-color);
    position: sticky;
    top: 0;
    z-index: 1;
  }
  
  .chat-list-header h4 {
    margin: 0;
    font-size: 1.25rem; 
    font-weight: 800;
  }

  .new-message-button {
      background: none;
      border: none;
      padding: 8px;
      margin: -8px; 
      cursor: pointer;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      color: var(--text-color);
  }
  .new-message-button:hover {
      background-color: var(--light-gray-muted-color);
  }
  .new-message-button svg {
      width: 20px;
      height: 20px;
      fill: currentColor;
  }

  .search-bar-container {
      padding: 8px 16px;
      background-color: var(--bg-color);
      border-bottom: 1px solid var(--gray-color);
      display: flex;
      align-items: center;
      position: relative;
  }

  .search-input {
      flex-grow: 1;
      padding: 10px 15px 10px 40px;
      border-radius: 9999px;
      border: 1px solid var(--gray-color);
      background-color: transparent;
      color: var(--text-color);
      font-size: 15px;
      outline: none;
  }
  .search-input:focus {
      border-color: var(--secondary-color);
      background-color: var(--bg-color);
  }

  .search-icon {
    position: absolute;
    left: 28px;
    top: 50%;
    transform: translateY(-50%);
    color: var(--dark-gray-color);
    pointer-events: none;
  }
  .search-icon svg {
    width: 18px;
    height: 18px;
    fill: currentColor;
  }

  .chat-list {
    list-style: none;
    padding: 0;
    margin: 0;
    flex-grow: 1;
    overflow-y: auto;
    padding-top: 0; 
  }

  .chat-list-item {
    padding: 12px 16px;
    border-bottom: 0.5px solid var(--gray-color);
    cursor: pointer;
    display: flex;
    align-items: center;
    gap: 8px; 
    position: relative; 
  }
  
  .chat-avatar {
      width: 40px;
      height: 40px;
      border-radius: 50%;
      overflow: hidden;
      flex-shrink: 0;
  }
  .chat-avatar img {
      width: 100%;
      height: 100%;
      object-fit: cover;
  }

  .chat-item-content {
    flex-grow: 1;
    overflow: hidden; 
    min-width: 0;
  }

  .chat-item-header {
      display: flex;
      align-items: baseline;
      gap: 4px;
      margin-bottom: 2px;
  }

  .chat-name {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    margin-right: 10px;
    font-weight: bold;
    font-size: 15px;
  }

  .last-message-time {
    font-size: 14px;
    color: var(--dark-gray-color);
    white-space: nowrap;
    margin-left: auto; 
  }

  .delete-chat-button {
    background: none;
    border: none;
    padding: 6px; 
    margin: -6px; 
    cursor: pointer;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--dark-gray-color); 
    flex-shrink: 0;
    opacity: 0; 
    transition: opacity 0.2s ease-in-out, background-color 0.2s ease-in-out;
  }

  .chat-list-item:hover .delete-chat-button {
    opacity: 1; 
  }

  .delete-chat-button:hover {
    background-color: var(--light-gray-muted-color); 
    color: var(--danger-color); 
  }

  .delete-chat-button svg {
    width: 18px;
    height: 18px;
    fill: currentColor;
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
</style>

