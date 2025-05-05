<script lang="ts">
  import type { UserSettingsDto } from "$lib/api/dtos/user/response/settings";
  import { toastStore } from "$lib/stores/toastStore";
  import userService from "$lib/api/services/user-service";

  let { settings } = $props<{ settings: UserSettingsDto }>();

  async function toggleAccountActivation() {
    try {
      const response = await userService.toggleAccountActivation();
      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        settings.is_active = response.payload.is_active;
        toastStore.show(
          "Success", 
          `Account has been ${settings.is_active ? "activated" : "deactivated"}`, 
          "success"
        );
      } else {
        toastStore.show("Error", response.error || "Failed to update account status.", "error");
      }
    } catch (e: unknown) {
      toastStore.show(
        "Error", 
        e instanceof Error ? e.message : "Failed to update account status.", 
        "error"
      );
    }
  }
</script>

<div class="tab-content">
  <h2>Account Status</h2>
  <p class="section-description">
    Manage your account status.
  </p>
  
  <div class="setting-item">
    <div class="setting-info">
      <h3>Account Activation</h3>
      <p>You can deactivate your account temporarily. Your data will be preserved.</p>
    </div>
    <div class="setting-control">
      <label class="toggle-switch">
        <input 
          type="checkbox" 
          checked={settings.is_active} 
          onclick={toggleAccountActivation}
        />
        <span class="toggle-slider"></span>
      </label>
    </div>
  </div>
  
  <div class="danger-zone">
    <h3>Danger Zone</h3>
    <p>These actions are irreversible. Please proceed with caution.</p>
    
    <button class="danger-button">
      Delete Account Permanently
    </button>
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
  
  /* Danger Zone */
  .danger-zone {
    margin-top: 40px;
    padding: 16px;
    border: 1px solid var(--error-color);
    border-radius: 8px;
  }
  
  .danger-zone h3 {
    color: var(--error-color);
    margin-top: 0;
  }
  
  .danger-button {
    padding: 10px 16px;
    background-color: var(--error-color);
    color: white;
    border: none;
    border-radius: 999px;
    font-weight: bold;
    cursor: pointer;
    margin-top: 16px;
    transition: opacity var(--fast-transition-speed);
  }
  
  .danger-button:hover {
    opacity: 0.9;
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