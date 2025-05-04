<script lang="ts">
  import { mockUsers, searchUsers } from './mockUserData';
  import { websocketActions } from '$lib/stores/websocketStore';
  import { onMount } from 'svelte';
  
  // Props for the modal
  let { onClose } = $props<{ onClose: () => void }>();

  // State variables
  let searchTerm = $state('');
  let selectedUsers = $state<typeof mockUsers[0][]>([]);
  let filteredUsers = $state(mockUsers);
  let isSubmitting = $state(false);
  let initialMessageContent = $state('');
  let showUserList = $state(true);

  // Watch for search term changes
  $effect(() => {
    filteredUsers = searchUsers(searchTerm);
  });

  onMount(() => {
    // Focus the search input when the modal opens
    const searchInput = document.getElementById('search-participants');
    if (searchInput) {
      searchInput.focus();
    }
  });

  function handleSelectUser(user: typeof mockUsers[0]) {
    // Don't add if already selected
    if (selectedUsers.some(u => u.id === user.id)) return;
    
    selectedUsers = [...selectedUsers, user];
    searchTerm = ''; // Clear search after selection
  }

  function handleRemoveUser(userId: string) {
    selectedUsers = selectedUsers.filter(user => user.id !== userId);
  }

  function handleClose() {
    if (onClose) onClose();
  }

  function handleNext() {
    // If no users are selected, don't proceed
    if (selectedUsers.length === 0) return;
    
    // Move to message composition step
    showUserList = false;
    
    // Focus message input
    setTimeout(() => {
      const messageInput = document.getElementById('initial-message');
      if (messageInput) messageInput.focus();
    }, 0);
  }

  async function handleStartChat() {
    if (selectedUsers.length === 0) return;
    isSubmitting = true;

    try {
      // Get participant IDs
      const participantIds = selectedUsers.map(user => user.id);
      
      // Create chat (group if more than one user)
      const isGroup = selectedUsers.length > 1;
      
      // Placeholder for actual API call
    //   const response = await websocketActions.createChat({
    //     participant_ids: participantIds,
    //     is_group: isGroup,
    //     group_name: isGroup ? `Group with ${selectedUsers.map(u => u.name).join(', ')}` : undefined,
    //     initial_message: initialMessageContent,
    //   });
      
      // Close the modal
      handleClose();
      
    } catch (error) {
      console.error('Failed to create chat:', error);
    } finally {
      isSubmitting = false;
    }
  }

  function handleBackToUserSelection() {
    showUserList = true;
  }

  // Direct action on initialization
  function useDirectAction(action: 'user-search' | 'message-compose') {
    if (action === 'message-compose' && selectedUsers.length > 0) {
      showUserList = false;
    }
  }
</script>

