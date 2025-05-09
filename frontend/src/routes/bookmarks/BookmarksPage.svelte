<script lang="ts">
  import { onMount } from "svelte";
  import contentService from "$lib/api/services/content-service";
  import type { ThreadDisplay } from "$lib/api/dtos/content/response/thread-display";
  import { toastStore } from "$lib/stores/toastStore";
  import { JwtUtil } from "$lib/utils/jwt";
  import SearchBar from "$lib/components/bookmarks/SearchBar.svelte";
  import ThreadList from "$lib/components/home/ThreadList.svelte";
    import { navigate } from "svelte-routing";

  let bookmarkedThreads: ThreadDisplay[] = $state([]);
  let isLoading = $state(true);
  let searchQuery = $state("");
  let userId: string | null = $state(null);
  let isAuthenticated = $state(false); 

  const threadListEmptyMessage = { title: "No Bookmarks", description: "You have not bookmarked any threads." };

  onMount(async () => {
    const accessToken = localStorage.getItem("access_token");
    if (accessToken) {
      userId = JwtUtil.getUserId(accessToken);
    } else {
      navigate('/login')
    }

    if (userId){ 
      try {
        const response = await contentService.getUserBookmarkedThreads({ user_id: userId });
        if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
          bookmarkedThreads = response.payload.threads || [];
        } else {
          toastStore.show(
            "Error!",
            `Failed to fetch bookmarked threads: ${response.error || "Unknown error"}`,
            "error",
          );
        }
      } catch (e: unknown) {
        if (e instanceof Error) {
          toastStore.show(
            "Error!",
            `Failed to fetch bookmarked threads: ${e.message || "Exception occurred"}`,
            "error",
          );
        } else {
          toastStore.show(
            "Error!",
            "An unexpected error occurred while fetching bookmarked threads.",
            "error",
          );
        }
      } finally {
        isLoading = false;
      }
    } else {
        isLoading = false;
        isAuthenticated = false; 
        toastStore.show("Error", "User identifier could not be determined.", "error");
    }
  });

  const filteredThreads = $derived(() => {
    if (!searchQuery.trim()) {
      return bookmarkedThreads;
    }
    const lowerCaseQuery = searchQuery.toLowerCase();
    return bookmarkedThreads.filter((thread) =>
      thread.content?.toLowerCase().includes(lowerCaseQuery) ||
      thread.user?.name?.toLowerCase().includes(lowerCaseQuery) ||
      thread.user?.username?.toLowerCase().includes(lowerCaseQuery) ||
      (thread.hashtags && thread.hashtags.some(h => h.text.toLowerCase().includes(lowerCaseQuery)))
    );
  });
</script>

<div class="bookmarks-page-container">
    <SearchBar bind:searchQuery />
    {#if isLoading}
      <p class="loading-message">Loading your bookmarked threads...</p>
    {:else if filteredThreads().length === 0}
      {#if searchQuery}
        <p class="empty-message">No bookmarked threads match your search.</p>
      {:else}
        <p class="empty-message">You haven't bookmarked any threads yet.</p> 
      {/if}
    {:else}
      <ThreadList
        threads={filteredThreads()}
        loading={false} 
        hasMore={false} 
        loadMore={() => Promise.resolve()} 
        emptyMessage={threadListEmptyMessage} 
      />
    {/if}
</div>

<style>
  .bookmarks-page-container {
    margin: 0 auto;
    color: var(--text-color);
  }

  .loading-message,
  .empty-message {
    text-align: center;
    font-size: 1rem;
    color: var(--gray-color); 
    margin-top: 2rem;
    padding: 1rem;
    background-color: var(--light-gray-muted-color); 
    border-radius: var(--rounded-border-radius);
  }

  :global(.thread-list-container) {
    margin-top: 1rem;
  }
</style>