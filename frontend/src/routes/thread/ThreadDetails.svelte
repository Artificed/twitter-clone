<script lang="ts">
  import { onMount } from "svelte";
  import contentService from "$lib/api/services/content-service";
  import type { ThreadDisplay } from "$lib/api/dtos/content/response/thread-display";
  import { toastStore } from "$lib/stores/toastStore";
  import ThreadItem from "$lib/components/home/ThreadItem.svelte";
  import ThreadForm from "$lib/components/home/ThreadForm.svelte";
  import LoadingSkeleton from "$lib/components/home/LoadingSkeleton.svelte";
  import ThreadList from "$lib/components/home/ThreadList.svelte";
    import authService from "$lib/api/services/auth-service";

  const props = $props();

  let parentThread = $state<ThreadDisplay | null>(null);
  let replies = $state<ThreadDisplay[]>([]);
  let isLoading = $state(true);
  let errorLoading = $state<string | null>(null);

  let replyPage = $state(1);
  let replyHasMore = $state(false); 
  let replyLoading = $state(false);

  onMount(async () => {
    const status = await authService.checkAuthStatus();
    if (status.isAuthenticated == false) {
      authService.logout();
    }
  });

  $effect(() => {
    if (props.threadId) {
      loadThreadDetails();
    }
  });

  async function loadThreadDetails() {
    if (!props.threadId) return;
    isLoading = true;
    errorLoading = null;
    parentThread = null;
    replies = [];

    try {
      const response = await contentService.getThreadDetails(props.threadId);
      await new Promise(r => setTimeout(r, 500)); 

      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        parentThread = response.payload.thread;
        replies = response.payload.replies || [];
      } else {
        errorLoading = response.error || "Failed to load thread details.";
        toastStore.show("Error", errorLoading, "error");
      }
    } catch (e: unknown) {
      errorLoading = e instanceof Error ? e.message : "An unexpected error occurred.";
      toastStore.show("Error loading thread", errorLoading, "error");
    } finally {
      isLoading = false;
    }
  }

  async function loadMoreReplies() {
    if (!props.threadId || replyLoading || !replyHasMore) return;
    console.log("Load more replies called (not implemented)");
  }

  const replyEmptyMessage = {
    title: "No replies yet",
    description: "Be the first one to reply!",
  };

</script>

<div class="thread-detail-container">
  {#if isLoading}
    <div class="loading-container">
       {#each Array(1) as _} <LoadingSkeleton /> {/each}
    </div>
  {:else if errorLoading}
    <div class="error-message">
      <h2>Error Loading Thread</h2>
      <p>{errorLoading}</p>
      <button onclick={loadThreadDetails}>Retry</button>
    </div>
  {:else if parentThread}
    <div class="parent-thread-section">
      <ThreadItem thread={parentThread} />
    </div>

    <div class="reply-form-section">
       <ThreadForm parentThreadId={parentThread.id} />
    </div>

    <div class="replies-section">
       <h2 class="replies-header">Replies</h2>
       <ThreadList
         threads={replies}
         loading={replyLoading}
         hasMore={replyHasMore}
         loadMore={loadMoreReplies}
         emptyMessage={replyEmptyMessage}
         initialLoad={false}
       />
    </div>

  {:else}
     <div class="not-found">
       <h2>Thread Not Found</h2>
       <p>The thread you are looking for does not exist or could not be loaded.</p>
     </div>
  {/if}
</div>

<style>
  .thread-detail-container {
    max-width: 1000px;
    width: 100%;
    margin: 0 auto;
    background-color: var(--bg-color);
    color: var(--text-color);
    border-left: 1px solid var(--border-color);
    border-right: 1px solid var(--border-color);
    min-height: 100vh;
    display: flex;
    flex-direction: column;
  }

  .loading-container,
  .error-message,
  .not-found {
    padding: 48px 16px;
    text-align: center;
  }

  .error-message h2, .not-found h2 {
     font-size: 1.5rem;
     font-weight: bold;
     color: var(--text-color);
     margin-bottom: 8px;
  }
   .error-message p, .not-found p {
     font-size: 1rem;
     color: var(--secondary-text-color);
     margin-bottom: 16px;
   }
   .error-message button {
     padding: 8px 16px;
     background-color: var(--primary-accent-color);
     color: white;
     border: none;
     border-radius: 999px;
     cursor: pointer;
     font-weight: bold;
   }
   .error-message button:hover {
      background-color: var(--primary-accent-hover-color);
   }


  .parent-thread-section {
    border-bottom: 1px solid var(--border-color);
  }

  .parent-thread-section :global(.thread) {
     border-bottom: none;
  }

  .reply-form-section {
    border-bottom: 10px solid var(--border-color); 
  }

  .replies-section {
    width: 100%;
  }

  .replies-header {
     font-size: 1.2rem;
     font-weight: bold;
     padding: 16px;
     border-bottom: 1px solid var(--border-color);
     color: var(--text-color);
  }

</style>