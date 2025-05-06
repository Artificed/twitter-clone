<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { navigate } from "svelte-routing";
  import { websocketActions } from "$lib/stores/websocketStore";
  import type { NotificationWithSender } from "$lib/stores/websocketStore";
  // Import from the new notification store
  import { 
    notifications, 
    isLoadingNotifications, 
    notificationStore 
  } from "$lib/stores/notificationStore";
  import userService from "$lib/api/services/user-service";
  import type { UserSettingsDto } from "$lib/api/dtos/user/response/settings";
  // Removed JwtUtil import as it's not directly needed here anymore

  // State using runes - only for UI state like activeTab
  let activeTab = $state("all");
  // Removed local notifications, isLoading, userSettings, isSettingsLoading state
  // Removed custom notificationsStore function

  // Use derived store for filtered notifications
  let filteredNotifications = $derived($notifications.filter(notif => 
    activeTab === "all" 
      ? notif.type !== "Mention" 
      : notif.type === "Mention"
  ));

  // Removed local store subscription

  // Removed getCurrentUserId function

  // Removed setupWebsocketListener function

  // Removed createMockNotifications function

  // Keep user settings loading if needed for filtering/display logic later
  let userSettings = $state<UserSettingsDto | null>(null);
  let isSettingsLoading = $state(true);

  async function loadUserSettings() {
    try {
      isSettingsLoading = true;
      const response = await userService.getUserSettings();
      if (response.statusCode === 200) {
        userSettings = response.payload.settings;
        console.log("User settings loaded:", userSettings);
        // Potentially filter notifications based on settings here if needed
      } else {
        console.error("Failed to load user settings:", response.error);
      }
    } catch (error) {
      console.error("Error loading user settings:", error);
    } finally {
      isSettingsLoading = false;
    }
  }
  
  // Handle notification click
  function handleNotificationClick(notification: NotificationWithSender) {
    // Mark as read using the store action
    notificationStore.markAsRead(notification.id);
    
    // Navigate based on notification type
    if (notification.type === "Mention") {
      if (notification.sender_id) {
        navigate(`/user/${notification.sender_id}`);
      }
    } else if (notification.thread_id) {
      navigate(`/thread/${notification.thread_id}`);
    } else if (notification.type === "Follow" && notification.sender_id) {
      navigate(`/user/${notification.sender_id}`);
    }
  }
  
  onMount(() => {
    console.log("NotificationsPage component mounted");
    // Load settings
    loadUserSettings();
    
    // Request notifications from the server via websocket store
    // Ensure websocket is connected before calling this (websocketStore handles this)
    // Use a small delay to allow potential websocket connection setup
    setTimeout(() => {
        console.log("Requesting notifications via websocketActions");
        websocketActions.requestNotifications();
    }, 500); 

    // No need for mock data or manual loading state setting here
  });
  
  onDestroy(() => {
    console.log("NotificationsPage component destroyed");
    // No specific cleanup needed for the store subscription (Svelte handles it)
    // Removed window handler cleanup
  });
</script>

