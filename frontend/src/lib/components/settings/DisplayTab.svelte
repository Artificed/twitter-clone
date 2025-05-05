<script lang="ts">
  import type { UserSettingsDto } from "$lib/api/dtos/user/response/settings";
  import { toastStore } from "$lib/stores/toastStore";

  let { settings } = $props<{ settings: UserSettingsDto }>();

  // Display settings
  let selectedFontSize = $state(settings.display_font_size);
  let selectedFontColor = $state(settings.display_font_color);

  // Function to update display settings
  function updateDisplaySettings() {
    // This is a placeholder. You would need to implement the actual API call
    // to update display settings in your user service
    settings.display_font_size = selectedFontSize;
    settings.display_font_color = selectedFontColor;
    
    // Apply the font changes immediately (this would be better handled with a store)
    document.documentElement.style.setProperty('--font-size', selectedFontSize);
    document.documentElement.style.setProperty('--font-color', selectedFontColor);
    
    toastStore.show("Success", "Display settings updated", "success");
  }
</script>

<div class="tab-content">
  <h2>Display Settings</h2>
  <p class="section-description">
    Customize your viewing experience with different font sizes and colors.
  </p>
  
  <div class="setting-item">
    <div class="setting-info">
      <h3>Font Size</h3>
      <p>Adjust the size of text throughout the application.</p>
    </div>
    <div class="setting-control">
      <select bind:value={selectedFontSize} class="select-control">
        <option value="12px">Small (12px)</option>
        <option value="16px">Medium (16px)</option>
        <option value="20px">Large (20px)</option>
        <option value="24px">Extra Large (24px)</option>
      </select>
    </div>
  </div>
  
  <div class="setting-item">
    <div class="setting-info">
      <h3>Font Color</h3>
      <p>Choose your preferred text color.</p>
    </div>
    <div class="setting-control">
      <input 
        type="color" 
        bind:value={selectedFontColor} 
        class="color-picker"
      />
    </div>
  </div>
  
  <button class="save-button" onclick={updateDisplaySettings}>
    Save Display Settings
  </button>

  <div class="preview-section">
    <h3>Preview</h3>
    <div 
      class="text-preview" 
      style="font-size: {selectedFontSize}; color: {selectedFontColor};"
    >
      This is how your text will look.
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
  
  /* Select and Color Picker Styles */
  .select-control {
    padding: 8px 12px;
    border-radius: 4px;
    border: 1px solid var(--gray-color);
    background-color: var(--bg-color);
    color: var(--text-color);
    min-width: 150px;
  }
  
  .color-picker {
    width: 40px;
    height: 40px;
    border: none;
    border-radius: 4px;
    background-color: transparent;
    cursor: pointer;
  }
  
  /* Preview Section */
  .preview-section {
    margin-top: 24px;
    padding: 16px;
    border: 1px solid var(--light-gray-color);
    border-radius: 8px;
  }
  
  .text-preview {
    margin-top: 12px;
    padding: 16px;
    background-color: var(--light-gray-muted-color);
    border-radius: 8px;
  }
  
  /* Button Styles */
  .save-button {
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
  
  .save-button:hover {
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
    
    .select-control {
      width: 100%;
    }
  }
</style>