<script lang="ts">
  import type { ThreadDisplay } from "../../api/dtos/content/response/thread-display";
  import { formatDate } from "../../utils/dateUtils";

  let { thread }: { thread: ThreadDisplay } = $props();

  const mediaCount = $derived(thread.medias?.length ?? 0);
  const mediaCountClass = $derived(() => {
    if (mediaCount === 1) return 'media-count-1';
    if (mediaCount === 2) return 'media-count-2';
    if (mediaCount === 3) return 'media-count-3';
    if (mediaCount >= 4) return 'media-count-4plus';
    return '';
  });
</script>

<div class="thread {thread.is_advertisement ? 'ad-thread' : ''}">
  <div class="thread-avatar">
    <img src={thread.user.profile_image_url} alt={thread.user.name} />
  </div>
  <div class="thread-content">
    <div class="thread-header">
      <span class="thread-name">{thread.user.name}</span>
      <span class="thread-username">@{thread.user.username}</span>
      <span class="thread-date">· {formatDate(thread.created_at)}</span>
      {#if thread.is_advertisement}
        <span class="ad-tag">Advertisement</span>
      {/if}
    </div>
    <div class="thread-text">
      {thread.content}
    </div>

    {#if thread.medias && thread.medias.length > 0}
      <div class="thread-media {mediaCountClass}">
        {#each thread.medias as media, i}
          {#if i < 4}
            {#if media.media_type.startsWith("Image") || media.media_type.startsWith("GIF")}
              <img
                src={media.media_url}
                alt="Thread media"
                class="thread-media-item"
              />
            {:else if media.media_type.startsWith("Iideo")}
              <video controls class="thread-media-item">
                <source src={media.media_url} type={media.media_type} />
                Your browser does not support the video tag.
              </video>
            {/if}
          {/if}
        {/each}
      </div>
    {/if}

    <div class="thread-actions">
      <button class="thread-action comment">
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
        <span>{thread.comment_count}</span>
      </button>
      <button class="thread-action repost">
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
        <span>{thread.repost_count}</span>
      </button>
      <button class="thread-action like">
        <svg
          xmlns="http://www.w3.org/2000/svg"
          width="18"
          height="18"
          viewBox="0 0 24 24"
        >
          <path
            fill="currentColor"
            d="M16.697 5.5c-1.222-.06-2.679.51-3.89 2.16l-.805 1.09-.806-1.09C9.984 6.01 8.526 5.44 7.304 5.5c-1.243.07-2.349.78-2.91 1.91-.552 1.12-.633 2.78.479 4.82 1.074 1.97 3.257 4.27 7.129 6.61 3.87-2.34 6.052-4.64 7.126-6.61 1.111-2.04 1.03-3.7.477-4.82-.561-1.13-1.666-1.84-2.908-1.91zm4.187 7.69c-1.351 2.48-4.001 5.12-8.379 7.67l-.503.3-.504-.3c-4.379-2.55-7.029-5.19-8.382-7.67-1.36-2.5-1.41-4.86-.514-6.67.887-1.79 2.647-2.91 4.601-3.01 1.651-.09 3.368.56 4.798 2.01 1.429-1.45 3.146-2.1 4.796-2.01 1.954.1 3.714 1.22 4.601 3.01.896 1.81.846 4.17-.514 6.67z"
          />
        </svg>
        <span>{thread.like_count}</span>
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
  }

  .thread:hover {
    background-color: var(--hover-overlay-color);
  }

  .ad-thread {
    background-color: var(--ad-bg-color);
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
  }

  .thread-name {
    font-weight: 700;
    color: var(--text-color);
  }

  .thread-username,
  .thread-date {
    color: var(--secondary-text-color);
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
    display: grid;
    gap: 2px;
  }

  .media-count-1 {
    grid-template-columns: 1fr;
    aspect-ratio: 16 / 9;
  }

  .media-count-2 { 
    grid-template-columns: 1fr 1fr;
    aspect-ratio: 16 / 9; 
  }

  .media-count-3 { 
    grid-template-columns: 1fr 1fr;
    grid-template-rows: auto auto; 
    aspect-ratio: 16 / 9; 
  }

  .media-count-3 .thread-media-item:first-child {
    grid-column: span 2;
    grid-row: 1;
    aspect-ratio: 16 / 9; 
  }
   .media-count-3 .thread-media-item:nth-child(2) {
    grid-column: 1;
    grid-row: 2;
    aspect-ratio: 1 / 1; 
  }
   .media-count-3 .thread-media-item:nth-child(3) {
    grid-column: 2;
    grid-row: 2;
    aspect-ratio: 1 / 1; 
  }

  .media-count-4plus { 
    grid-template-columns: 1fr 1fr;
    grid-template-rows: auto auto; 
    aspect-ratio: 1 / 1; 
  }

   .media-count-4plus .thread-media-item {
     aspect-ratio: 1 / 1;
   }


  .thread-media-item {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
    background-color: var(--skeleton-base-color);
    min-height: 0;
  }

  .thread-media-item video {
      width: 100%;
      height: 100%;
      object-fit: cover;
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
    color: var(--primary-accent-color);
    background-color: var(--primary-accent-hover-color);
  }

  .thread-action.repost:hover {
    color: var(--repost-color);
    background-color: var(--repost-hover-color);
  }

  .thread-action.like:hover {
    color: var(--like-color);
    background-color: var(--like-hover-color);
  }
</style>
