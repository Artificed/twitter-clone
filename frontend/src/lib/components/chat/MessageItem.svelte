<script lang="ts">
  import type { Message } from '$lib/models/chatModels';
  import { formatMessageTime } from '$lib/models/chatModels';
  import { chatStore } from '../../stores/chatStore';
  import { onDestroy } from 'svelte';
  import { derived } from 'svelte/store';
  import { createEventDispatcher } from 'svelte';

  export let message: Message;
  export let currentUserId: string;

  const senderStore = derived(chatStore, ($chatStore) => {
    const chat = $chatStore.chats[message.chat_id];
    return chat?.participants?.[message.sender_id];
  });

  let sender = undefined;
  let isOwnMessage = false;
  let formattedTime = '';
  
  const unsubscribe = senderStore.subscribe((value) => {
    sender = value;
  });

  const dispatch = createEventDispatcher();

  let showActions = false;
  let canUnsend = false;

  $: {
    isOwnMessage = message.sender_id === currentUserId;
    formattedTime = formatMessageTime(message.created_at);
    const now = new Date().getTime();
    const messageTime = new Date(message.created_at).getTime();
    canUnsend = (now - messageTime) < 60000 && !message.deleted_at && !message.unsent_at;
  }

  function handleMouseEnter() {
      showActions = true;
  }

  function handleMouseLeave() {
      showActions = false;
  }

  function triggerUnsend() {
      if (canUnsend) {
          dispatch('unsend', { messageId: message.id });
      }
  }

  onDestroy(unsubscribe);
</script>
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div 
    class="message-item-wrapper" 
    class:own-message={isOwnMessage}
    on:mouseenter={handleMouseEnter}
    on:mouseleave={handleMouseLeave}
>
    {#if !isOwnMessage && sender}
        <div class="avatar-container">
            <img 
                src={sender.profileImageUrl || '/default-avatar.png'} 
                alt={sender.name || 'User'} 
                class="avatar"
            />
        </div>
    {/if}
    <div class="message-content-wrapper">
        {#if !isOwnMessage && sender}
            <div class="sender-name">{sender.name || sender.username || 'Unknown User'}</div>
        {/if}
        <div class="message-bubble" class:deleted={message.deleted_at || message.unsent_at}>
            {#if message.content && !message.deleted_at && !message.unsent_at}
            <p class="message-content">{message.content}</p>
            {:else if message.deleted_at || message.unsent_at}
            <p class="message-content deleted"><i>Message unsent</i></p>
            {:else}
            <p class="message-content empty"><i>Empty message</i></p>
            {/if}
            <span class="timestamp">{formattedTime}</span>
        </div>
    </div>
    {#if showActions && !message.deleted_at && !message.unsent_at}
        <div class="message-actions">
            {#if canUnsend && isOwnMessage}
                <button class="action-button unsend-button"    aria-label="Unsend" on:click={triggerUnsend}>
                    <svg viewBox="0 0 24 24" aria-hidden="true"><g><path d="M13.5 6.5V3H6v18h12V9.5h-4.5zm-1 13H8v-2h4.5v2zm0-4H8v-2h4.5v2zm0-4H8V9.5h4.5v2zm6-1.5V18l-4-4 4-4v2.5h5V14h-5z"></path></g></svg>
                </button>
            {/if}
            <button class="action-button more-button" aria-label="More" title="More">
                <svg viewBox="0 0 24 24" aria-hidden="true"><g><path d="M3 12c0-1.1.9-2 2-2s2 .9 2 2-.9 2-2 2-2-.9-2-2zm9 2c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2zm7 0c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2z"></path></g></svg>
            </button>
        </div>
    {/if}
</div>

<style>
  .message-item-wrapper {
    display: flex;
    margin-bottom: 4px; /* Reduced margin */
    padding: 2px 0; /* Add padding for hover actions */
    position: relative;
    align-items: flex-end; /* Align avatar and bubble bottom */
    gap: 8px;
  }

  .message-item-wrapper.own-message {
    justify-content: flex-end;
  }

  .avatar-container {
      width: 28px; /* Smaller avatar */
      height: 28px;
      border-radius: 50%;
      overflow: hidden;
      flex-shrink: 0;
      align-self: flex-end; /* Align to bottom */
  }
  .avatar-container img {
      width: 100%;
      height: 100%;
      object-fit: cover;
  }

  .message-content-wrapper {
      display: flex;
      flex-direction: column;
      max-width: 75%; /* Max width for bubble */
  }
  .message-item-wrapper.own-message .message-content-wrapper {
      align-items: flex-end;
  }

  .sender-name {
    font-size: 0.8rem; /* 13px */
    color: var(--dark-gray-color);
    margin-bottom: 2px;
    margin-left: 10px; /* Indent name slightly */
  }

  .message-bubble {
    background-color: var(--light-gray-color); /* Lighter gray for received */
    color: var(--text-color);
    border-radius: 18px; /* More rounded */
    padding: 8px 12px;
    word-wrap: break-word;
    position: relative;
    min-width: 40px; /* Ensure timestamp fits */
    line-height: 1.4;
  }

  .message-item-wrapper.own-message .message-bubble {
    background-color: rgb(29 161 242); 
  }

  .message-content {
    margin: 0;
    /* Removed margin-bottom, handled by bubble padding */
    white-space: pre-wrap;
    font-size: 15px;
  }
  
  .message-content.deleted,
  .message-content.empty {
    color: var(--dark-gray-color);
    font-style: italic;
    font-size: 14px;
  }
  
  .message-item-wrapper.own-message .message-content.deleted,
  .message-item-wrapper.own-message .message-content.empty {
    color: rgba(var(--primary-color-rgb), 0.7);
  }

  .timestamp {
    font-size: 0.7rem; /* 11px */
    color: var(--dark-gray-color);
    /* Positioned via bubble padding and text alignment */
    display: block; /* Make it block to allow text-align */
    text-align: right;
    margin-top: 4px;
    user-select: none; /* Prevent selecting timestamp */
  }

  .message-item-wrapper.own-message .timestamp {
    color: rgba(var(--primary-color-rgb), 0.7);
  }

  .message-actions {
      position: absolute;
      top: 50%;
      transform: translateY(-50%);
      display: flex;
      gap: 4px;
      background-color: var(--bg-color);
      border: 1px solid var(--gray-color);
      border-radius: 16px;
      padding: 2px 4px;
      box-shadow: 0 1px 3px rgba(0,0,0,0.1);
      opacity: 0;
      transition: opacity var(--fast-transition-speed);
      z-index: 1;
  }
  .message-item-wrapper:hover .message-actions {
      opacity: 1;
  }

  .message-item-wrapper.own-message .message-actions {
      left: -40px; /* Position to the left for own messages */
  }
  .message-item-wrapper:not(.own-message) .message-actions {
      right: -40px; /* Position to the right for received messages */
  }

  .action-button {
      background: none;
      border: none;
      padding: 4px;
      cursor: pointer;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      color: var(--dark-gray-color);
  }
  .action-button:hover {
      background-color: var(--light-gray-muted-color);
      color: var(--text-color);
  }
  .action-button svg {
      width: 16px;
      height: 16px;
      fill: currentColor;
  }
  .unsend-button:hover {
      color: var(--error-color);
  }

</style>