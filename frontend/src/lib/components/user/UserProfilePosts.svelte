<script lang="ts">
  import { onMount } from "svelte";
  import contentService from "$lib/api/services/content-service";
  import type { ThreadDisplay } from "$lib/api/dtos/content/response/thread-display";
  import { toastStore } from "$lib/stores/toastStore";
  import ThreadList from "$lib/components/home/ThreadList.svelte";
  import LoadingSkeleton from "$lib/components/home/LoadingSkeleton.svelte";
    import { JwtUtil } from "$lib/utils/jwt";

  let { userId }: { userId: string } = $props();
  
  let currentUserID = $state<string | null>(null);

  let posts = $state<ThreadDisplay[]>([]);
  let isLoading = $state(true);
  let errorLoading = $state<string | null>(null);

  $effect(() => {
    if (userId) {
      loadUserPosts();
      getCurrentUserID();
    }
  });
  
  async function getCurrentUserID() {
    const token = localStorage.getItem("access_token");
    currentUserID = JwtUtil.getUserId(token);  
  }

  async function loadUserPosts() {
    if (!userId) return;
    isLoading = true;
    errorLoading = null;
    posts = [];

    try {
      const response = await contentService.getUserPosts(userId);
      await new Promise(r => setTimeout(r, 200));

      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        posts = response.payload.threads || [];
      } else {
        errorLoading = response.error || "Failed to load user posts.";
        toastStore.show("Error", errorLoading, "error");
      }
    } catch (e: unknown) {
      errorLoading = e instanceof Error ? e.message : "An unexpected error occurred.";
      toastStore.show("Error loading posts", errorLoading, "error");
    } finally {
      isLoading = false;
    }
  }

  // Placeholder for loadMore if pagination is added later
  async function loadMorePosts() {
    console.log("Load more posts called (not implemented)");
  }

  const postsEmptyMessage = {
    title: "No posts yet",
    description: "This user hasn't posted anything.",
  };
</script>

<div class="user-profile-tab-content">
  {#if isLoading}
    {#each Array(3) as _} <LoadingSkeleton /> {/each}
  {:else if errorLoading}
    <div class="error-message">
      <p>{errorLoading}</p>
      <button onclick={loadUserPosts}>Retry</button>
    </div>
  {:else}
    <ThreadList
      threads={posts}
      loading={false} 
      hasMore={false} 
      loadMore={loadMorePosts}
      emptyMessage={postsEmptyMessage}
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
