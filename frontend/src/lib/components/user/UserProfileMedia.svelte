<script lang="ts">
  import contentService from "$lib/api/services/content-service";
  import type { UserThreadMediaItem } from "$lib/api/dtos/content/response/thread-display";
  import { toastStore } from "$lib/stores/toastStore";
  import { navigate } from "svelte-routing";

  let { userId }: { userId: string } = $props();

  let mediaItems = $state<UserThreadMediaItem[]>([]);
  let isLoading = $state(true);
  let errorLoading = $state<string | null>(null);

  $effect(() => {
    if (userId) {
      loadUserMedia();
    }
  });

  async function loadUserMedia() {
    if (!userId) return;
    isLoading = true;
    errorLoading = null;
    mediaItems = [];

    try {
      const response = await contentService.getUserThreadsWithMedia(userId);
      // await new Promise(r => setTimeout(r, 500));

      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        mediaItems = response.payload.items || [];
      } else {
        errorLoading = response.error || "Failed to load user media.";
        toastStore.show("Error", errorLoading, "error");
      }
    } catch (e: unknown) {
      errorLoading = e instanceof Error ? e.message : "An unexpected error occurred.";
      toastStore.show("Error loading media", errorLoading, "error");
    } finally {
      isLoading = false;
    }
  }

  function navigateToThread(threadId: string) {
    navigate(`/thread/${threadId}`);
  }

  const mediaEmptyMessage = {
    title: "No media yet",
    description: "This user hasn't posted any media.",
  };
</script>

<div class="user-profile-tab-content media-grid-container">
  {#if isLoading}
    <div class="loading-state">
       Loading media...
    </div>
  {:else if errorLoading}
    <div class="error-message">
      <p>{errorLoading}</p>
      <button onclick={loadUserMedia}>Retry</button>
    </div>
  {:else if mediaItems.length === 0}
     <div class="empty-state">
       <h2>{mediaEmptyMessage.title}</h2>
       <p>{mediaEmptyMessage.description}</p>
     </div>
  {:else}
    <div class="media-grid">
      {#each mediaItems as item (item.threadId + item.mediaUrl)}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="media-item" onclick={() => navigateToThread(item.threadId)}>
          {#if item.mediaType.startsWith("Image") || item.mediaType.startsWith("GIF")}
            <img src={item.mediaUrl} alt="User media" loading="lazy" />
          {:else if item.mediaType.startsWith("Video")}
             <div class="video-container">
               <video>
                 <source src={item.mediaUrl} type={item.mediaType} />
                 <track kind="captions" />
                 Your browser does not support the video tag.
               </video>
               <div class="play-icon-overlay">
                 <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="white" width="48px" height="48px"><path d="M8 5v14l11-7z"/><path d="M0 0h24v24H0z" fill="none"/></svg>
               </div>
             </div>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .user-profile-tab-content {
    width: 100%;
  }
  .media-grid-container {
    padding-top: 2px; /* Small gap between tabs and grid */
  }
  .media-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 2px; /* Creates the thin lines between items */
  }
  .media-item {
    position: relative;
    cursor: pointer;
    background-color: var(--light-gray-color); /* Placeholder bg */
    aspect-ratio: 1 / 1; /* Make items square */
    overflow: hidden;
  }
  .media-item img,
  .media-item .video-container,
  .media-item video {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover; /* Cover the square area */
  }
   .media-item:hover::after {
     content: '';
     position: absolute;
     top: 0;
     left: 0;
     right: 0;
     bottom: 0;
     background-color: rgba(0, 0, 0, 0.2); /* Dark overlay on hover */
     pointer-events: none; /* Allow clicks to pass through */
   }

  .video-container {
    position: relative;
  }
  .play-icon-overlay {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    display: flex;
    justify-content: center;
    align-items: center;
    background-color: rgba(0, 0, 0, 0.3); /* Slight dark overlay on videos */
    pointer-events: none; /* Let clicks go to the container */
  }
  .play-icon-overlay svg {
     opacity: 0.8;
  }

  .loading-state,
  .empty-state,
  .error-message {
    padding: 48px 16px;
    text-align: center;
    color: var(--secondary-text-color);
  }
  .empty-state h2 {
    font-size: 1.5rem;
    font-weight: bold;
    color: var(--text-color);
    margin-bottom: 8px;
  }
  .empty-state p {
    font-size: 1rem;
  }
   .error-message {
    color: var(--error-color);
  }
  .error-message button {
     padding: 8px 16px;
     background-color: var(--primary-accent-color);
     color: white;
     border: none;
     border-radius: 999px;
     cursor: pointer;
     font-weight: bold;
     margin-top: 10px;
   }
   .error-message button:hover {
      background-color: var(--primary-accent-hover-color);
   }

  /* Responsive grid styles */
  @media (max-width: 768px) {
    .media-grid {
      grid-template-columns: repeat(2, 1fr);
      gap: 1px;
    }
    
    .play-icon-overlay svg {
      width: 36px;
      height: 36px;
    }
  }
  
  @media (max-width: 480px) {
    .media-grid {
      grid-template-columns: repeat(1, 1fr);
      gap: 1px;
    }
    
    .media-item {
      aspect-ratio: 16 / 9;
    }
    
    .play-icon-overlay svg {
      width: 32px;
      height: 32px;
    }
    
    .empty-state h2 {
      font-size: 1.25rem;
    }
    
    .empty-state p {
      font-size: 0.9rem;
    }
  }
</style>
