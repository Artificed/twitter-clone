<script lang="ts">
    import type { UserSummaryDto } from "$lib/api/dtos/user/response/summary";
    import userService from "$lib/api/services/user-service";
  import { toastStore } from "$lib/stores/toastStore";
  import { createEventDispatcher } from "svelte";

  let { blockedUsers = [], isLoading = false } = $props<{
    blockedUsers: UserSummaryDto[];
    isLoading: boolean;
  }>();

  const dispatch = createEventDispatcher<{ userunblocked: string }>();

  async function handleUnblockUser(userId: string) {
    try {
      const response = await userService.toggleBlock({ target_user_id: userId });
      if (response.statusCode >= 200 && response.statusCode < 300) {
        toastStore.show("Success", "User unblocked", "success");
        dispatch("userunblocked", userId);
      } else {
        const errorMsg = response.error || "Failed to unblock user.";
        toastStore.show("Error", errorMsg, "error");
      }
    } catch (e: unknown) {
      const errorMsg = e instanceof Error ? e.message : "An unexpected error occurred while unblocking.";
      toastStore.show("Error", errorMsg, "error");
    }
  }
</script>

<div class="tab-content">
  <h2>Blocked Accounts</h2>
  <p class="section-description">
    Manage the accounts you've blocked. Blocked users cannot see your posts, follow you, or send you messages.
  </p>
  
  {#if isLoading}
    <div class="loading-indicator">
      <p>Loading blocked accounts...</p>
    </div>
  {:else if blockedUsers.length === 0}
    <div class="empty-state">
      <p>You haven't blocked any accounts yet.</p>
    </div>
  {:else}
    <div class="blocked-users-list">
      {#each blockedUsers as user, index(user)}
        <div class="blocked-user-item">
          <div class="user-info">
            <img src={user.profile_image_url || "https://via.placeholder.com/40"} alt={user.username} class="user-avatar" />
            <div class="user-details">
              <span class="user-name">{user.name}</span>
              <span class="user-handle">@{user.username}</span>
            </div>
          </div>
          <button class="unblock-button" onclick={() => handleUnblockUser(user.user_id)}>
            Unblock
          </button>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .tab-content h2 {
    font-size: 1.4rem;
    font-weight: bold;
    margin-bottom: 8px;
  }
  
  .section-description {
    color: var(--dark-gray-color);
    margin-bottom: 24px;
  }
  
  /* Blocked Users List */
  .blocked-users-list {
    margin-top: 16px;
  }
  
  .blocked-user-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px solid var(--light-gray-color);
  }
  
  .user-info {
    display: flex;
    align-items: center;
  }
  
  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
    margin-right: 12px;
  }
  
  .user-details {
    display: flex;
    flex-direction: column;
  }
  
  .user-name {
    font-weight: bold;
  }
  
  .user-handle {
    color: var(--dark-gray-color);
    font-size: 0.9rem;
  }
  
  .unblock-button {
    padding: 8px 16px;
    background-color: transparent;
    color: var(--text-color);
    border: 1px solid var(--gray-color);
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: background-color var(--fast-transition-speed);
  }
  
  .unblock-button:hover {
    background-color: var(--light-gray-muted-color);
  }
  
  /* Loading and Error States */
  .loading-indicator, .empty-state {
    text-align: center;
    padding: 24px;
    color: var(--text-color);
  }
  
  @media (max-width: 768px) {
    .blocked-user-item {
      flex-direction: column;
      align-items: flex-start;
    }
    
    .unblock-button {
      margin-top: 12px;
      margin-left: 52px; /* Align with the user info text */
    }
  }
</style>