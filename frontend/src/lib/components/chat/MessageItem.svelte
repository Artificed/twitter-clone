<script lang="ts">
  import type { Message } from "$lib/models/chatModels";
  import { formatMessageTime } from "$lib/models/chatModels";
  import { chatStore } from "../../stores/chatStore";
  import { onDestroy } from "svelte";
  import { derived } from "svelte/store";
  import { createEventDispatcher } from "svelte";

  export let message: Message;
  export let currentUserId: string;

  const senderStore = derived(chatStore, ($chatStore) => {
    const chat = $chatStore.chats[message.chat_id];
    return chat?.participants?.[message.sender_id];
  });

  let sender: any = undefined; // Keep 'any' or use a proper type if defined
  let isOwnMessage = false;
  let formattedTime = "";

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
    // Allow unsending media messages too
    canUnsend =
      now - messageTime < 60000 && !message.unsent_at;
  }

  function handleMouseEnter() {
    showActions = true;
  }

  function handleMouseLeave() {
    showActions = false;
  }

  function triggerUnsend() {
    if (canUnsend) {
      dispatch("unsend", { messageId: message.id });
    }
  }

  onDestroy(unsubscribe);
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  class="message-item-wrapper"
  class:own-message={isOwnMessage}
  onmouseenter={handleMouseEnter}
  onmouseleave={handleMouseLeave}
