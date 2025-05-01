<script lang="ts">
  import { onMount } from "svelte";
  import type { ThreadDisplay } from "../../api/dtos/content/response/thread-display";
  import ThreadItem from "./ThreadItem.svelte";
  import LoadingSkeleton from "./LoadingSkeleton.svelte";

  let {
    threads,
    loading,
    hasMore,
    loadMore,
    emptyMessage,
    initialLoad = false,
  }: {
    threads: ThreadDisplay[];
    loading: boolean;
    hasMore: boolean;
    loadMore: () => Promise<void>;
    emptyMessage: { title: string; description: string };
    initialLoad?: boolean;
  } = $props();

  // Log received props
  console.log("[ThreadList] Received Props:", {
    threads,
    loading,
    hasMore,
    initialLoad,
    threadCount: threads?.length ?? 0,
  });

  // Calculate rendering conditions using $derived
  const showInitialLoad = $derived(initialLoad);
  const showEmptyState = $derived(!initialLoad && threads.length === 0 && !loading);
  const showThreads = $derived(!initialLoad && threads.length > 0);
  const showLoadingMore = $derived(loading && !initialLoad);
  const showLoadTrigger = $derived(hasMore && !initialLoad);

  // Log derived conditions whenever they change
  $effect(() => {
    console.log("[ThreadList] Rendering Conditions:", {
      showInitialLoad,
      showEmptyState,
      showThreads,
      showLoadingMore,
      showLoadTrigger,
    });
  });


  let loadingTrigger: HTMLElement | null = null;
  let observer: IntersectionObserver | null = null;

  function setupInfiniteScroll() {
    if (observer) {
        console.log("[ThreadList] Disconnecting previous observer");
        observer.disconnect();
    }

    observer = new IntersectionObserver(
      (entries) => {
        const target = entries[0];
        // Log intersection details
        console.log("[ThreadList] IntersectionObserver triggered:", {
            isIntersecting: target.isIntersecting,
            intersectionRatio: target.intersectionRatio,
            loading: loading, // Current loading state
            hasMore: hasMore, // Current hasMore state
        });

        if (target.isIntersecting && !loading && hasMore) {
          console.log("[ThreadList] Conditions met, calling loadMore()");
          loadMore();
        } else if (target.isIntersecting && loading) {
            console.log("[ThreadList] Intersecting but already loading.");
        } else if (target.isIntersecting && !hasMore) {
            console.log("[ThreadList] Intersecting but no more data (hasMore is false).");
        }
      },
      {
        root: null, // Use the viewport as the root
        rootMargin: "200px", // Trigger when 200px away from viewport edge
        threshold: 0.1, // Trigger when 10% of the element is visible within the root+margin
      },
    );

    if (loadingTrigger) {
      console.log("[ThreadList] Observing loading trigger element:", loadingTrigger);
      observer.observe(loadingTrigger);
    } else {
        console.log("[ThreadList] loadingTrigger element not found yet for observer.");
    }
  }

  onMount(() => {
    console.log("[ThreadList] onMount: Setting up initial observer.");
    // Delay setup slightly to ensure the trigger element is in the DOM
    const timeoutId = setTimeout(() => {
      loadingTrigger = document.getElementById("loading-trigger");
      if (loadingTrigger) {
        setupInfiniteScroll();
      } else {
        console.log("[ThreadList] onMount: loading-trigger not found after delay.");
      }
    }, 100); // Keep delay short

    return () => {
      clearTimeout(timeoutId);
      if (observer && loadingTrigger) {
        console.log("[ThreadList] Unobserving loading trigger on unmount.");
        observer.unobserve(loadingTrigger);
      }
      console.log("[ThreadList] Disconnecting observer on unmount.");
      observer?.disconnect();
    };
  });

  // Re-setup observer when threads change OR hasMore changes OR loadingTrigger appears
  $effect(() => {
    console.log("[ThreadList] $effect triggered. Threads count:", threads?.length ?? 0, "HasMore:", hasMore);
    // Ensure the trigger element exists before setting up
    if (!loadingTrigger) {
        loadingTrigger = document.getElementById("loading-trigger");
    }
    // Only setup if the trigger exists (which depends on hasMore)
    if (loadingTrigger) {
        console.log("[ThreadList] $effect: Re-setting up observer as trigger exists.");
        setupInfiniteScroll();
    } else if (!hasMore && observer) {
        // If there's no more data, disconnect the observer
        console.log("[ThreadList] $effect: No more data, disconnecting observer.");
        observer.disconnect();
    }
  });

</script>

<div class="thread-list">

  {#if showInitialLoad}
    <!-- Initial Loading Skeletons -->
    {#each Array(5) as _}
      <LoadingSkeleton />
    {/each}
  {:else if showEmptyState}
    <div class="empty-state">
      <h2>{emptyMessage.title}</h2>
      <p>{emptyMessage.description}</p>
    </div>
  {:else} <!-- Corresponds to showThreads being true -->
    {#each threads as thread (thread.id)}
      <script> // Keep this log for debugging individual item rendering
        console.log("[ThreadList] Rendering ThreadItem for thread ID:", thread.id);
      </script>
      <ThreadItem {thread} />
    {/each}

    <!-- Loading indicator for subsequent loads -->
    {#if showLoadingMore}
      {#each Array(3) as _}
        <LoadingSkeleton />
      {/each}
    {/if}

    <!-- Invisible trigger element for infinite scroll -->
    {#if showLoadTrigger}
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
    height: 50px; /* Give it some height to ensure intersection */
    margin: 16px 0;
    /* visibility: hidden; */ /* Can be hidden, but needs layout space */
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
