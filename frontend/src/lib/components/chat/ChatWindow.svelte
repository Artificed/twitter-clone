<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { chatStore } from "../../stores/chatStore";
  import type { ChatDetails, Message } from "../../models/chatModels";
  import { getChatDisplayName, sortMessages } from "../../models/chatModels";
  import { websocketStore, websocketActions } from "../../stores/websocketStore";
  import MessageItem from "./MessageItem.svelte";
  import { derived, get } from "svelte/store";
  import { JwtUtil } from "../../utils/jwt";
  import { createEventDispatcher } from "svelte";
  import AddParticipantModal from './modals/AddParticipantModal.svelte'; 
  import RemoveParticipantModal from './modals/RemoveParticipantModal.svelte';
  import chatService from "../../api/services/chat-service"; // Ensure chatService is imported

  let { chatId = null } = $props<{ chatId: string | null }>();

  let currentUserId: string | null = $state(null);
  let newMessageContent: string = $state("");
  let chatDetails: ChatDetails | undefined = $state(undefined);
  let messages: Message[] = $state([]);
  let isLoadingMessages = $state(false);
  let hasMoreMessages = $state(true)
  let chatError: string | null = $state(null);
  let messageListElement: HTMLElement | undefined = $state();
  let shouldScrollToBottom = $state(true);
  let previousMessageCount = $state(0);
  let wsStatus: 'disconnected' | 'connecting' | 'connected' | 'error' = $state('disconnected');
  let showChatInfo = $state(false);
  let showParticipantOptions = $state(false); 
  let showAddModal = $state(false);
  let showRemoveModal = $state(false); 
  let fileInput: HTMLInputElement | undefined = $state();
  let isUploading = $state(false);
  let uploadError: string | null = $state(null);

  const dispatch = createEventDispatcher();

  const currentChatDetails = derived(chatStore, ($chatStore) => {
    if (!chatId) return undefined;
    const chatDetails = $chatStore.chats[chatId];
    return chatDetails;
  });

  const unsubscribeWs = websocketStore.subscribe(($wsStore) => {
    wsStatus = $wsStore.status;
  });

  const unsubscribeChatDetails = currentChatDetails.subscribe((details) => {
    if (details) {
      chatDetails = details;
      const newMessages = details.messages || [];
      isLoadingMessages = details.is_fetching_messages;
      hasMoreMessages = details.has_more_messages;
      chatError = null;
      
      messages = sortMessages([...newMessages]);
    } else {
      chatDetails = undefined;
      messages = [];
      isLoadingMessages = false;
      hasMoreMessages = true;
    }
  });

  onMount(() => {
    const token = localStorage.getItem("access_token");
    if (token) {
      currentUserId = JwtUtil.getUserId(token) || null;
    }
    
    const wsState = get(websocketStore);
    if (wsState.status !== 'connected') {
      websocketActions.checkAndConnect();
    }
  });

  $effect(() => {
    if (chatId && wsStatus === 'connected') {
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
  });

  $effect(() => {
    if (messages.length > previousMessageCount) {
      shouldScrollToBottom = true;
    }
    previousMessageCount = messages.length;
  });

  $effect(() => {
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
        messageListElement!.scrollTop = messageListElement!.scrollHeight;
      }, 0);
    }
  }

  function openChatInfo() {
      showChatInfo = true;
  }

  function handleUnsend(event: CustomEvent<{ messageId: string }>) {
      if (!chatId) return;
      websocketActions.unsendMessage({ message_id: event.detail.messageId, chat_id: chatId });
  }

  function toggleParticipantOptions() {
    showParticipantOptions = !showParticipantOptions;
  }

  function openAddModal() {
    showAddModal = true;
    showParticipantOptions = false; 
  }

  function openRemoveModal() {
    showRemoveModal = true;
    showParticipantOptions = false; 
  }

  function triggerFileInput() {
    fileInput?.click();
  }

  async function handleFileSelected(event: Event) {
    const target = event.target as HTMLInputElement;
    const file = target.files?.[0];

    if (file && chatId) {
      isUploading = true;
      uploadError = null;
      shouldScrollToBottom = true; // Expect a new message (or at least UI update)

      console.log("Uploading file:", file.name); // Log start

      try {
        // Use the imported chatService
        const result = await chatService.uploadChatMedia(chatId, file);
        console.log("Upload result:", result); // Log result

        if (!result.success) {
          uploadError = result.error || 'Failed to upload file.';
          console.error("Upload error:", uploadError); // Log error
        } else {
          // Success! The websocket message should handle adding the message to the UI.
          console.log("Upload successful, waiting for WebSocket message.");
        }
      } catch (err: any) {
        console.error("Exception during upload:", err); // Log exception
        uploadError = err.message || 'An unexpected error occurred during upload.';
      } finally {
        // Reset file input value to allow selecting the same file again
        if (fileInput) {
          fileInput.value = '';
        }
        isUploading = false;
        console.log("Upload process finished."); // Log end
      }
    } else {
       console.log("File selection cancelled or chatId missing.");
    }
  }
