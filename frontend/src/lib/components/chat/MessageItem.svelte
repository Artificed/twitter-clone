<script lang="ts">
  import type { Message } from '$lib/models/chatModels';
  import { formatMessageTime } from '$lib/models/chatModels';
  import { chatStore } from '../../stores/chatStore';
  import { onDestroy } from 'svelte';
  import { derived } from 'svelte/store';

  export let message: Message;
  export let currentUserId: string;

  // Derive sender info from the chatStore using message's chatId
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

  $: {
    // Update reactive variables when message changes
    isOwnMessage = message.sender_id === currentUserId;
    formattedTime = formatMessageTime(message.created_at);
  }

  onDestroy(unsubscribe);
</script>

<div class="message-item" class:own-message={isOwnMessage}>
  {#if !isOwnMessage && sender}
    <div class="sender-info">
      <img 
        src={sender.profileImageUrl || '/default-avatar.png'} 
        alt={sender.name || 'User'} 
        class="avatar"
      />
      <span class="sender-name">{sender.name || sender.username || 'Unknown User'}</span>
    </div>
  {/if}
  
  <div class="message-bubble">
    {#if message.content && !message.deleted_at && !message.unsent_at}
      <p class="message-content">{message.content}</p>
    {:else if message.deleted_at || message.unsent_at}
      <p class="message-content deleted"><i>Message was unsent</i></p>
    {:else}
      <p class="message-content empty"><i>Empty message</i></p>
    {/if}
    <span class="timestamp">{formattedTime}</span>
  </div>
</div>

<style>
  .message-item {
    display: flex;
    flex-direction: column;
    margin-bottom: 10px;
    max-width: 70%;
    align-self: flex-start;
  }

  .message-item.own-message {
    align-self: flex-end;
  }

  .sender-info {
    display: flex;
    align-items: center;
    margin-bottom: 4px;
    font-size: 0.8em;
    color: #555;
  }

  .avatar {
    width: 24px;
    height: 24px;
    border-radius: 50%;
    margin-right: 5px;
  }

  .sender-name {
    font-weight: bold;
  }

  .message-bubble {
    background-color: #e0e0e0;
    border-radius: 15px;
    padding: 8px 12px;
    word-wrap: break-word;
    position: relative;
  }

  .message-item.own-message .message-bubble {
    background-color: #007bff;
    color: white;
  }

  .message-content {
    margin: 0;
    margin-bottom: 15px;
    white-space: pre-wrap;
  }
  
  .message-content.deleted {
    color: #888;
    font-style: italic;
  }
  
  .message-content.empty {
    color: #888;
    font-style: italic;
  }
  
  .message-item.own-message .message-content.deleted,
  .message-item.own-message .message-content.empty {
    color: #eee;
  }

  .timestamp {
    font-size: 0.7em;
    color: #777;
    position: absolute;
    bottom: 4px;
    right: 10px;
  }

  .message-item.own-message .timestamp {
    color: #eee;
  }
</style>