>
  {#if !isOwnMessage && sender}
    <div class="avatar-container">
      <img
        src={sender.profileImageUrl || "/default-avatar.png"}
        alt={sender.name || "User"}
        class="avatar"
      />
    </div>
  {/if}
  <div class="message-content-wrapper">
    {#if !isOwnMessage && sender}
      <div class="sender-name">
        {sender.name || sender.username || "Unknown User"}
      </div>
    {/if}
    <div
      class="message-bubble"
      class:deleted={message.unsent_at}
      class:has-media={!!message.media && !message.unsent_at}
    >
      {#if message.unsent_at}
        <p class="message-content deleted"><i>Message unsent</i></p>
      {:else if message.media}
        <div class="media-container">
          {#if message.media_type == "Image" || message.media_type == 'GIF'}
            <img src={message.media} alt="Chat media" class="media-image" loading="lazy" />
          {:else if message.media_type === 'Video'}
          <video src={message.media} controls class="media-video">
            <track kind="captions" srclang="en" label="English" />
          </video>
          {:else}
            <p class="media-unsupported"><i>Unsupported media type: {message.media_type}</i></p>
          {/if}
        </div>
        {#if message.content}
          <p class="message-content media-caption">{message.content}</p>
        {/if}
      {:else if message.content}
        <!-- Text Only Message -->
        <p class="message-content">{message.content}</p>
      {:else}
        <!-- Empty Message (Should ideally not happen) -->
        <p class="message-content empty"><i>Empty message</i></p>
      {/if}

      <span class="timestamp">{formattedTime}</span>
    </div>
  </div>
  {#if showActions && !message.unsent_at}
    <div class="message-actions">
      {#if canUnsend && isOwnMessage}
        <button
          class="action-button unsend-button"
          aria-label="Unsend"
          onclick={triggerUnsend}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true"
            ><g
              ><path
                d="M13.5 6.5V3H6v18h12V9.5h-4.5zm-1 13H8v-2h4.5v2zm0-4H8v-2h4.5v2zm0-4H8V9.5h4.5v2zm6-1.5V18l-4-4 4-4v2.5h5V14h-5z"
              ></path></g
            ></svg
          >
        </button>
      {/if}
      <!-- Add other actions like reply, react later -->
    </div>
  {/if}
</div>

<style>
  .message-item-wrapper {
    display: flex;
    margin-bottom: 4px;
    padding: 2px 0;
    position: relative;
    align-items: flex-end;
    gap: 8px;
  }

  .message-item-wrapper.own-message {
    justify-content: flex-end;
  }

  .avatar-container {
    width: 28px;
    height: 28px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
    align-self: flex-end;
  }
  .avatar-container img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .message-content-wrapper {
    display: flex;
    flex-direction: column;
    max-width: 75%;
  }
  .message-item-wrapper.own-message .message-content-wrapper {
    align-items: flex-end;
  }

  .sender-name {
    font-size: 0.8rem;
    color: var(--dark-gray-color);
    margin-bottom: 2px;
    margin-left: 10px;
  }

  .message-bubble {
    background-color: var(--light-gray-color);
    color: var(--text-color);
    border-radius: 18px;
    padding: 0; /* Remove padding for media bubbles */
    word-wrap: break-word;
    position: relative;
    min-width: 40px;
    line-height: 1.4;
    overflow: hidden; /* Ensure media fits */
  }

  .message-bubble:not(.has-media) {
     padding: 8px 12px; /* Restore padding for text-only bubbles */
  }

  .message-item-wrapper.own-message .message-bubble {
    background-color: rgb(29 161 242);
  }

  .message-content {
    margin: 0;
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
    font-size: 0.7rem;
    color: var(--dark-gray-color);
    display: block;
    text-align: right;
    margin-top: 4px;
    user-select: none;
  }

  .message-bubble.has-media .timestamp {
    position: absolute;
    bottom: 4px;
    right: 8px;
    background-color: rgba(0, 0, 0, 0.4);
    color: white;
    padding: 1px 5px;
    border-radius: 8px;
    font-size: 0.65rem;
  }
  .message-bubble.has-media:not(:hover) .timestamp {
     opacity: 0.7; /* Slightly hide timestamp until hover */
  }

  .message-bubble:not(.has-media) .timestamp {
    font-size: 0.7rem;
    color: var(--dark-gray-color);
    display: block;
    text-align: right;
    margin-top: 4px;
    user-select: none;
    padding: 0; /* Reset padding */
    position: static; /* Reset position */
    background-color: transparent; /* Reset background */
    color: inherit; /* Reset color */
    opacity: 1; /* Reset opacity */
  }

  .message-item-wrapper.own-message .timestamp {
    color: rgba(var(--primary-color-rgb), 0.7);
  }

  .message-actions {
    position: absolute;
    top: 50%;
    display: flex;
    gap: 4px;
    background-color: var(--bg-color);
    border: 1px solid var(--gray-color);
    border-radius: 16px;
    padding: 2px 4px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
    opacity: 0;
    transition: opacity var(--fast-transition-speed);
    z-index: 1;
  }
  .message-item-wrapper:hover .message-actions {
    opacity: 1;
  }

  .message-item-wrapper.own-message .message-actions {
    left: -45px; /* Move slightly further left */
    transform: translateY(-50%);
  }
  .message-item-wrapper:not(.own-message) .message-actions {
    right: -45px; /* Move slightly further right */
     transform: translateY(-50%);
  }

  .action-button {
    background: none;
    border: none;
    padding: 6px;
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
  .unsend-button {
    margin-left: 24px;
  }
  .unsend-button:hover {
    color: var(--error-color);
  }

  .media-container {
    max-width: 300px; /* Limit media width */
    max-height: 300px; /* Limit media height */
    display: flex; /* Center media if smaller than container */
    justify-content: center;
    align-items: center;
    overflow: hidden; /* Clip if needed */
    border-radius: 18px; /* Match bubble radius */
    background-color: var(--light-gray-muted-color); /* Placeholder bg */
  }

  .media-image,
  .media-video {
    display: block;
    max-width: 100%;
    max-height: 100%;
    object-fit: cover; /* Cover the container */
    border-radius: 18px; /* Match bubble radius */
  }

  .media-unsupported {
    padding: 8px 12px;
    font-style: italic;
    color: var(--dark-gray-color);
    font-size: 14px;
  }

  .message-content.media-caption {
    padding: 4px 12px 8px 12px; /* Add padding for caption */
    margin: 0;
    white-space: pre-wrap;
    font-size: 15px;
  }
</style>