</script>

<div class="chat-window">
  <div class="chat-header">
    {#if chatDetails}
      <div class="chat-header-info">
          <!-- Add back button for mobile later -->
          <div class="chat-avatar-header">
              <!-- Placeholder avatar -->
              <img src={chatDetails.group_image_url || "https://via.placeholder.com/32"} alt="Chat avatar" />
          </div>
          <div class="chat-header-text">
              <h3 class="chat-title">{getChatDisplayName(chatDetails, currentUserId)}</h3>
              <!-- Optional: Add participant count or status -->
              <!-- <span class="chat-subtitle">{chatDetails.participants?.length} participants</span> -->
          </div>
      </div>
      <div class="header-actions">
        <button aria-label="info" class="info-button" title="Conversation info" onclick={toggleParticipantOptions} > 
            <svg viewBox="0 0 24 24" aria-hidden="true"><g><path d="M12 1.75C6.34 1.75 1.75 6.34 1.75 12S6.34 22.25 12 22.25 22.25 17.66 22.25 12 17.66 1.75 12 1.75zm-.25 14.5v-6.5h.5c.97 0 1.75.78 1.75 1.75v3c0 .97-.78 1.75-1.75 1.75h-.5zm.25-8.5c-.69 0-1.25-.56-1.25-1.25S11.31 5 12 5s1.25.56 1.25 1.25S12.69 7.75 12 7.75z"></path></g></svg>
        </button>
        {#if showParticipantOptions}
          <div class="participant-options">
              <button onclick={openAddModal}>Add Participants</button>
              <button onclick={openRemoveModal}>Remove Participants</button>
          </div>
        {/if}
      </div>
    {:else if chatId}
      <div class="chat-header-info">
          <h3 class="chat-title">Loading Chat...</h3>
      </div>
    {/if}
  </div>

  <div class="message-list" bind:this={messageListElement}>
    {#if chatId}
      {#if isLoadingMessages && messages.length === 0}
        <p class="status-text">Loading messages...</p>
      {:else if hasMoreMessages && messages.length > 0}
        <button
          class="load-more-btn"
          onclick={handleLoadMoreMessages}
          disabled={isLoadingMessages}
        >
          {isLoadingMessages ? "Loading..." : "Load Older Messages"}
        </button>
      {/if}

      {#if messages.length > 0}
        <div class="messages-container">
          {#each messages as message (message.id)}
            {#if currentUserId}
              <MessageItem {message} {currentUserId} on:unsend={handleUnsend} />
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
          type="file"
          accept="image/*,video/*,.gif"
          bind:this={fileInput}
          style="display: none;"
          onchange={handleFileSelected}
          disabled={isUploading}
        />
        <button class="media-button" aria-label="Add Media" title="Add media" onclick={triggerFileInput} disabled={isUploading}>
            {#if isUploading}
                <span class="loader" aria-label="Uploading"></span>
            {:else}
                <svg viewBox="0 0 24 24" aria-hidden="true"><g><path d="M19.75 2H4.25C3.007 2 2 3.007 2 4.25v15.5C2 20.993 3.007 22 4.25 22h15.5c1.243 0 2.25-1.007 2.25-2.25V4.25C22 3.007 20.993 2 19.75 2zM4.25 3.5h15.5c.414 0 .75.336.75.75v10.67l-3.804-3.804c-.39-.39-1.024-.39-1.414 0L12 14.172l-3.11-3.11c-.39-.39-1.023-.39-1.413 0L4.25 14.282V4.25c0-.414.336-.75.75-.75zm-.75 12.518l3.61-3.61L10.5 15.8l3.89-3.89 4.36 4.36H4.25c-.414 0-.75-.336-.75-.75v-1.4zM17 8.5c-.828 0-1.5-.672-1.5-1.5s.672-1.5 1.5-1.5 1.5.672 1.5 1.5-.672 1.5-1.5 1.5z"></path></g></svg>
            {/if}
        </button>
      <input
        type="text"
        class="message-input"
        bind:value={newMessageContent}
        placeholder={isUploading ? "Uploading media..." : "Start a new message"}
        onkeypress={(e) => e.key === "Enter" && !isUploading && handleSendMessage()}
        disabled={isUploading}
      />
      <button 
        class="send-button"
        title="Send"
        aria-label="Send"
        onclick={handleSendMessage} 
        disabled={!newMessageContent.trim() || wsStatus !== 'connected' || isUploading}>
          <svg viewBox="0 0 24 24" aria-hidden="true"><g><path d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z"></path></g></svg>
      </button>
    </div>
  {/if}
</div>

<AddParticipantModal bind:show={showAddModal} chatId={chatId || ''} close={() => (showAddModal = false)} />

<RemoveParticipantModal
    bind:show={showRemoveModal}
    chatId={chatId || ''}
    close={() => (showRemoveModal = false)}
/>

<style>
  .chat-window {
    display: flex;
    flex-direction: column;
    height: 100%;
    border-right: 0.5px solid #ccc;
    overflow: hidden;
    background-color: #fff;
    background-color: var(--bg-color);
  }

  .chat-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 10px 15px;
    border-bottom: 1px solid #eee;
    background-color: #f8f8f8;
    padding: 12px 16px;
    background-color: var(--bg-color);
    border-bottom: 1px solid var(--gray-color);
    position: sticky;
    top: 0;
    z-index: 1;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  
  .chat-header h3 {
    margin: 0;
    font-size: 1.1em;
    margin-right: auto;
  }
  
  .chat-header-info {
      display: flex;
      align-items: center;
      gap: 12px;
      flex-grow: 1;
      overflow: hidden;
  }

  .chat-avatar-header {
      width: 32px;
      height: 32px;
      border-radius: 50%;
      overflow: hidden;
      flex-shrink: 0;
  }
  .chat-avatar-header img {
      width: 100%;
      height: 100%;
      object-fit: cover;
  }

  .chat-header-text {
      overflow: hidden;
  }
  
  .chat-title {
    margin: 0;
    font-size: 1.1rem; /* 17px */
    font-weight: bold;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .info-button {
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
      flex-shrink: 0;
  }
  .info-button:hover {
      background-color: var(--light-gray-muted-color);
  }
  .info-button svg {
      width: 20px;
      height: 20px;
      fill: currentColor;
  }

  .message-list {
    flex-grow: 1;
    overflow-y: auto;
    padding: 15px;
    display: flex;
    flex-direction: column;
    background-color: #f9f9f9;
    min-height: 300px;
    padding: 16px;
    background-color: var(--bg-color);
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
    padding: 8px 16px;
    border-top: 1px solid var(--gray-color);
    background-color: var(--bg-color);
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .message-input-area input {
    flex-grow: 1;
    padding: 8px 10px;
    border: 1px solid #ccc;
    border-radius: 5px;
    margin-right: 10px;
  }

  .message-input {
    flex-grow: 1;
    padding: 10px 15px;
    border: 1px solid var(--gray-color);
    background-color: transparent;
    color: var(--text-color);
    font-size: 15px;
    outline: none;
    resize: none;
    min-height: 20px;
    max-height: 100px; 
    line-height: 1.4;
  }
  .message-input:focus {
      border-color: var(--secondary-color);
      background-color: var(--bg-color);
  }

  .media-button,
  .send-button {
      background: none;
      border: none;
      padding: 8px;
      cursor: pointer;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      color: var(--secondary-color);
      flex-shrink: 0;
  }
  .media-button:hover,
  .send-button:hover {
      background-color: var(--light-gray-muted-color);
  }
  .media-button svg,
  .send-button svg {
      width: 20px;
      height: 20px;
      fill: currentColor;
  }

  .send-button:disabled {
      opacity: 0.5;
      cursor: not-allowed;
      background-color: transparent;
  }

  .message-input-area button {
    padding: 8px 15px;
    border: none;
    background-color: rgb(29 161 242);
    color: white;
    border-radius: 10px;
    cursor: pointer;
  }

  .message-input-area button:disabled {
    background-color: #aaa;
    cursor: not-allowed;
  }

  .header-actions {
    position: relative; 
  }

  .participant-options {
    position: absolute;
    top: 100%;
    right: 0;
    background-color: var(--primary-color);
    border: 1px solid var(--gray-color);
    border-radius: var(--rounded-border-radius);
    box-shadow: 0 2px 5px rgba(0, 0, 0, 0.1);
    z-index: 10;
    display: flex;
    flex-direction: column;
    padding: 0.5rem;
    gap: 0.5rem;
    min-width: 150px;
  }

  .participant-options button {
    background-color: var(--secondary-color);
    color: var(--primary-color);
    border: none;
    padding: 0.5rem;
    border-radius: var(--rounded-border-radius);
    cursor: pointer;
    text-align: left;
    transition: background-color var(--fast-transition-speed);
  }

  .participant-options button:hover {
    opacity: 0.9;
  }

  /* Basic CSS Loader */
  .loader {
    border: 3px solid var(--light-gray-color); /* Light grey */
    border-top: 3px solid var(--secondary-color); /* Blue */
    border-radius: 50%;
    width: 16px; /* Smaller size */
    height: 16px;
    animation: spin 1s linear infinite;
    display: inline-block; /* Make it inline */
  }

  @keyframes spin {
    0% { transform: rotate(0deg); }
    100% { transform: rotate(360deg); }
  }

  .media-button:disabled {
      opacity: 0.7;
      cursor: not-allowed;
      background-color: transparent; /* Keep background transparent */
  }
  .media-button:disabled:hover {
      background-color: transparent; /* Prevent hover effect when disabled */
  }
</style>

