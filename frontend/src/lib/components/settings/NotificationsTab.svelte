<script lang="ts">
  import type { UserSettingsDto } from "$lib/api/dtos/user/response/settings";
  import { toastStore } from "$lib/stores/toastStore";
  import userService from "$lib/api/services/user-service";

  let { settings } = $props<{ settings: UserSettingsDto }>();

  async function toggleNotifyOnLike() {
    try {
      const response = await userService.toggleNotifyOnLike();
      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        settings.notify_on_like = response.payload.is_enabled;
        toastStore.show(
          "Success", 
          `Like notifications ${settings.notify_on_like ? "enabled" : "disabled"}`, 
          "success"
        );
      } else {
        toastStore.show("Error", response.error || "Failed to update notification settings.", "error");
      }
    } catch (e: unknown) {
      toastStore.show(
        "Error", 
        e instanceof Error ? e.message : "Failed to update notification settings.", 
        "error"
      );
    }
  }
  
  async function toggleNotifyOnRepost() {
    try {
      const response = await userService.toggleNotifyOnRepost();
      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        settings.notify_on_repost = response.payload.is_enabled;
        toastStore.show(
          "Success", 
          `Repost notifications ${settings.notify_on_repost ? "enabled" : "disabled"}`, 
          "success"
        );
      } else {
        toastStore.show("Error", response.error || "Failed to update notification settings.", "error");
      }
    } catch (e: unknown) {
      toastStore.show(
        "Error", 
        e instanceof Error ? e.message : "Failed to update notification settings.", 
        "error"
      );
    }
  }
  
  async function toggleNotifyOnFollow() {
    try {
      const response = await userService.toggleNotifyOnFollow();
      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        settings.notify_on_follow = response.payload.is_enabled;
        toastStore.show(
          "Success", 
          `Follow notifications ${settings.notify_on_follow ? "enabled" : "disabled"}`, 
          "success"
        );
      } else {
        toastStore.show("Error", response.error || "Failed to update notification settings.", "error");
      }
    } catch (e: unknown) {
      toastStore.show(
        "Error", 
        e instanceof Error ? e.message : "Failed to update notification settings.", 
        "error"
      );
    }
  }
  
  async function toggleNotifyOnMention() {
    try {
      const response = await userService.toggleNotifyOnMention();
      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        settings.notify_on_mention = response.payload.is_enabled;
        toastStore.show(
          "Success", 
          `Mention notifications ${settings.notify_on_mention ? "enabled" : "disabled"}`, 
          "success"
        );
      } else {
        toastStore.show("Error", response.error || "Failed to update notification settings.", "error");
      }
    } catch (e: unknown) {
      toastStore.show(
        "Error", 
        e instanceof Error ? e.message : "Failed to update notification settings.", 
        "error"
      );
    }
  }
  
  async function toggleNotifyOnCommunity() {
    try {
      const response = await userService.toggleNotifyOnCommunity();
      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        settings.notify_on_community = response.payload.is_enabled;
        toastStore.show(
          "Success", 
          `Community notifications ${settings.notify_on_community ? "enabled" : "disabled"}`, 
          "success"
        );
      } else {
        toastStore.show("Error", response.error || "Failed to update notification settings.", "error");
      }
    } catch (e: unknown) {
      toastStore.show(
        "Error", 
        e instanceof Error ? e.message : "Failed to update notification settings.", 
        "error"
      );
    }
  }
</script>

<div class="tab-content">
  <h2>Notification Preferences</h2>
  <p class="section-description">
    Customize which notifications you receive.
  </p>
  
  <div class="setting-item">
    <div class="setting-info">
      <h3>Like Notifications</h3>
      <p>Get notified when someone likes your post.</p>
    </div>
    <div class="setting-control">
      <label class="toggle-switch">
        <input 
          type="checkbox" 
          checked={settings.notify_on_like} 
          onclick={toggleNotifyOnLike}
        />
        <span class="toggle-slider"></span>
      </label>
    </div>
  </div>
  
  <div class="setting-item">
    <div class="setting-info">
      <h3>Repost Notifications</h3>
      <p>Get notified when someone reposts your content.</p>
    </div>
    <div class="setting-control">
      <label class="toggle-switch">
        <input 
          type="checkbox" 
          checked={settings.notify_on_repost} 
          onclick={toggleNotifyOnRepost}
        />
        <span class="toggle-slider"></span>
      </label>
    </div>
  </div>
  
  <div class="setting-item">
    <div class="setting-info">
      <h3>Follow Notifications</h3>
      <p>Get notified when someone follows you.</p>
    </div>
    <div class="setting-control">
      <label class="toggle-switch">
        <input 
          type="checkbox" 
          checked={settings.notify_on_follow} 
          onclick={toggleNotifyOnFollow}
        />
        <span class="toggle-slider"></span>
      </label>
    </div>
  </div>
  
  <div class="setting-item">
    <div class="setting-info">
      <h3>Mention Notifications</h3>
      <p>Get notified when someone mentions you in a post.</p>
    </div>
    <div class="setting-control">
      <label class="toggle-switch">
        <input 
          type="checkbox" 
          checked={settings.notify_on_mention} 
          onclick={toggleNotifyOnMention}
        />
        <span class="toggle-slider"></span>
      </label>
    </div>
  </div>
  
  <div class="setting-item">
    <div class="setting-info">
      <h3>Community Notifications</h3>
      <p>Get notified about activity in communities you're a part of.</p>
    </div>
    <div class="setting-control">
      <label class="toggle-switch">
        <input 
          type="checkbox" 
          checked={settings.notify_on_community} 
          onclick={toggleNotifyOnCommunity}
        />
        <span class="toggle-slider"></span>
      </label>
    </div>
  </div>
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
  
  .setting-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px 0;
    border-bottom: 1px solid var(--light-gray-color);
  }
  
  .setting-info {
    flex: 1;
  }
  
  .setting-info h3 {
    font-size: 1.1rem;
    font-weight: 600;
    margin: 0 0 4px 0;
  }
  
  .setting-info p {
    color: var(--dark-gray-color);
    font-size: 0.9rem;
    margin: 0;
  }
  
  .setting-control {
    margin-left: 16px;
  }
  
  /* Toggle Switch Styles */
  .toggle-switch {
    position: relative;
    display: inline-block;
    width: 48px;
    height: 24px;
  }
  
  .toggle-switch input {
    opacity: 0;
    width: 0;
    height: 0;
  }
  
  .toggle-slider {
    position: absolute;
    cursor: pointer;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: var(--gray-color);
    transition: var(--transition-speed);
    border-radius: 24px;
  }
  
  .toggle-slider:before {
    position: absolute;
    content: "";
    height: 18px;
    width: 18px;
    left: 3px;
    bottom: 3px;
    background-color: var(--bg-color);
    transition: var(--transition-speed);
    border-radius: 50%;
  }
  
  input:checked + .toggle-slider {
    background-color: var(--primary-accent-color);
  }
  
  input:checked + .toggle-slider:before {
    transform: translateX(24px);
  }
  
  @media (max-width: 768px) {
    .setting-item {
      flex-direction: column;
      align-items: flex-start;
    }
    
    .setting-control {
      margin-left: 0;
      margin-top: 12px;
      width: 100%;
    }
  }
</style>