<div class="modal-overlay">
  <div class="modal-container">
    <div class="modal-header">
      <button class="close-button" aria-label="close-button" onclick={handleClose}>
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <g><path d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"></path></g>
        </svg>
      </button>
      <h2 class="modal-title">
        {#if showUserList}
          New message
        {:else}
          New message to {selectedUsers.length === 1 ? selectedUsers[0].name : `${selectedUsers.length} people`}
        {/if}
      </h2>
      
      {#if showUserList && selectedUsers.length > 0}
        <button class="next-button" type="button" onclick={handleNext}>
          Next
        </button>
      {:else if !showUserList}
        <button class="next-button" type="button" onclick={handleStartChat} disabled={isSubmitting || !initialMessageContent.trim()}>
          {isSubmitting ? 'Starting...' : 'Start chat'}
        </button>
      {:else}
        <div class="placeholder-button"></div>
      {/if}
    </div>

    {#if showUserList}
      <!-- Step 1: User Selection -->
      <div class="modal-content">
        <div class="search-section">
          <div class="selected-users-container">
            {#each selectedUsers as user (user.id)}
              <div class="selected-user-chip">
                <img src={user.profile_image_url} alt={user.name} class="chip-avatar" />
                <span class="chip-name">{user.name}</span>
                <button class="remove-user-button" aria-label="remove-user-button" onclick={() => handleRemoveUser(user.id)}>
                  <svg viewBox="0 0 24 24" aria-hidden="true">
                    <g><path d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"></path></g>
                  </svg>
                </button>
              </div>
            {/each}
            <div class="search-input-container">
              <input 
                type="text" 
                id="search-participants"
                class="search-input" 
                placeholder={selectedUsers.length > 0 ? "Add more people" : "Search people"} 
                bind:value={searchTerm}
              />
            </div>
          </div>
        </div>

        <div class="search-results" class:has-selected={selectedUsers.length > 0}>
          {#if filteredUsers.length > 0}
            <ul class="user-list">
              {#each filteredUsers as user (user.id)}
              <!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role-->
                <li 
                  class="user-item" 
                  class:selected={selectedUsers.some(u => u.id === user.id)}
                  onclick={() => handleSelectUser(user)}
                  onkeypress={(e) => e.key === 'Enter' && handleSelectUser(user)}
                  tabindex="0"
                  role="button"
                >
                  <div class="user-avatar">
                    <img src={user.profile_image_url} alt={user.name} />
                  </div>
                  <div class="user-info">
                    <div class="user-name">{user.name}</div>
                    <div class="user-handle">@{user.username}</div>
                    {#if user.bio}
                      <div class="user-bio">{user.bio}</div>
                    {/if}
                  </div>
                </li>
              {/each}
            </ul>
          {:else if searchTerm}
            <div class="no-results">No users found matching "{searchTerm}"</div>
          {/if}
        </div>
        
        {#if selectedUsers.length > 1}
          <div class="group-notice">
            This will create a group conversation
          </div>
        {/if}
      </div>
    {:else}
      <!-- Step 2: Message Composition -->
      <div class="modal-content compose-content">
        <div class="recipients-bar">
          <button class="back-button" aria-label="back-button" onclick={handleBackToUserSelection}>
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g><path d="M7.414 13l5.043 5.04-1.414 1.42L3.586 12l7.457-7.46 1.414 1.42L7.414 11H21v2H7.414z"></path></g>
            </svg>
          </button>

          <div class="recipients-info">
            <span class="recipients-label">To: </span>
            <div class="recipients-chips">
              {#each selectedUsers as user, i (user.id)}
                <span class="recipient-chip">
                  {user.name}{i < selectedUsers.length - 1 ? ',' : ''}
                </span>
              {/each}
            </div>
          </div>
        </div>

        <div class="message-compose-area">
          <textarea 
            id="initial-message" 
            class="message-input" 
            placeholder="Start a new message" 
            bind:value={initialMessageContent}
          ></textarea>
        </div>
      </div>
    {/if}
  </div>
</div>

<style>
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.4);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 1000;
  }

  .modal-container {
    background-color: var(--bg-color);
    border-radius: 16px;
    width: 600px;
    max-width: 90vw;
    height: 600px;
    max-height: 90vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    box-shadow: 0 10px 25px rgba(0, 0, 0, 0.1);
    color: var(--text-color);
  }

  .modal-header {
    display: flex;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid var(--gray-color);
  }

  .close-button, .back-button {
    display: flex;
    align-items: center;
    justify-content: center;
    background: none;
    border: none;
    color: var(--text-color);
    cursor: pointer;
    padding: 8px;
    border-radius: 50%;
    width: 36px;
    height: 36px;
  }

  .close-button:hover, .back-button:hover {
    background-color: var(--light-gray-muted-color);
  }

  .close-button svg, .back-button svg {
    width: 20px;
    height: 20px;
    fill: currentColor;
  }

  .modal-title {
    margin: 0 12px;
    font-size: 20px;
    font-weight: bold;
    flex-grow: 1;
  }

  .next-button {
    background-color: var(--secondary-color);
    color: var(--primary-color);
    border: none;
    border-radius: 24px;
    padding: 8px 16px;
    font-weight: bold;
    cursor: pointer;
    font-size: 14px;
  }

  .next-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .placeholder-button {
    width: 76px; /* Match the width of the Next button */
  }

  .modal-content {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .search-section {
    padding: 12px 16px;
    border-bottom: 1px solid var(--gray-color);
  }

  .selected-users-container {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
  }

  .selected-user-chip {
    display: flex;
    align-items: center;
    background-color: var(--light-gray-color);
    padding: 4px 12px 4px 4px;
    border-radius: 16px;
    font-size: 14px;
  }

  .chip-avatar {
    width: 24px;
    height: 24px;
    border-radius: 50%;
    margin-right: 8px;
  }

  .remove-user-button {
    background: none;
    border: none;
    color: var(--text-color);
    cursor: pointer;
    padding: 4px;
    margin-left: 4px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .remove-user-button svg {
    width: 16px;
    height: 16px;
    fill: currentColor;
  }

  .search-input-container {
    flex-grow: 1;
    min-width: 200px;
  }

  .search-input {
    border: none;
    outline: none;
    background: transparent;
    width: 100%;
    padding: 8px 0;
    color: var(--text-color);
    font-size: 16px;
  }

  .search-results {
    flex-grow: 1;
    overflow-y: auto;
    padding: 0;
  }

  .user-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .user-item {
    display: flex;
    padding: 12px 16px;
    cursor: pointer;
    transition: background-color 0.2s;
    border-bottom: 1px solid var(--light-gray-color);
  }

  .user-item:hover {
    background-color: var(--light-gray-muted-color);
  }

  .user-item.selected {
    background-color: var(--light-gray-color);
  }

  .user-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
    flex-shrink: 0;
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-info {
    flex-grow: 1;
  }

  .user-name {
    font-weight: bold;
    font-size: 15px;
  }

  .user-handle {
    color: var(--dark-gray-color);
    font-size: 14px;
    margin-bottom: 4px;
  }

  .user-bio {
    font-size: 14px;
    color: var(--text-color);
    opacity: 0.8;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .no-results {
    padding: 20px;
    text-align: center;
    color: var(--dark-gray-color);
  }

  .group-notice {
    padding: 12px 16px;
    background-color: var(--light-gray-muted-color);
    text-align: center;
    color: var(--text-color);
    font-size: 14px;
    position: sticky;
    bottom: 0;
    border-top: 1px solid var(--gray-color);
  }

  /* Compose message view styles */
  .compose-content {
    display: flex;
    flex-direction: column;
  }

  .recipients-bar {
    display: flex;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid var(--gray-color);
  }

  .recipients-info {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    margin-left: 8px;
  }

  .recipients-label {
    font-weight: bold;
    margin-right: 4px;
  }

  .recipients-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .recipient-chip {
    font-weight: bold;
  }

  .message-compose-area {
    flex-grow: 1;
    padding: 16px;
  }

  .message-input {
    width: 100%;
    height: 150px;
    border: none;
    resize: none;
    outline: none;
    background: transparent;
    color: var(--text-color);
    font-size: 18px;
    font-family: inherit;
  }

  .message-input::placeholder {
    color: var(--dark-gray-color);
  }

  /* Media queries for responsive design */
  @media (max-width: 480px) {
    .modal-container {
      width: 100%;
      height: 100%;
      max-width: 100%;
      max-height: 100%;
      border-radius: 0;
    }
  }
</style>