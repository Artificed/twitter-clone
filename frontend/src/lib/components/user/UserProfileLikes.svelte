<script lang="ts">
  import { onMount } from "svelte";
  import contentService from "$lib/api/services/content-service";
  import type { ThreadDisplay } from "$lib/api/dtos/content/response/thread-display";
  import { toastStore } from "$lib/stores/toastStore";
  import ThreadList from "$lib/components/home/ThreadList.svelte";
  import LoadingSkeleton from "$lib/components/home/LoadingSkeleton.svelte";

  let { userId }: { userId: string } = $props();

  let likedThreads = $state<ThreadDisplay[]>([]);
  let isLoading = $state(true);
  let errorLoading = $state<string | null>(null);

  $effect(() => {
    if (userId) {
      loadUserLikedThreads();
    }
  });

  async function loadUserLikedThreads() {
    if (!userId) return;
    isLoading = true;
    errorLoading = null;
    likedThreads = [];

    try {
      const response = await contentService.getUserLikedThreads(userId);
      // await new Promise(r => setTimeout(r, 500));

      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        likedThreads = response.payload.threads || [];
      } else {
        errorLoading = response.error || "Failed to load liked threads.";
        toastStore.show("Error", errorLoading, "error");
      }
    } catch (e: unknown) {
      errorLoading = e instanceof Error ? e.message : "An unexpected error occurred.";
      toastStore.show("Error loading liked threads", errorLoading, "error");
    } finally {
      isLoading = false;
    }
  }

  async function loadMoreLikedThreads() {
    console.log("Load more liked threads called (not implemented)");
  }

  const likesEmptyMessage = {
    title: "No likes yet",
    description: "This user hasn't liked any threads.",
  };
</script>

<div class="user-profile-tab-content">
  {#if isLoading}
     {#each Array(3) as _} <LoadingSkeleton /> {/each}
  {:else if errorLoading}
    <div class="error-message">
      <p>{errorLoading}</p>
      <button onclick={loadUserLikedThreads}>Retry</button>
    </div>
  {:else}
    <ThreadList
      threads={likedThreads}
      loading={false}
      hasMore={false}
      loadMore={loadMoreLikedThreads}
      emptyMessage={likesEmptyMessage}
      initialLoad={false}
    />
  {/if}
</div>

<style>
  .user-profile-tab-content {
    width: 100%;
  }
   .error-message {
    padding: 20px;
    text-align: center;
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
</style>
