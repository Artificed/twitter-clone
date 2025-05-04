<script lang="ts">
  import userService from '$lib/api/services/user-service';
  import type { UserSummaryDto } from '$lib/api/dtos/user/response/summary';
  import { websocketActions } from '$lib/stores/websocketStore';
  import { onMount } from 'svelte';
    import { JwtUtil } from '$lib/utils/jwt';

  // Props for the modal
  let { onClose } = $props<{ onClose: () => void }>();

  // State variables
  let allUsers = $state<UserSummaryDto[]>([]);
  let searchTerm = $state('');
  let selectedUsers = $state<UserSummaryDto[]>([]);
  let filteredUsers = $state<UserSummaryDto[]>([]);
  let isSubmitting = $state(false);
  let isLoading = $state(true);
  let error = $state<string | null>(null);

  // Fetch users on mount
  onMount(async () => {
    isLoading = true;
    error = null;
    try {
      const response = await userService.getAllUsers();
      if (!response.error) {
        allUsers = response.payload.users;
        filteredUsers = allUsers;
      } else {
        throw new Error(response.error || 'Failed to fetch users');
      }
    } catch (err: any) {
      console.error('Error fetching users:', err);
      error = err.message || 'Could not load users.';
    } finally {
      isLoading = false;
    }

    const searchInput = document.getElementById('search-participants');
    if (searchInput) {
      searchInput.focus();
    }
  });

  // Refactored search function
  function searchUsers(query: string): UserSummaryDto[] {
    if (!query) return allUsers;

    const lowerQuery = query.toLowerCase();
    return allUsers.filter(user =>
      user.name.toLowerCase().includes(lowerQuery) ||
      user.username.toLowerCase().includes(lowerQuery)
    );
  }

  // Watch for search term changes
  $effect(() => {
    filteredUsers = searchUsers(searchTerm);
  });


  function handleSelectUser(user: UserSummaryDto) {
    if (selectedUsers.some(u => u.user_id === user.user_id)) return;
    selectedUsers = [...selectedUsers, user];
    searchTerm = '';
  }

  function handleRemoveUser(userId: string) {
    selectedUsers = selectedUsers.filter(user => user.user_id !== userId);
  }

  function handleClose() {
    if (onClose) onClose();
  }

  async function handleStartChat() {
    if (selectedUsers.length === 0) return;
    isSubmitting = true;

    try {
      const participantIds = selectedUsers.map(user => user.user_id);
      const selfId = JwtUtil.getUserId(localStorage.getItem("access_token"));

      participantIds.push(selfId);

      let chatName = selectedUsers.length > 2
        ? selectedUsers.map(u => u.name).join(', ')
        : selectedUsers[0].name;
      if (chatName.length > 50) {
        chatName = chatName.substring(0, 30) + '...';
      }

      websocketActions.startChat({
        participant_ids: participantIds,
        is_group: participantIds.length > 2,
        group_name: chatName
      });

      handleClose();

    } catch (error) {
      console.error('Failed to initiate chat creation:', error);
    } finally {
      isSubmitting = false;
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
        New message
      </h2>
      <!-- Changed button logic: Show "Start chat" when users are selected -->
      {#if selectedUsers.length > 0}
        <button class="next-button" type="button" onclick={handleStartChat} disabled={isSubmitting}>
          {isSubmitting ? 'Starting...' : 'Start chat'}
        </button>
      {:else}
        <!-- Placeholder to keep alignment -->
        <div class="placeholder-button"></div>
      {/if}
    </div>

    <!-- Only show user selection view -->
    <div class="modal-content">
      <div class="search-section">
        <div class="selected-users-container">
          {#each selectedUsers as user (user.user_id)}
            <div class="selected-user-chip">
              <img src={user.profile_image_url} alt={user.name} class="chip-avatar" />
              <span class="chip-name">{user.name}</span>
              <button class="remove-user-button" aria-label="remove-user-button" onclick={() => handleRemoveUser(user.user_id)}>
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
              disabled={isLoading}
            />
          </div>
        </div>
      </div>

      <div class="search-results" class:has-selected={selectedUsers.length > 0}>
        {#if isLoading}
          <div class="loading-indicator">Loading users...</div>
        {:else if error}
          <div class="error-message">{error}</div>
        {:else if filteredUsers.length > 0}
          <ul class="user-list">
            {#each filteredUsers as user (user.user_id)}
            <!-- svelte-ignore a11y_no_noninteractive_element_to_interactive_role-->
              <li
                class="user-item"
                class:selected={selectedUsers.some(u => u.user_id === user.user_id)}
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
                </div>
              </li>
            {/each}
          </ul>
        {:else if searchTerm}
          <div class="no-results">No users found matching "{searchTerm}"</div>
        {:else}
           <div class="no-results">No users found.</div>
        {/if}
      </div>

      {#if selectedUsers.length > 1}
        <div class="group-notice">
          This will create a group conversation
        </div>
      {/if}
    </div>
  </div>
</div>

<style>
  /* ... existing styles ... */
  .loading-indicator, .error-message {
    padding: 20px;
    text-align: center;
    color: var(--dark-gray-color);
  }

  .error-message {
    color: var(--error-color);
  }

  /* Removed styles related to compose view like .compose-content, .recipients-bar, .message-compose-area, .message-input */
  /* ... rest of the existing styles ... */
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

  .close-button { /* Removed .back-button */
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

  .close-button:hover { /* Removed .back-button:hover */
    background-color: var(--light-gray-muted-color);
  }

  .close-button svg { /* Removed .back-button svg */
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

  .next-button { /* Renamed from .next-button, but keeping class name for consistency */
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
    width: 76px; /* Match the width of the Start chat button */
    min-width: 76px; /* Ensure it doesn't collapse */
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
    align-items: center;
    padding: 12px 16px;
    cursor: pointer;
    transition: background-color 0.2s;
    border-bottom: 1px solid var(--light-gray-color);
  }

  .user-item:hover {
    background-color: var (--light-gray-muted-color);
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