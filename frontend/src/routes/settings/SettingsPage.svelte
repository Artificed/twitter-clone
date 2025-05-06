<script lang="ts">
  import { onMount } from "svelte";
  import userService from "$lib/api/services/user-service";
  import type { UserSettingsDto } from "$lib/api/dtos/user/response/settings";
  import { toastStore } from "$lib/stores/toastStore";
  import authService from "$lib/api/services/auth-service";
    import SecurityTab from "$lib/components/settings/SecurityTab.svelte";
    import DisplayTab from "$lib/components/settings/DisplayTab.svelte";
    import AccountTab from "$lib/components/settings/AccountTab.svelte";
    import BlockedTab from "$lib/components/settings/BlockedTab.svelte";
    import NotificationsTab from "$lib/components/settings/NotificationsTab.svelte";
    import type { UserSummaryDto } from "$lib/api/dtos/user/response/summary";
  
  // Define the active tab state
  let activeTab = $state<"security" | "display" | "account" | "blocked" | "notifications">("security");
  
  // Settings state
  let settings = $state<UserSettingsDto | null>(null);
  let isLoading = $state(true);
  let error = $state<string | null>(null);
  
  // Blocked accounts
  let blockedUsers = $state<UserSummaryDto[]>([]);
  let isLoadingBlockedUsers = $state(false);
  
  // Initialize settings on mount
  onMount(async () => {
    const status = await authService.checkAuthStatus();
    if (!status.isAuthenticated) {
      authService.logout();
      return;
    }
    
    await loadSettings();
  });
  
  async function loadSettings() {
    isLoading = true;
    error = null;
    
    try {
      const response = await userService.getUserSettings();
      console.log(response)
      
      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        settings = response.payload.settings;
      } else {
        error = response.error || "Failed to load settings.";
        toastStore.show("Error", error, "error");
      }
    } catch (e: unknown) {
      error = e instanceof Error ? e.message : "An unexpected error occurred.";
      toastStore.show("Error", error, "error");
    } finally {
      isLoading = false;
    }
  }
  
  async function loadBlockedUsers() {
    isLoadingBlockedUsers = true;
    
    try {
      const response = await userService.getBlockedUserSummaries();
      if (response.statusCode === 200) {
        blockedUsers = response.payload.blocked_users; 
        console.log(blockedUsers)
      }
    } catch (e: unknown) {
      const errorMsg = e instanceof Error ? e.message : "Failed to load blocked users.";
      toastStore.show("Error", errorMsg, "error");
    } finally {
      isLoadingBlockedUsers = false;
    }
  }
  
  function setActiveTab(tab: "security" | "display" | "account" | "blocked" | "notifications") {
    activeTab = tab;
    
    if (tab === "blocked" && blockedUsers.length === 0) {
      loadBlockedUsers();
    }
  }
</script>

<div class="settings-container">
  <div class="settings-header">
    <h1>Settings</h1>
  </div>
  
  <div class="settings-tabs">
    <button 
      class="tab-button" 
      class:active={activeTab === "security"} 
      onclick={() => setActiveTab("security")}
    >
      Security
    </button>
    <button 
      class="tab-button" 
      class:active={activeTab === "display"} 
      onclick={() => setActiveTab("display")}
    >
      Display
    </button>
    <button 
      class="tab-button" 
      class:active={activeTab === "account"} 
      onclick={() => setActiveTab("account")}
    >
      Your Account
    </button>
    <button 
      class="tab-button" 
      class:active={activeTab === "blocked"} 
      onclick={() => setActiveTab("blocked")}
    >
      Blocked Accounts
    </button>
    <button 
      class="tab-button" 
      class:active={activeTab === "notifications"} 
      onclick={() => setActiveTab("notifications")}
    >
      Notification Preferences
    </button>
  </div>
  
  <div class="settings-content">
    {#if isLoading}
      <div class="loading-indicator">
        <p>Loading settings...</p>
      </div>
    {:else if error}
      <div class="error-message">
        <p>{error}</p>
        <button class="retry-button" onclick={loadSettings}>Retry</button>
      </div>
    {:else if settings}
      {#if activeTab === "security"}
        <SecurityTab settings={settings} />
      {:else if activeTab === "display"}
        <DisplayTab settings={settings} />
      {:else if activeTab === "account"}
        <AccountTab settings={settings} />
      {:else if activeTab === "blocked"}
        <BlockedTab 
          blockedUsers={blockedUsers} 
          isLoading={isLoadingBlockedUsers} 
          on:userunblocked={(event) => {
            const unblockedUserId = event.detail;
            blockedUsers = blockedUsers.filter(user => user.user_id !== unblockedUserId);
          }}
        />
      {:else if activeTab === "notifications"}
        <NotificationsTab settings={settings} />
      {/if}
    {/if}
  </div>
</div>

<style>
  .settings-container {
    max-width: 1000px;
    width: 100%;
    margin: 0 auto;
    background-color: var(--bg-color);
    color: var(--text-color);
    border-left: 1px solid var(--gray-color);
    border-right: 1px solid var(--gray-color);
    min-height: 100vh;
    display: flex;
    flex-direction: column;
    padding-bottom: 50px;
  }
  
  .settings-header {
    border-bottom: 1px solid var(--gray-color);
    padding: 16px;
  }
  
  .settings-header h1 {
    font-size: 1.5rem;
    font-weight: bold;
    margin: 0;
  }
  
  .settings-tabs {
    display: flex;
    overflow-x: auto;
    border-bottom: 1px solid var(--gray-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-color);
    z-index: 10;
  }
  
  .tab-button {
    padding: 16px;
    background: none;
    border: none;
    color: var(--dark-gray-color);
    font-weight: bold;
    cursor: pointer;
    position: relative;
    transition: color var(--fast-transition-speed);
    white-space: nowrap;
  }
  
  .tab-button:hover {
    background-color: var(--hover-overlay-color);
    color: var(--text-color);
  }
  
  .tab-button.active {
    color: var(--text-color);
    font-weight: 700;
  }
  
  .tab-button.active::after {
    content: '';
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    height: 4px;
    background-color: var(--primary-accent-color);
    border-radius: 2px;
  }
  
  .settings-content {
    padding: 24px 16px;
  }
  
  /* Loading and Error States */
  .loading-indicator, .error-message {
    text-align: center;
    padding: 24px;
    color: var(--text-color);
  }
  
  .error-message {
    color: var(--error-color);
  }
  
  .retry-button {
    padding: 10px 16px;
    background-color: var(--primary-accent-color);
    color: white;
    border: none;
    border-radius: 999px;
    font-weight: bold;
    cursor: pointer;
    margin-top: 16px;
    transition: opacity var(--fast-transition-speed);
  }
  
  .retry-button:hover {
    opacity: 0.9;
  }
  
  /* Responsive Adjustments */
  @media (max-width: 768px) {
    .settings-tabs {
      justify-content: flex-start;
    }
    
    .tab-button {
      padding: 12px 8px;
      font-size: 0.9rem;
    }
  }
</style>