<script lang="ts">
  import contentService from "$lib/api/services/content-service";
  import type { ThreadDisplay } from "../../api/dtos/content/response/thread-display";
  import { formatDate } from "../../utils/dateUtils";
  import type {
    LikeThreadRequest,
    UnlikeThreadRequest,
    RepostThreadRequest,
    UnrepostThreadRequest,
    BookmarkThreadRequest,
    UnbookmarkThreadRequest,
  } from "../../api/dtos/content/request/interaction.d";
  import { toastStore } from "$lib/stores/toastStore";
  import { navigate } from "svelte-routing";
  import userService from "$lib/api/services/user-service";

  let { 
    thread,
    deletable = false,
    pinnable = false,
    redirectToParent = false 
  }: { 
    thread: ThreadDisplay,
    deletable?: boolean,
    pinnable?: boolean,
    redirectToParent?: boolean
  } = $props();

  let hasLiked = $state(thread.is_liked_by_user || false);
  let hasReposted = $state(thread.is_reposted_by_user || false);
  let hasBookmarked = $state(thread.is_bookmarked_by_user || false);

  let likeCount = $state(thread.like_count);
  let repostCount = $state(thread.repost_count);
  let commentCount = $state(thread.comment_count);
  
  // Menu state for thread options
  let showOptionsMenu = $state(false);

  // Function to toggle the options menu
  function toggleOptionsMenu(event: MouseEvent) {
    event.stopPropagation();
    showOptionsMenu = !showOptionsMenu;
  }
  
  // Close menu when clicking elsewhere
  function handleClickOutside(event: MouseEvent) {
    if (showOptionsMenu) {
      const target = event.target as HTMLElement;
      const menu = document.getElementById(`options-menu-${thread.id}`);
      const button = document.getElementById(`options-button-${thread.id}`);
      
      if (menu && !menu.contains(target) && button && !button.contains(target)) {
        showOptionsMenu = false;
      }
    }
  }
  
  // Add event listener when component mounts
  $effect(() => {
    if (deletable || pinnable) {
      document.addEventListener('click', handleClickOutside);
      return () => {
        document.removeEventListener('click', handleClickOutside);
      };
    }
  });
  
  async function deleteThread(event: MouseEvent) {
    event.stopPropagation();
    showOptionsMenu = false;
    
    try {
      await contentService.deleteThread({ thread_id: thread.id });
      toastStore.show("Success", "Thread deleted successfully", "success");
      const deleteEvent = new CustomEvent('threadDeleted', { 
        detail: { threadId: thread.id } 
      });
      document.dispatchEvent(deleteEvent);
    } catch (error) {
      toastStore.show("Failed to delete thread", error, "error");
    }
  }
  
  async function pinThread(event: MouseEvent) {
    event.stopPropagation();
    showOptionsMenu = false;
    
    try {
      await userService.updateUserPinnedItem({ item_id: thread.id });
      toastStore.show("Success", "Thread pinned to your profile", "success");
    } catch (error) {
      toastStore.show("Failed to pin thread", error, "error");
    }
  }

  async function toggleLike(event: MouseEvent) {
    event.stopPropagation(); 
    const originalLikedState = hasLiked;
    const originalLikeCount = likeCount;
    const threadId = thread.id;

    hasLiked = !originalLikedState;
    likeCount = originalLikedState ? likeCount - 1 : likeCount + 1;

    try {
      if (hasLiked) {
        const request: LikeThreadRequest = { thread_id: threadId };
        await contentService.likeThread(request);
      } else {
        const request: UnlikeThreadRequest = { thread_id: threadId };
        await contentService.unlikeThread(request);
      }
    } catch (error) {
      toastStore.show("Failed to toggle like", error, "error");
      hasLiked = originalLikedState;
      likeCount = originalLikeCount;
    }
  }

  async function toggleRepost(event: MouseEvent) {
    event.stopPropagation(); 
    const originalRepostedState = hasReposted;
    const originalRepostCount = repostCount;
    const threadId = thread.id;

    hasReposted = !originalRepostedState;
    repostCount = originalRepostedState ? repostCount - 1 : repostCount + 1;

    try {
      if (hasReposted) {
        const request: RepostThreadRequest = { thread_id: threadId };
        await contentService.repostThread(request);
      } else {
        const request: UnrepostThreadRequest = { thread_id: threadId };
        await contentService.unrepostThread(request);
      }
    } catch (error) {
      toastStore.show("Failed to toggle repost", error, "error");
      hasReposted = originalRepostedState;
      repostCount = originalRepostCount;
    }
  }

  async function toggleBookmark(event: MouseEvent) {
    event.stopPropagation(); 
    const originalBookmarkedState = hasBookmarked;
    const threadId = thread.id;

    hasBookmarked = !originalBookmarkedState;

    try {
      if (hasBookmarked) {
        const request: BookmarkThreadRequest = { thread_id: threadId };
        await contentService.bookmarkThread(request);
      } else {
        const request: UnbookmarkThreadRequest = { thread_id: threadId };
        await contentService.unbookmarkThread(request);
      }
    } catch (error) {
      toastStore.show("Failed to toggle bookmark", error, "error");
      hasBookmarked = originalBookmarkedState;
    }
  }

  function redirectToThreadDetail(currentThread: ThreadDisplay) {
    if (redirectToParent && currentThread.parent_thread_id) {
      navigate(`/thread/${currentThread.parent_thread_id}`);
    } else {
      navigate(`/thread/${currentThread.id}`);
    }
  }

  const redirectToProfilePage = async (e: MouseEvent, user_id: string) => {
    e.stopPropagation();
    navigate(`/profile/${user_id}`);
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<!-- TODO: Redirect to thread detail page -->
<div onclick={() => redirectToThreadDetail(thread)} class="thread {thread.is_advertisement ? "ad-thread" : ""}">
  {#if thread.is_pinned}
    <div class="pinned-indicator">
      <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="pin-icon"><path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z"></path><circle cx="12" cy="10" r="3"></circle></svg>
      <span>Pinned</span>
    </div>
  {/if}
  <div class="thread-avatar" onclick={(e) => redirectToProfilePage(e, thread.user.id)}>
    <img src={thread.user.profile_image_url} alt={thread.user.name} />
  </div>
  <div class="thread-content">
    <div class="thread-header">
      <div class="thread-user-info">
        <span class="thread-name">{thread.user.name}</span>
        {#if thread.user.is_verified}
          <svg
            xmlns="http://www.w3.org/2000/svg"
            width="16"
            height="16"
            viewBox="0 0 24 24"
            class="verified-icon"
          >
            <path
              fill="#1DA1F2"
              d="M23,12L20.56,9.22L20.9,5.54L17.29,4.72L15.4,1.54L12,3L8.6,1.54L6.71,4.72L3.1,5.53L3.44,9.21L1,12L3.44,14.78L3.1,18.47L6.71,19.29L8.6,22.47L12,21L15.4,22.46L17.29,19.28L20.9,18.46L20.56,14.78L23,12M10,17L6,13L7.41,11.59L10,14.17L16.59,7.58L18,9L10,17Z"
            />
          </svg>
        {/if}
        <span class="thread-username">@{thread.user.username}</span>
        <span class="thread-date">· {formatDate(thread.created_at)}</span>
        {#if thread.is_advertisement}
          <span class="ad-tag">Advertisement</span>
        {/if}
      </div>
      
      {#if deletable || pinnable}
        <div class="thread-options">
          <button
            aria-label="options-button"
            id={`options-button-${thread.id}`}
            class="options-button"
            onclick={toggleOptionsMenu}
          >
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="20"
              height="20"
              viewBox="0 0 24 24"
            >
              <path
                fill="currentColor"
                d="M12 8c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2zm0 2c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2zm0 6c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2z"
              />
            </svg>
          </button>
          {#if showOptionsMenu}
            <div
              id={`options-menu-${thread.id}`}
              class="options-menu"
            >
              {#if deletable}
                <button onclick={deleteThread}>Delete</button>
              {/if}
              {#if pinnable}
                <button onclick={pinThread}>Pin</button>
              {/if}
            </div>
          {/if}
        </div>
      {/if}
    </div>
    <div class="thread-text">
      {thread.content}
    </div>

    {#if thread.medias && thread.medias.length > 0}
      <div class="thread-media" class:grid={thread.medias.length > 1}>
        {#each thread.medias as media, index (media)}
          {#if index < 4}
            {#if media.media_type.startsWith("Image") || media.media_type.startsWith("GIF")}
              <img
                src={media.media_url}
                alt="Thread media"
                class="thread-media-item"
              />
            {:else if media.media_type.startsWith("Video")}
              <video controls class="thread-media-item">
                {#key media.media_url} 
                  <source src={media.media_url} />
                {/key}
                <track
                  kind="captions"
                  src="captions.vtt"
                  srclang="en"
                  label="English"
                />
                Your browser does not support the video tag.
              </video>
            {/if}
          {/if}
        {/each}
      </div>
    {/if}

    {#if thread.categories && thread.categories.length > 0}
      <div class="thread-categories">
        {#each thread.categories as category (category)}
          <span class="category-tag">{category}</span>
        {/each}
      </div>
    {/if}

    <div class="thread-actions">
      <button
        type="button"
        class="thread-action comment"
      >
        <svg
          xmlns="http://www.w3.org/2000/svg"
          width="18"
          height="18"
          viewBox="0 0 24 24"
        >
          <path
            fill="currentColor"
            d="M1.751 10c0-4.42 3.584-8 8.005-8h4.366c4.49 0 8.129 3.64 8.129 8.13 0 2.96-1.607 5.68-4.196 7.11l-8.054 4.46v-3.69h-.067c-4.49.1-8.183-3.51-8.183-8.01zm8.005-6c-3.317 0-6.005 2.69-6.005 6 0 3.37 2.77 6.08 6.138 6.01l.351-.01h1.761v2.3l5.087-2.81c1.951-1.08 3.163-3.13 3.163-5.36 0-3.39-2.744-6.13-6.129-6.13H9.756z"
          />
        </svg>
        <span>{commentCount}</span>
      </button>
      <button
        type="button"
        class="thread-action repost"
        class:active={hasReposted}
        onclick={toggleRepost} 
      >
        <svg
          xmlns="http://www.w3.org/2000/svg"
          width="18"
          height="18"
          viewBox="0 0 24 24"
        >
          <path
            fill="currentColor"
            d="M4.5 3.88l4.432 4.14-1.364 1.46L5.5 7.55V16c0 1.1.896 2 2 2H13v2H7.5c-2.209 0-4-1.79-4-4V7.55L1.432 9.48.068 8.02 4.5 3.88zM16.5 6H11V4h5.5c2.209 0 4 1.79 4 4v8.45l2.068-1.93 1.364 1.46-4.432 4.14-4.432-4.14 1.364-1.46 2.068 1.93V8c0-1.1-.896-2-2-2z"
          />
        </svg>
        <span>{repostCount}</span>
      </button>
      <button
        type="button"
        class="thread-action like"
        class:active={hasLiked}
        onclick={toggleLike} 
      >
        <svg
          xmlns="http://www.w3.org/2000/svg"
          width="18"
          height="18"
          viewBox="0 0 24 24"
        >
         {#if hasLiked}
            <path fill="#E0245E" d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
         {:else}
           <path
            fill="currentColor"
            d="M16.697 5.5c-1.222-.06-2.679.51-3.89 2.16l-.805 1.09-.806-1.09C9.984 6.01 8.526 5.44 7.304 5.5c-1.243.07-2.349.78-2.91 1.91-.552 1.12-.633 2.78.479 4.82 1.074 1.97 3.257 4.27 7.129 6.61 3.87-2.34 6.052-4.64 7.126-6.61 1.111-2.04 1.03-3.7.477-4.82-.561-1.13-1.666-1.84-2.908-1.91zm4.187 7.69c-1.351 2.48-4.001 5.12-8.379 7.67l-.503.3-.504-.3c-4.379-2.55-7.029-5.19-8.382-7.67-1.36-2.5-1.41-4.86-.514-6.67.887-1.79 2.647-2.91 4.601-3.01 1.651-.09 3.368.56 4.798 2.01 1.429-1.45 3.146-2.1 4.796-2.01 1.954.1 3.714 1.22 4.601 3.01.896 1.81.846 4.17-.514 6.67z"
          />
         {/if}
        </svg>
        <span>{likeCount}</span>
      </button>
       <button
        type="button"
        class="thread-action bookmark"
        class:active={hasBookmarked}
        onclick={toggleBookmark} 
      >
        <svg
          xmlns="http://www.w3.org/2000/svg"
          width="18"
          height="18"
          viewBox="0 0 24 24"
        >
         {#if hasBookmarked}
           <path fill="#1DA1F2" d="M17 3H7c-1.1 0-2 .9-2 2v16l7-3 7 3V5c0-1.1-.9-2-2-2z"/>
         {:else}
           <path fill="currentColor" d="M17 3H7c-1.1 0-1.99.9-1.99 2L5 21l7-3 7 3V5c0-1.1-.9-2-2-2zm0 15l-5-2.18L7 18V5h10v13z"/>
         {/if}
        </svg>
      </button>
    </div>
  </div>
</div>

<style>
  .thread {
    display: flex;
    padding: 12px 16px;
    border-bottom: 1px solid var(--gray-color);
    transition: background-color 0.2s;
    cursor: pointer;
    position: relative; 
    padding-top: 30px; 
  }

  .thread:hover {
    background-color: var(--hover-overlay-color);
  }

  .ad-thread {
    background-color: var(--ad-bg-color);
  }

  .pinned-indicator {
    position: absolute;
    top: 8px;
    left: 52px;
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 12px;
    font-weight: 600;
    color: var(--secondary-text-color);
  }

  .pin-icon {
    stroke: var(--secondary-text-color);
  }

  .thread-avatar {
    margin-right: 12px;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
  }

  .thread-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .thread-content {
    flex-grow: 1;
    min-width: 0;
  }

  .thread-header {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    align-items: center;
    margin-bottom: 2px;
    position: relative;
  }

  .thread-user-info {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .thread-options {
    margin-left: auto;
  }

  .thread-name {
    font-weight: 700;
    color: var(--text-color);
  }

  .verified-icon {
    vertical-align: middle; 
    margin-left: 2px;
    flex-shrink: 0;
  }

  .thread-username,
  .thread-date {
    color: var(--gray-color);
  }

  .ad-tag {
    font-size: 12px;
    color: var(--primary-accent-color);
    background-color: var(--primary-accent-hover-color);
    padding: 2px 6px;
    border-radius: 4px;
    margin-left: 4px;
  }

  .thread-text {
    margin-bottom: 12px;
    word-wrap: break-word;
    color: var(--text-color);
    line-height: 1.4;
  }

  .thread-media {
    margin-bottom: 12px;
    border-radius: 16px;
    overflow: hidden;
    border: 1px solid var(--border-color);
  }

  .thread-media.grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 2px;
  }

  .thread-media-item {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
    min-height: 0;
    aspect-ratio: 16 / 9;
  }

  .thread-media:not(.grid) .thread-media-item {
    aspect-ratio: auto;
  }

  .thread-categories {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-bottom: 12px;
  }

  .category-tag {
    background-color: var(--gray-color);
    opacity: 70%;
    color: var(--dark-gray-color);
    padding: 3px 8px;
    border-radius: 8px;
    font-size: 12px;
    font-weight: 500;
  }

  .thread-actions {
    display: flex;
    justify-content: space-between;
    max-width: 425px;
  }

  .thread-action {
    display: flex;
    align-items: center;
    gap: 8px;
    background: transparent;
    border: none;
    color: var(--secondary-text-color);
    padding: 6px;
    border-radius: 9999px;
    cursor: pointer;
    font-size: 13px;
    transition: all 0.2s ease-in-out;
  }

  .thread-action svg {
    transition: transform 0.1s ease-in-out;
  }

  .thread-action:hover svg {
    transform: scale(1.1);
  }

  .thread-action.comment:hover {
    color: #1DA1F2; 
  }
  .thread-action.comment:hover {
     background-color: rgba(29, 161, 242, 0.1); 
  }

  .thread-action.repost:hover,
  .thread-action.repost.active {
    color: #17BF63;
  }
   .thread-action.repost:hover {
     background-color: rgba(23, 191, 99, 0.1); 
   }
  .thread-action.repost.active svg {
    fill: #17BF63; 
  }

  .thread-action.like:hover,
  .thread-action.like.active {
    color: #E0245E;
  }
   .thread-action.like:hover {
     background-color: "red"; 
   }
  .thread-action.like.active {
    color: #E0245E; 
  }

  .thread-action.bookmark:hover,
  .thread-action.bookmark.active {
    color: #1DA1F2;
  }
   .thread-action.bookmark:hover {
     background-color: rgba(29, 161, 242, 0.1); 
   }
   .thread-action.bookmark.active {
     color: #1DA1F2;
   }

  .options-button {
    background: transparent;
    border: none;
    cursor: pointer;
    padding: 4px;
    border-radius: 50%;
    color: var(--secondary-color);
  }

  .options-button:hover {
    background-color: var(--hover-overlay-color);
  }

  .options-menu {
    position: absolute;
    background-color: var(--primary-color);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
    z-index: 10;
    right: 32px;
    top: 0px;
  }

  .options-menu button {
    display: block;
    width: 100%;
    padding: 8px 16px;
    background: transparent;
    border: none;
    text-align: left;
    cursor: pointer;
    border-color: var(--secondary-color);
    color: var(--secondary-color);  
    transition: background-color 0.2s;
  }

  .options-menu button:hover {
    background-color: var(--light-gray-color);
  }
</style>
