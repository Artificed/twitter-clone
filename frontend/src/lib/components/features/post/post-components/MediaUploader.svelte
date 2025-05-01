<script lang="ts">
  import { createEventDispatcher } from "svelte";

  const {
    files = [],
    previews = [],
    maxFiles = 4,
    currentFiles = 0,
    readOnly = false,
  } = $props();

  const dispatch = createEventDispatcher();

  function handleFileSelect(e: Event) {
    if (readOnly) return;

    const input = e.target as HTMLInputElement;
    if (!input.files || input.files.length === 0) return;

    const newFiles = Array.from(input.files).filter(
      (file) =>
        file.type.startsWith("image/") ||
        file.type === "image/gif" ||
        file.type.startsWith("video/"),
    );

    if (newFiles.length === 0) {
      dispatch("error", {
        message: "Please select images, GIFs, or videos only.",
      });
      return;
    }

    if (files.length + newFiles.length > maxFiles) {
      dispatch("error", {
        message: `You can only attach up to ${maxFiles} files.`,
      });
      return;
    }

    const updatedFiles = [...files, ...newFiles];

    const updatedPreviews = [...previews];
    newFiles.forEach((file) => {
      const url = URL.createObjectURL(file);
      updatedPreviews.push(url);
    });

    dispatch("fileUpload", { files: updatedFiles, previews: updatedPreviews });
  }

  function removeFile(index: number) {
    if (readOnly) return;

    URL.revokeObjectURL(previews[index]);
    const updatedPreviews = previews.filter((_, i) => i !== index);
    const updatedFiles = files.filter((_, i) => i !== index);

    dispatch("fileRemove", { files: updatedFiles, previews: updatedPreviews });
  }
</script>

{#if !readOnly}
  <label class="media-button" title="Add media">
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <g>
        <path
          d="M3 5.5C3 4.119 4.119 3 5.5 3h13C19.881 3 21 4.119 21 5.5v13c0 1.381-1.119 2.5-2.5 2.5h-13C4.119 21 3 19.881 3 18.5v-13zM5.5 5c-.276 0-.5.224-.5.5v9.086l3-3 3 3 5-5 3 3V5.5c0-.276-.224-.5-.5-.5h-13zM19 15.414l-3-3-5 5-3-3-3 3V18.5c0 .276.224.5.5.5h13c.276 0 .5-.224.5-.5v-3.086zM9.5 11C8.119 11 7 9.881 7 8.5S8.119 6 9.5 6 12 7.119 12 8.5 10.881 11 9.5 11z"
        ></path>
      </g>
    </svg>
    <input
      type="file"
      accept="image/*,video/*"
      multiple
      onchange={handleFileSelect}
      class="file-input"
      disabled={currentFiles >= maxFiles}
    />
  </label>
{/if}

{#if previews.length > 0 && readOnly}
  <div class="media-preview" class:grid={previews.length > 1}>
    {#each previews as url, index (url)}
      <div class="media-item">
        <button
          class="remove-media"
          type="button"
          aria-label="remove-media"
          onclick={() => removeFile(index)}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <g>
              <path
                d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"
              ></path>
            </g>
          </svg>
        </button>
        {#if files[index] && files[index].type.startsWith("video/")}
          <video src={url} controls>
            <track kind="captions" src="" label="No captions available" />
          </video>
        {:else}
          <img src={url} alt="Media preview" />
        {/if}
      </div>
    {/each}
  </div>
{/if}

<style>
  .media-button {
    background: none;
    border: none;
    color: var(--text-color);
    width: 34px;
    height: 34px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background-color var(--fast-transition-speed);
    padding: 0;
  }

  .media-button:hover:not(:disabled) {
    background-color: var(--light-gray-muted-color);
  }

  .media-button:disabled {
    color: var(--gray-color);
    cursor: not-allowed;
  }

  .media-button svg {
    width: 20px;
    height: 20px;
    fill: currentColor;
  }

  .file-input {
    display: none;
  }

  .media-preview {
    margin-top: 16px;
    border-radius: 16px;
    overflow: hidden;
    border: 1px solid var(--light-gray-color);
  }

  .media-preview.grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    grid-gap: 2px;
  }

  .media-item {
    position: relative;
    aspect-ratio: 16/9;
  }

  .media-item img,
  .media-item video {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .remove-media {
    position: absolute;
    top: 8px;
    right: 8px;
    background: rgba(var(--secondary-color-rgb, 0, 0, 0), 0.75);
    border: none;
    color: var(--text-color);
    width: 32px;
    height: 32px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    z-index: 1;
  }

  .remove-media svg {
    width: 16px;
    height: 16px;
    fill: currentColor;
  }
</style>
