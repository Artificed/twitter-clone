<script lang="ts">
  import { onMount } from "svelte";
  import type { ThreadDisplay } from "../../api/dtos/content/response/thread-display";
  import ThreadItem from "./ThreadItem.svelte";
  import LoadingSkeleton from "./LoadingSkeleton.svelte";
  import { JwtUtil } from "$lib/utils/jwt";

  function getUserId() {
    try {
      const token = localStorage.getItem('access_token');
      return token ? JwtUtil.getUserId(token) : null;
    } catch (error) {
      console.warn("Could not get user ID from token", error);
      return null;
    }
  }
  
  let currentUserId = getUserId();
  const isInProfilePage = window.location.pathname.includes('/profile');

  let {
    threads,
    loading,
    hasMore,
    loadMore,
    emptyMessage,
    initialLoad = false,
    redirectToParent = false 
  }: {
    threads: ThreadDisplay[];
    loading: boolean;
    hasMore: boolean;
    loadMore: () => Promise<void>;
    emptyMessage: { title: string; description: string };
    initialLoad?: boolean;
    pinnable?: boolean;
    redirectToParent?: boolean; 
  } = $props();

  const showInitialLoad = $derived(initialLoad);
  const showEmptyState = $derived(
    !initialLoad && threads.length === 0 && !loading,
  );

  let loadingTrigger: HTMLElement | null = null;
  let observer: IntersectionObserver | null = null;

  function setupInfiniteScroll() {
    if (observer) {
      observer.disconnect();
    }

    observer = new IntersectionObserver(
      (entries) => {
        const target = entries[0];

        if (target.isIntersecting && !loading && hasMore) {
          loadMore();
        }
      },
      {
        root: null,
        rootMargin: "200px",
        threshold: 0.1,
      },
    );

    if (loadingTrigger) {
      observer.observe(loadingTrigger);
    }
  }

  onMount(() => {
    const timeoutId = setTimeout(() => {
      loadingTrigger = document.getElementById("loading-trigger");
      if (loadingTrigger) {
        setupInfiniteScroll();
      } else {
        //
      }
    }, 100);

    return () => {
      clearTimeout(timeoutId);
      if (observer && loadingTrigger) {
        observer.unobserve(loadingTrigger);
      }
      observer?.disconnect();
    };
  });

  $effect(() => {
    console.log(
      "[ThreadList] $effect triggered. Threads count:",
      threads?.length ?? 0,
      "HasMore:",
      hasMore,
    );
    if (!loadingTrigger) {
      loadingTrigger = document.getElementById("loading-trigger");
    }
    if (loadingTrigger) {
      setupInfiniteScroll();
    } else if (!hasMore && observer) {
      observer.disconnect();
    }
  });
</script>

<div class="thread-list">
  {#if showInitialLoad}
    {#each Array(5) as _, i (i)}
      <LoadingSkeleton />
    {/each}
  {:else if showEmptyState}
    <div class="empty-state">
      <h2>{emptyMessage.title}</h2>
      <p>{emptyMessage.description}</p>
    </div>
  {:else}
    {#each threads as thread (thread.id)}
      <ThreadItem 
        thread={thread} 
        deletable={thread.user.id === currentUserId} 
        pinnable={isInProfilePage} 
        redirectToParent={redirectToParent} 
      />
    {/each}

    {#if loading}
      {#each Array(3) as _}
        <LoadingSkeleton />
      {/each}
    {/if}

    {#if hasMore}
      <div id="loading-trigger" class="loading-trigger"></div>
    {/if}
  {/if}
</div>

<style>
  .thread-list {
    display: flex;
    flex-direction: column;
  }

  .loading-trigger {
    height: 50px;
    margin: 16px 0;
  }

  .empty-state {
    padding: 48px 16px;
    text-align: center;
    color: var(--secondary-text-color);
    border-bottom: 1px solid var(--border-color);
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
</style>
