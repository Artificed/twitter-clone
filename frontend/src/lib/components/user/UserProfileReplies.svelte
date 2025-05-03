<script lang="ts">
  import { onMount } from "svelte";
  import contentService from "$lib/api/services/content-service";
  import type { ThreadDisplay } from "$lib/api/dtos/content/response/thread-display";
  import { toastStore } from "$lib/stores/toastStore";
  import ThreadList from "$lib/components/home/ThreadList.svelte";
  import LoadingSkeleton from "$lib/components/home/LoadingSkeleton.svelte";

  let { userId }: { userId: string } = $props();

  let replies = $state<ThreadDisplay[]>([]);
  let isLoading = $state(true);
  let errorLoading = $state<string | null>(null);

  $effect(() => {
    if (userId) {
      loadUserReplies();
    }
  });

  async function loadUserReplies() {
    if (!userId) return;
    isLoading = true;
    errorLoading = null;
    replies = [];

    try {
      const response = await contentService.getUserReplies(userId);
      // await new Promise(r => setTimeout(r, 500));

      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        replies = response.payload.threads || [];
      } else {
        errorLoading = response.error || "Failed to load user replies.";
        toastStore.show("Error", errorLoading, "error");
      }
    } catch (e: unknown) {
      errorLoading = e instanceof Error ? e.message : "An unexpected error occurred.";
      toastStore.show("Error loading replies", errorLoading, "error");
    } finally {
      isLoading = false;
    }
  }

  async function loadMoreReplies() {
    console.log("Load more replies called (not implemented)");
  }

  const repliesEmptyMessage = {
    title: "No replies yet",
    description: "This user hasn't replied to any threads.",
  };
</script>

<div class="user-profile-tab-content">
  {#if isLoading}
     {#each Array(3) as _} <LoadingSkeleton /> {/each}
  {:else if errorLoading}
    <div class="error-message">
      <p>{errorLoading}</p>
      <button onclick={loadUserReplies}>Retry</button>
    </div>
  {:else}
    <ThreadList
      threads={replies}
      loading={false}
      hasMore={false}
      loadMore={loadMoreReplies}
      emptyMessage={repliesEmptyMessage}
      initialLoad={false}
      redirectToParent={true}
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
