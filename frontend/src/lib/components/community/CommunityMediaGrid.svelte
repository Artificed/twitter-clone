<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import contentService from "$lib/api/services/content-service";
  import type { CommunityThreadMediaItem } from "$lib/api/dtos/content/response/thread-display.d";
  import LoadingSpinner from "../ui/LoadingSpinner.svelte";

  let { communityId } = $props<{ communityId: string }>();

  let mediaItems = $state<CommunityThreadMediaItem[]>([]);
  let isLoading = $state(true);
  let isLoadingMore = $state(false);
  let error = $state("");
  let currentOffset = $state(0);
  let hasMore = $state(true);
  const pageSize = 6; 
  const loadMoreDelay = 500;
  
  onMount(async () => {
    await loadMediaItems();
    setupInfiniteScroll();
  });
  
  async function loadMediaItems(append = false) {
    try {
      if (append) {
        isLoadingMore = true;
        await new Promise(resolve => setTimeout(resolve, loadMoreDelay)); 
      } else {
        isLoading = true;
        error = "";
      }
      
      const response = await contentService.getCommunityMediaItems({
        community_id: communityId,
        limit: pageSize,
        offset: currentOffset
      });

      console.log(response)
      
      if (response.statusCode === 200) {
        if (append) {
          mediaItems = [...mediaItems, ...response.payload.medias];
        } else {
          mediaItems = response.payload.medias;
        }
        
        hasMore = response.payload.medias.length === pageSize;
        currentOffset += response.payload.medias.length;
      } else {
        error = `Failed to load media: ${response.error}`;
      }
    } catch (e) {
      console.error("Error loading media:", e);
      error = "Failed to load media. Please try again.";
    } finally {
      isLoading = false;
      isLoadingMore = false;
    }
  }
  
  function setupInfiniteScroll() {
    const observer = new IntersectionObserver(
      (entries) => {
        const target = entries[0];
        if (target.isIntersecting && hasMore && !isLoadingMore && !isLoading) {
          loadMediaItems(true);
        }
      },
      { threshold: 0.1 }
    );
    
    const loadMoreElement = document.getElementById('load-more-trigger');
    if (loadMoreElement) {
      observer.observe(loadMoreElement);
    }
    
    return () => {
      if (loadMoreElement) {
        observer.unobserve(loadMoreElement);
      }
    };
  }
  
  function navigateToThread(threadId: string) {
    navigate(`/thread/${threadId}`);
  }
  
  function getMediaType(type: string) {
    if (type.includes('Image')) return 'image';
    if (type.includes('Video')) return 'video';
    if (type.includes('GIF')) return 'gif';
    return 'image'; 
  }
</script>

<div class="media-grid-section">
  <h2 class="section-title">Media</h2>
  
  {#if isLoading}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else if error}
    <div class="error-message">{error}</div>
  {:else if mediaItems.length === 0}
    <div class="empty-state">No media found in this community yet</div>
  {:else}
    <div class="media-grid">
      {#each mediaItems as item}
        <div 
          class="media-item" 
          onclick={() => navigateToThread(item.thread_id)}
          onkeydown={(e) => e.key === 'Enter' && navigateToThread(item.thread_id)}
          tabindex="0"
          role="button"
        >
          {#if getMediaType(item.media_type) === 'image'}
            <img src={item.media_url} alt="Media content" loading="lazy" />
          {:else if getMediaType(item.media_type) === 'video'}
            <div class="video-thumbnail">
              <img src={item.media_url.replace(/\.[^/.]+$/, "_thumb.jpg")} alt="Video thumbnail" loading="lazy" />
              <div class="play-icon">
                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M8 5V19L19 12L8 5Z" fill="currentColor"/>
                </svg>
              </div>
            </div>
          {:else if getMediaType(item.media_type) === 'gif'}
            <div class="gif-thumbnail">
              <img src={item.media_url} alt="GIF" loading="lazy" />
              <div class="gif-indicator">GIF</div>
            </div>
          {/if}
        </div>
      {/each}
      {#if isLoadingMore}
        {#each Array(pageSize) as _}
          <div class="media-item skeleton-item"></div>
        {/each}
      {/if}
    </div>
    
    {#if hasMore} 
      <div id="load-more-trigger" class="load-more-trigger">
        <!-- This div persists as long as hasMore is true -->
        <!-- The observer callback handles the isLoadingMore check -->
      </div>
    {/if}
  {/if}
</div>

<style>
  .media-grid-section {
    width: 100%;
    background-color: var(--bg-color);
    padding: 0 16px;
  }
  
  .section-title {
    font-size: 20px;
    font-weight: 700;
    margin-bottom: 16px;
    color: var(--text-color);
  }
  
  .loading-container {
    display: flex;
    justify-content: center;
    padding: 20px 0;
  }
  
  .error-message {
    color: var(--error-color);
    padding: 12px;
    text-align: center;
  }
  
  .empty-state {
    text-align: center;
    padding: 20px;
    color: var(--secondary-text-color);
  }
  
  .media-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 2px;
    border-radius: 8px;
    overflow: hidden;
  }
  
  .media-item {
    aspect-ratio: 1;
    overflow: hidden;
    position: relative;
    cursor: pointer;
    background-color: var(--light-gray-color);
  }
  
  .skeleton-item {
    background-color: var(--light-gray-muted-color); 
    cursor: default;
    animation: pulse 1.5s infinite ease-in-out;
  }

  @keyframes pulse {
    0% {
      background-color: var(--light-gray-muted-color);
    }
    50% {
      background-color: var(--border-color); 
    }
    100% {
      background-color: var(--light-gray-muted-color);
    }
  }
  
  .media-item:hover::after {
    content: "";
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background-color: rgba(0, 0, 0, 0.2);
  }
  
  .media-item:focus {
    outline: 2px solid var(--focus-border-color);
    outline-offset: -2px;
  }
  
  .media-item img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .video-thumbnail {
    position: relative;
    width: 100%;
    height: 100%;
  }
  
  .play-icon {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 40px;
    height: 40px;
    background-color: rgba(0, 0, 0, 0.7);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
  }
  
  .play-icon svg {
    width: 24px;
    height: 24px;
  }
  
  .gif-thumbnail {
    position: relative;
    width: 100%;
    height: 100%;
  }
  
  .gif-indicator {
    position: absolute;
    bottom: 8px;
    left: 8px;
    background-color: rgba(0, 0, 0, 0.7);
    color: white;
    padding: 2px 6px;
    border-radius: 4px;
    font-size: 12px;
    font-weight: 600;
  }
  
  .load-more-trigger {
    display: flex;
    justify-content: center;
    padding: 20px 0;
    height: 60px; 
    width: 100%;
  }
  
  @media (max-width: 768px) {
    .media-grid {
      grid-template-columns: repeat(2, 1fr);
    }
  }
  
  @media (max-width: 480px) {
    .media-grid {
      grid-template-columns: 1fr;
    }
  }
</style>