<div class="notifications-container">
  <header class="notifications-header">
    <h1>Notifications</h1>
  </header>
  
  <div class="tab-container">
    <button 
      type="button"
      class="tab-button {activeTab === 'all' ? 'active' : ''}" 
      on:click={() => activeTab = 'all'}
    >
      All
    </button>
    <button 
      type="button"
      class="tab-button {activeTab === 'mentions' ? 'active' : ''}" 
      on:click={() => activeTab = 'mentions'}
    >
      Mentions
    </button>
  </div>

  <div class="notifications-content">
    {#if $isLoadingNotifications} <!-- Use derived store value -->
      <div class="loading-container">
        <div class="loading-spinner"></div>
        <p>Loading notifications...</p>
      </div>
    {:else if filteredNotifications.length === 0}
      <div class="empty-state">
        <!-- ... empty state SVG and text ... -->
        <p>No {activeTab === 'all' ? 'activity' : 'mentions'} notifications yet</p>
        {#if activeTab === 'all'}
          <p class="empty-state-subtext">When someone likes, reposts, or follows you, it'll show up here</p>
        {:else}
          <p class="empty-state-subtext">When someone mentions you, it'll show up here</p>
        {/if}
      </div>
    {:else}
      <ul class="notifications-list">
        {#each filteredNotifications as notification (notification.id)}
          <!-- svelte-ignore a11y_click_events_have_key_events -->
          <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
          <li 
            class="notification-item {notification.is_read ? 'read' : 'unread'}" 
            on:click={() => handleNotificationClick(notification)}
          >
            <!-- ... notification item structure ... -->
             <div class="notification-avatar">
              <img 
                src={notification.sender?.profile_image_url || 'https://via.placeholder.com/40'} 
                alt={notification.sender?.name || 'User'} 
              />
              <div class="notification-icon {notification.type.toLowerCase()}">
                {#if notification.type === 'Like'}
                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
                  </svg>
                {:else if notification.type === 'Repost'}
                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M23.77 15.67c-.292-.293-.767-.293-1.06 0l-2.22 2.22V7.65c0-2.068-1.683-3.75-3.75-3.75h-5.85c-.414 0-.75.336-.75.75s.336.75.75.75h5.85c1.24 0 2.25 1.01 2.25 2.25v10.24l-2.22-2.22c-.293-.293-.768-.293-1.06 0s-.294.768 0 1.06l3.5 3.5c.145.147.337.22.53.22s.383-.072.53-.22l3.5-3.5c.294-.292.294-.767 0-1.06zm-10.66 3.28H7.26c-1.24 0-2.25-1.01-2.25-2.25V6.46l2.22 2.22c.148.147.34.22.532.22s.384-.073.53-.22c.293-.293.293-.768 0-1.06l-3.5-3.5c-.293-.294-.768-.294-1.06 0l-3.5 3.5c-.294.292-.294.767 0 1.06s.767.293 1.06 0l2.22-2.22V16.7c0 2.068 1.683 3.75 3.75 3.75h5.85c.414 0 .75-.336.75-.75s-.337-.75-.75-.75z"/>
                  </svg>
                {:else if notification.type === 'Follow'}
                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M12 11.816c1.355 0 2.872-.15 3.84-1.256.814-.93 1.078-2.368.806-4.392-.38-2.825-2.117-4.512-4.646-4.512S7.734 3.343 7.354 6.17c-.272 2.022-.008 3.46.806 4.39.968 1.107 2.485 1.256 3.84 1.256zM8.84 6.368c.162-1.2.787-3.212 3.16-3.212s2.998 2.013 3.16 3.212c.207 1.55.057 2.627-.45 3.205-.455.52-1.266.743-2.71.743s-2.255-.223-2.71-.743c-.507-.578-.657-1.656-.45-3.205zm11.44 12.868c-.877-3.526-4.282-5.99-8.28-5.99s-7.403 2.464-8.28 5.99c-.172.692-.028 1.4.395 1.94.408.52 1.04.82 1.733.82h12.304c.693 0 1.325-.3 1.733-.82.424-.54.567-1.247.394-1.94zm-1.576 1.016c-.126.16-.316.246-.552.246H5.848c-.235 0-.426-.085-.552-.246-.137-.174-.18-.412-.12-.654.71-2.855 3.517-4.85 6.824-4.85s6.114 1.994 6.824 4.85c.06.242.017.48-.12.654z"/>
                  </svg>
                {:else if notification.type === 'Mention'}
                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M12 2c5.514 0 10 4.486 10 10s-4.486 10-10 10-10-4.486-10-10 4.486-10 10-10zm0-2c-6.627 0-12 5.373-12 12s5.373 12 12 12 12-5.373 12-12-5.373-12-12-12zm0 12.25c-1.516 0-2.75-1.233-2.75-2.75s1.233-2.75 2.75-2.75c1.516 0 2.75 1.233 2.75 2.75s-1.234 2.75-2.75 2.75zm-6 6.875c.516-1.75 3.078-3.125 6-3.125s5.484 1.375 6 3.125c-1.688 1.313-3.75 2.125-6 2.125s-4.313-.813-6-2.125z"/>
                  </svg>
                {:else}
                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M12 2c5.514 0 10 4.486 10 10s-4.486 10-10 10-10-4.486-10-10 4.486-10 10-10zm0-2c-6.627 0-12 5.373-12 12s5.373 12 12 12 12-5.373 12-12-5.373-12-12-12zm-.001 5.75c.69 0 1.251.56 1.251 1.25s-.561 1.25-1.251 1.25-1.249-.56-1.249-1.25.559-1.25 1.249-1.25zm2.001 12.25h-4v-1c.484-.179 1-.201 1-.735v-4.467c0-.534-.516-.618-1-.797v-1h3v6.265c0 .535.517.558 1 .735v.999z"/>
                  </svg>
                {/if}
              </div>
            </div>
            <div class="notification-content">
              <div class="notification-header">
                <span class="notification-sender">{notification.sender?.name || 'Unknown User'}</span>
                {#if notification.sender?.is_verified}
                  <span class="verified-badge">
                    <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24">
                      <path fill="#1DA1F2" d="M22.5 12.5c0-1.58-.875-2.95-2.148-3.6.154-.435.238-.905.238-1.4 0-2.21-1.71-3.998-3.818-3.998-.47 0-.92.084-1.336.25C14.818 2.415 13.51 1.5 12 1.5s-2.816.917-3.437 2.25c-.415-.165-.866-.25-1.336-.25-2.11 0-3.818 1.79-3.818 4 0 .494.083.964.237 1.4-1.272.65-2.147 2.018-2.147 3.6 0 1.495.782 2.798 1.942 3.486-.02.17-.032.34-.032.514 0 2.21 1.708 4 3.818 4 .47 0 .92-.086 1.335-.25.62 1.334 1.926 2.25 3.437 2.25 1.512 0 2.818-.916 3.437-2.25.415.163.865.248 1.336.248 2.11 0 3.818-1.79 3.818-4 0-.174-.012-.344-.033-.513 1.158-.687 1.943-1.99 1.943-3.484zm-6.616-3.334l-4.334 6.5c-.145.217-.382.334-.625.334-.143 0-.288-.04-.416-.126l-.115-.094-2.415-2.415c-.293-.293-.293-.768 0-1.06s.768-.294 1.06 0l1.77 1.767 3.825-5.74c.23-.345.696-.436 1.04-.207.346.23.44.696.21 1.04z"/>
                    </svg>
                  </span>
                {/if}
                <span class="notification-time">{formatTimeAgo(notification.created_at)}</span>
              </div>
              <p class="notification-message">
                <span class="notification-username">@{notification.sender?.username?.replace('@', '') || 'unknown'}</span>
                {notification.message}
              </p>
            </div>
            {#if !notification.is_read}
              <div class="unread-indicator"></div>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</div>

<script context="module">
  // Utility function to format timestamps as relative time (keep this)
  function formatTimeAgo(timestamp: string): string {
    const date = new Date(timestamp);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffSec = Math.floor(diffMs / 1000);
    
    if (diffSec < 60) {
      return `${diffSec}s`;
    }
    
    const diffMin = Math.floor(diffSec / 60);
    if (diffMin < 60) {
      return `${diffMin}m`;
    }
    
    const diffHour = Math.floor(diffMin / 60);
    if (diffHour < 24) {
      return `${diffHour}h`;
    }
    
    const diffDay = Math.floor(diffHour / 24);
    if (diffDay < 7) {
      return `${diffDay}d`;
    }
    
    const diffWeek = Math.floor(diffDay / 7);
    if (diffWeek < 4) {
      return `${diffWeek}w`;
    }
    
    const diffMonth = Math.floor(diffDay / 30);
    if (diffMonth < 12) {
      return `${diffMonth}mo`;
    }
    
    const diffYear = Math.floor(diffDay / 365);
    return `${diffYear}y`;
  }
</script>

<style>
  .notifications-container {
    height: 100%;
    display: flex;
    flex-direction: column;
    background-color: var(--bg-color);
    color: var(--text-color);
  }

  .notifications-header {
    padding: 1rem;
    border-bottom: 1px solid var(--gray-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-color);
    z-index: 2;
  }

  .notifications-header h1 {
    font-size: 1.5rem;
    font-weight: 800;
    margin: 0;
  }

  .tab-container {
    display: flex;
    border-bottom: 1px solid var(--gray-color);
    background-color: var (--bg-color);
    position: sticky;
    top: 60px; /* Adjust based on header height */
    z-index: 1;
  }

  .tab-button {
    flex: 1;
    background: none;
    border: none;
    padding: 1rem 0;
    font-size: 15px;
    font-weight: 500;
    color: var(--dark-gray-color);
    cursor: pointer;
    position: relative;
    transition: color 0.2s;
  }

  .tab-button:hover {
    background-color: var(--hover-overlay-color);
  }

  .tab-button.active {
    color: var(--text-color);
    font-weight: 700;
  }

  .tab-button.active::after {
    content: "";
    position: absolute;
    bottom: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 56px;
    height: 4px;
    background-color: var(--primary-accent-color);
    border-radius: 9999px;
  }

  .notifications-content {
    flex: 1;
    overflow-y: auto;
  }

  .loading-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 2rem;
    color: var(--dark-gray-color);
  }

  .loading-spinner {
    width: 30px;
    height: 30px;
    border: 3px solid var(--light-gray-color);
    border-top: 3px solid var(--primary-accent-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 1rem;
  }

  @keyframes spin {
    0% { transform: rotate(0deg); }
    100% { transform: rotate(360deg); }
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 3rem 1rem;
    text-align: center;
    color: var(--dark-gray-color);
  }

  .empty-state svg {
    margin-bottom: 1rem;
    color: var(--dark-gray-color);
  }

  .empty-state p {
    font-size: 1.1rem;
    font-weight: 700;
    margin: 0 0 0.5rem;
  }

  .empty-state-subtext {
    font-size: 0.9rem;
    font-weight: normal;
    max-width: 300px;
  }

  .notifications-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .notification-item {
    display: flex;
    padding: 1rem;
    border-bottom: 1px solid var(--gray-color);
    cursor: pointer;
    position: relative;
    transition: background-color 0.2s;
  }

  .notification-item:hover {
    background-color: var(--hover-overlay-color);
  }

  .notification-item.unread {
    /* Optional: different background for unread items */
    /* background-color: var(--light-gray-muted-color); */
  }

  .notification-avatar {
    width: 48px;
    height: 48px;
    margin-right: 12px;
    position: relative;
    flex-shrink: 0;
  }

  .notification-avatar img {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
  }

  .notification-icon {
    position: absolute;
    bottom: -4px;
    right: -4px;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    border: 2px solid var(--bg-color); /* Add border to separate from avatar */
  }

  .notification-icon.like {
    background-color: #E0245E;
  }

  .notification-icon.repost {
    background-color: #17BF63;
  }

  .notification-icon.follow {
    background-color: #1DA1F2;
  }

  .notification-icon.mention {
    background-color: #794BC4;
  }

  .notification-content {
    flex: 1;
    min-width: 0;
  }

  .notification-header {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    margin-bottom: 0.25rem;
  }

  .notification-sender {
    font-weight: 700;
    margin-right: 0.25rem;
  }

  .verified-badge {
    display: inline-flex;
    margin-right: 0.25rem;
    align-items: center;
  }

  .notification-time {
    color: var(--dark-gray-color);
    font-size: 0.85rem;
    margin-left: auto; /* Push time to the right */
    padding-left: 0.5rem; /* Add some space */
  }

  .notification-message {
    margin: 0;
    word-break: break-word;
    line-height: 1.3;
    color: var(--text-color); /* Ensure message text is visible */
  }

  .notification-username {
    color: var(--dark-gray-color);
    margin-right: 0.25rem;
  }

  .unread-indicator {
    position: absolute;
    top: 1rem; /* Align with top padding */
    right: 1rem;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background-color: var(--primary-accent-color);
  }

  @media (max-width: 600px) {
    .notifications-container {
      border: none;
    }
    
    .notification-item {
      padding: 0.75rem;
    }
    
    .notification-avatar {
      width: 40px;
      height: 40px;
    }
    
    .notification-header {
      /* Keep as row for better alignment on mobile */
    }
    
    .notification-time {
      font-size: 0.8rem;
    }

    .unread-indicator {
        top: 0.75rem;
        right: 0.75rem;
    }
  }
</style>