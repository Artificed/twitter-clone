<script lang="ts">
  import { onMount, onDestroy, afterUpdate } from "svelte";
  import { chatStore } from "../../stores/chatStore";
  import type { ChatDetails, Message } from "../../models/chatModels";
  import { getChatDisplayName, sortMessages } from "../../models/chatModels";
  import { websocketStore, websocketActions } from "../../stores/websocketStore";
  import MessageItem from "./MessageItem.svelte";
  import { derived, get } from "svelte/store";
  import { JwtUtil } from "../../utils/jwt";

  // Prop for the active chat ID
  export let chatId: string | null = null;

  let currentUserId: string | null = null;
  let newMessageContent: string = "";
  let chatDetails: ChatDetails | undefined = undefined;
  let messages: Message[] = [];
  let isLoadingMessages = false;
  let hasMoreMessages = true;
  let chatError: string | null = null;
  let messageListElement: HTMLElement;
  let shouldScrollToBottom = true;
  let previousMessageCount = 0;
  let wsStatus: 'disconnected' | 'connecting' | 'connected' | 'error' = 'disconnected';

  // Derive the specific chat details from the store
  const currentChatDetails = derived(chatStore, ($chatStore) => {
    if (!chatId) return undefined;
    const chatDetails = $chatStore.chats[chatId];
    return chatDetails;
  });

  // Subscribe to the WebSocket status
  const unsubscribeWs = websocketStore.subscribe(($wsStore) => {
    wsStatus = $wsStore.status;
  });

  // Subscribe to chat details changes
  const unsubscribeChatDetails = currentChatDetails.subscribe((details) => {
    if (details) {
      chatDetails = details;
      // Make a deep copy of messages and sort them to prevent mutation issues
      const newMessages = details.messages || [];
      isLoadingMessages = details.is_fetching_messages;
      hasMoreMessages = details.has_more_messages;
      chatError = null;
      
      // Sort messages by timestamp
      messages = sortMessages([...newMessages]);
    } else {
      // Chat not found in store yet
      chatDetails = undefined;
      messages = [];
      isLoadingMessages = false;
      hasMoreMessages = true;
    }
  });

  // Get current user ID from token
  onMount(() => {
    const token = localStorage.getItem("access_token");
    if (token) {
      currentUserId = JwtUtil.getUserId(token) || null;
    }
    
    // Force refresh the connection if needed
    const wsState = get(websocketStore);
    if (wsState.status !== 'connected') {
      websocketActions.checkAndConnect();
    }
  });

  // Reactive statement to load initial messages when chatId becomes available or changes
  $: if (chatId && wsStatus === 'connected') {
    const currentChatState = get(chatStore);
    const details = currentChatState.chats[chatId];

    if (
      details &&
      details.messages.length === 0 &&
      details.has_more_messages &&
      !details.is_fetching_messages
    ) {
      websocketActions.requestMessages({ chat_id: chatId, limit: 30 });
      shouldScrollToBottom = true;
    } else if (!details) {
      websocketActions.requestChatList();
    }
  }

  // Reactive statement to detect new messages and trigger scroll
  $: {
    // Check if messages length increased (new message added)
    if (messages.length > previousMessageCount) {
      shouldScrollToBottom = true;
    }
    // Update previous count for next comparison
    previousMessageCount = messages.length;
  }

  afterUpdate(() => {
    // Scroll to bottom after messages update if the flag is set
    if (shouldScrollToBottom && messageListElement) {
      scrollToBottom();
      shouldScrollToBottom = false;
    }
  });

  onDestroy(() => {
    unsubscribeChatDetails();
    unsubscribeWs();
  });

  function handleSendMessage() {
    if (!newMessageContent.trim() || !chatId || !currentUserId) return;

    websocketActions.sendChatMessage({
      chat_id: chatId,
      content: newMessageContent,
    });
    newMessageContent = "";
    shouldScrollToBottom = true;
  }

  function handleLoadMoreMessages() {
    if (
      !chatId ||
      isLoadingMessages ||
      !hasMoreMessages ||
      messages.length === 0
    )
      return;

    const oldestMessageTimestamp = messages[0]?.created_at;
    websocketActions.requestMessages({
      chat_id: chatId,
      before: oldestMessageTimestamp,
      limit: 30,
    });
    shouldScrollToBottom = false;
  }

  function scrollToBottom() {
    if (messageListElement) {
      setTimeout(() => {
        messageListElement.scrollTop = messageListElement.scrollHeight;
      }, 0);
    }
  }
</script>

<div class="chat-window">
  <div class="chat-header">
    {#if chatDetails}
      <h3>{getChatDisplayName(chatDetails, currentUserId)}</h3>
      
      {#if wsStatus !== 'connected'}
        <div class="connection-status {wsStatus}">
          {wsStatus === 'connecting' ? 'Connecting...' : 
          wsStatus === 'error' ? 'Connection Error' : 'Disconnected'}
        </div>
      {/if}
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
        <button
          class="load-more-btn"
          on:click={handleLoadMoreMessages}
          disabled={isLoadingMessages}
        >
          {isLoadingMessages ? "Loading..." : "Load Older Messages"}
        </button>
      {/if}

      {#if messages.length > 0}
        <div class="messages-container">
          {#each messages as message (message.id)}
            {#if currentUserId}
              <MessageItem {message} {currentUserId} />
            {/if}
          {/each}
        </div>
      {:else}
        {#if !isLoadingMessages}
          <p class="status-text">No messages yet. Start the conversation!</p>
        {/if}
      {/if}
    {:else}
      <p class="status-text">Please select a chat to view messages.</p>
    {/if}
    
    {#if chatError}
      <p class="error-text">Error: {chatError}</p>
    {/if}
  </div>

  {#if chatId && currentUserId && wsStatus === 'connected'}
    <div class="message-input-area">
      <input
        type="text"
        bind:value={newMessageContent}
        placeholder="Type your message..."
        on:keypress={(e) => e.key === "Enter" && handleSendMessage()}
      />
      <button 
        on:click={handleSendMessage} 
        disabled={!newMessageContent.trim() || wsStatus !== 'connected'}>
        Send
      </button>
    </div>
  {/if}
</div>

<style>
  .chat-window {
    display: flex;
    flex-direction: column;
    height: 100%;
    border: 1px solid #ccc;
    border-radius: 8px;
    overflow: hidden;
    background-color: #fff;
  }

  .chat-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 10px 15px;
    border-bottom: 1px solid #eee;
    background-color: #f8f8f8;
  }
  
  .chat-header h3 {
    margin: 0;
    font-size: 1.1em;
    margin-right: auto;
  }
  
  .connection-status {
    font-size: 0.7em;
    padding: 2px 6px;
    border-radius: 4px;
    margin-left: 10px;
  }

  .message-list {
    flex-grow: 1;
    overflow-y: auto;
    padding: 15px;
    display: flex;
    flex-direction: column;
    background-color: #f9f9f9;
    min-height: 300px;
  }
  
  .messages-container {
    display: flex;
    flex-direction: column;
    width: 100%;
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

