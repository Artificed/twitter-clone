<script lang="ts">
  import { createEventDispatcher } from "svelte";
  
  let { 
    onChange = (file: File | null) => {},
    acceptedFileTypes = "image/*", 
    maxSizeMB = 5, 
    previewUrl = null,
    fieldName = "file",
    isWide = false,
    id = "file-dropzone" // Added id prop for label association
  } = $props<{ 
    onChange?: (file: File | null) => void;
    acceptedFileTypes?: string;
    maxSizeMB?: number;
    previewUrl?: string | null;
    fieldName?: string;
    isWide?: boolean;
    id?: string;
  }>();
  
  const dispatch = createEventDispatcher();
  
  let isOver = $state(false);
  let error = $state("");
  let fileInput: HTMLInputElement;
  
  const maxSizeBytes = maxSizeMB * 1024 * 1024;

  function handleDragOver(event: DragEvent) {
    event.preventDefault();
    isOver = true;
  }

  function handleDragLeave() {
    isOver = false;
  }

  function handleDrop(event: DragEvent) {
    event.preventDefault();
    isOver = false;
    
    if (!event.dataTransfer) return;
    
    const files = event.dataTransfer.files;
    if (files.length > 0) {
      validateAndProcessFile(files[0]);
    }
  }

  function handleFileInput(event: Event) {
    const input = event.target as HTMLInputElement;
    
    if (input.files && input.files.length > 0) {
      validateAndProcessFile(input.files[0]);
    }
  }

  function validateAndProcessFile(file: File) {
    error = "";
    
    // Check file type
    if (!file.type.match(acceptedFileTypes)) {
      error = `Invalid file type. Please upload ${acceptedFileTypes.replace('*', '')} files.`;
      return;
    }
    
    // Check file size
    if (file.size > maxSizeBytes) {
      error = `File is too large. Maximum size is ${maxSizeMB}MB.`;
      return;
    }
    
    // File is valid, call the onChange callback
    onChange(file);
  }

  function handleClick() {
    fileInput.click();
  }

  function handleRemoveImage() {
    if (fileInput) {
      fileInput.value = '';
    }
    onChange(null);
    dispatch('remove');
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div 
  class="file-dropzone"
  class:is-over={isOver}
  class:has-preview={previewUrl}
  class:wide={isWide}
  ondragover={handleDragOver} 
  ondragleave={handleDragLeave} 
  ondrop={handleDrop}
>
  <input
    type="file"
    bind:this={fileInput}
    onchange={handleFileInput} 
    accept={acceptedFileTypes}
    class="file-input"
    aria-label={`Upload ${fieldName}`}
    tabindex="-1"
    id={id} 
  />
  
  {#if previewUrl}
    <div class="preview-container">
      <img src={previewUrl} alt={`${fieldName} preview`} class="preview-image" />
      <button 
        type="button" 
        class="remove-button" 
        onclick={handleRemoveImage} 
        aria-label="Remove image"
      >
        <svg viewBox="0 0 24 24" width="16" height="16">
          <path 
            fill="currentColor" 
            d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"
          />
        </svg>
      </button>
    </div>
  {:else}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <div class="dropzone-content" onclick={handleClick} role="button" tabindex="0"> 
      <div class="upload-icon">
        <svg viewBox="0 0 24 24" width="24" height="24">
          <path 
            fill="currentColor" 
            d="M19.35 10.04C18.67 6.59 15.64 4 12 4 9.11 4 6.6 5.64 5.35 8.04 2.34 8.36 0 10.91 0 14c0 3.31 2.69 6 6 6h13c2.76 0 5-2.24 5-5 0-2.64-2.05-4.78-4.65-4.96zM14 13v4h-4v-4H7l5-5 5 5h-3z"
          />
        </svg>
      </div>
      <p class="upload-text">
        <span class="upload-prompt">Drag and drop or click to upload</span>
        <span class="upload-note">Max size: {maxSizeMB}MB</span>
      </p>
    </div>
  {/if}
  
  {#if error}
    <p class="error-message">{error}</p>
  {/if}
</div>

<style>
  .file-dropzone {
    border: 2px dashed var(--input-border-color);
    border-radius: var(--rounded-border-radius);
    padding: 1.5rem;
    text-align: center;
    background-color: var(--bg-color);
    cursor: pointer;
    position: relative;
    transition: all var(--transition-speed);
    min-height: 150px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .file-dropzone.wide {
    min-height: 180px;
    aspect-ratio: 3/1;
  }

  .file-dropzone.is-over {
    border-color: var(--focus-border-color);
    background-color: var(--light-gray-muted-color);
  }

  .file-dropzone.has-preview {
    padding: 0;
    border-style: solid;
  }

  .file-input {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    border: 0;
  }

  .dropzone-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
  }

  .upload-icon {
    margin-bottom: 1rem;
    color: var(--secondary-text-color);
  }

  .upload-text {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .upload-prompt {
    font-weight: 600;
    color: var(--text-color);
  }

  .upload-note {
    font-size: 0.8rem;
    color: var(--secondary-text-color);
  }

  .preview-container {
    position: relative;
    width: 100%;
    height: 100%;
    border-radius: var(--rounded-border-radius);
    overflow: hidden;
  }

  .preview-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .remove-button {
    position: absolute;
    top: 0.5rem;
    right: 0.5rem;
    background-color: rgba(0, 0, 0, 0.6);
    color: white;
    width: 2rem;
    height: 2rem;
    border: none;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background-color var(--transition-speed);
  }

  .remove-button:hover {
    background-color: rgba(0, 0, 0, 0.8);
  }

  .error-message {
    color: var(--error-color);
    font-size: 0.85rem;
    margin-top: 0.5rem;
    position: absolute;
    bottom: -1.5rem;
    left: 0;
    width: 100%;
    text-align: center;
  }
</style>