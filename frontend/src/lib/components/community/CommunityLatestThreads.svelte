<script lang="ts">
  import { onMount } from "svelte";
  import contentService from "$lib/api/services/content-service";
  import type { ThreadDisplay } from "$lib/api/dtos/content/response/thread-display.d";
  import ThreadItem from "$lib/components/home/ThreadItem.svelte";
  import LoadingSpinner from "../ui/LoadingSpinner.svelte";

  let { communityId } = $props<{ communityId: string }>();

  let threads = $state<ThreadDisplay[]>([]);
  let isLoading = $state(true);
  let error = $state("");
  
  onMount(async () => {
    await loadLatestThreads();
  });
  
  async function loadLatestThreads() {
    try {
      isLoading = true;
      error = "";
      
      const response = await contentService.getLatestCommunityThreads({
        community_id: communityId
      });

      console.log(response)
      
      if (response.statusCode === 200) {
        threads = response.payload.threads;
      } else {
        error = `Failed to load latest threads: ${response.error}`;
      }
    } catch (e) {
      console.error("Error loading latest threads:", e);
      error = "Failed to load latest threads. Please try again.";
    } finally {
      isLoading = false;
    }
  }
</script>

<div class="latest-threads-section">
  <h2 class="section-title">Latest Threads</h2>
  
  {#if isLoading}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else if error}
    <div class="error-message">{error}</div>
  {:else if threads.length === 0}
    <div class="empty-state">No threads found in this community yet</div>
  {:else}
    <div class="threads-list">
      {#each threads as thread}
        <ThreadItem {thread} redirectToParent={true} />
      {/each}
    </div>
  {/if}
</div>

<style>
  .latest-threads-section {
    width: 100%;
    background-color: var(--bg-color);
  }
  
  .section-title {
    font-size: 20px;
    font-weight: 700;
    margin-bottom: 16px;
    padding: 0 16px;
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
  
  .threads-list {
    display: flex;
    flex-direction: column;
    gap: 1px;
    background-color: var(--border-color);
    border-radius: 16px;
    overflow: hidden;
  }
  
  .threads-list > :global(*) {
    background-color: var(--bg-color);
  }
</style>