<script lang="ts">
  import { onMount } from "svelte";
  import contentService from "../../lib/api/services/content-service";
  import type { ThreadDisplay } from "../../lib/api/dtos/content/response/thread-display";
  import { toastStore } from "../../lib/stores/toastStore";
  import ThreadForm from "../../lib/components/home/ThreadForm.svelte";
  import ThreadList from "../../lib/components/home/ThreadList.svelte";

  // Tab selection
  let activeTab = $state<"for-you" | "following">("for-you");

  // Thread data stores
  let forYouThreads = $state<ThreadDisplay[]>([]);
  let followingThreads = $state<ThreadDisplay[]>([]);

  let forYouPage = $state(1);
  let followingPage = $state(1);
  let forYouHasMore = $state(true);
  let followingHasMore = $state(true);

  let forYouLoading = $state(false);
  let followingLoading = $state(false);
  let initialLoadForYou = $state(true);
  let initialLoadFollowing = $state(true); 

  const LIMIT = 5; 

  onMount(() => {
    loadForYouThreads();
  });

  // Function to load "For You" threads
  async function loadForYouThreads() {
    if (!forYouHasMore || forYouLoading) return;

    console.log("Attempting to load 'For You' threads, page:", forYouPage);
    forYouLoading = true;

    try {
      const response = await contentService.getThreadDisplays({
        page: forYouPage,
        limit: LIMIT,
        // No filter needed for 'for-you' assumed
      });

      console.log("API Response for 'For You':", response);

      if (response.statusCode >= 200 && response.statusCode < 300) {
        const data = response.payload;
        console.log("API Payload for 'For You':", data);

        if (data && data.threads && data.threads.length > 0) {
          console.log(`Adding ${data.threads.length} new 'For You' threads.`);
          forYouThreads = [...forYouThreads, ...data.threads]; // Use data.threads directly
          forYouHasMore = data.has_more_data;
          forYouPage++;
        } else {
          console.log("'For You' API returned no threads or empty array.");
          forYouHasMore = false;
        }
      } else {
        console.error("'For You' API call failed with status:", response.statusCode, "Error:", response.error);
        forYouHasMore = false;
        toastStore.show(
          "Error",
          `Failed to load 'For You' threads: ${response.error}`,
          "error",
        );
      }
    } catch (error) {
      console.error("Error fetching For You threads:", error);
      toastStore.show(
        "Error",
        "Failed to load 'For You' threads. Please try again.",
        "error",
      );
      forYouHasMore = false; // Stop trying if there's an error
    } finally {
      forYouLoading = false;
      initialLoadForYou = false;
      console.log("'For You' loading finished. Loading:", forYouLoading, "InitialLoad:", initialLoadForYou, "HasMore:", forYouHasMore);
    }
  }

  // Function to load "Following" threads
  async function loadFollowingThreads() {
    if (!followingHasMore || followingLoading) return;

    followingLoading = true;

    try {
      // TODO: Update API call if 'following' requires different endpoint/params
      const response = await contentService.getThreadDisplays({
        page: followingPage,
        limit: LIMIT,
        // filter: 'following' // Remove placeholder filter
      });

      if (response.statusCode >= 200 && response.statusCode < 300) {
        const data = response.payload;

        if (data && data.threads && data.threads.length > 0) {
          followingThreads = [...followingThreads, ...data.threads]; 
          followingHasMore = data.has_more_data;
          followingPage++;
        } else {
          followingHasMore = false;
        }
      } else {
        followingHasMore = false;
        toastStore.show(
          "Error",
          `Failed to load 'Following' threads: ${response.error}`,
          "error",
        );
      }
    } catch (error) {
      console.error("Error fetching Following threads:", error);
      toastStore.show(
        "Error",
        "Failed to load 'Following' threads. Please try again.",
        "error",
      );
      followingHasMore = false; // Stop trying if there's an error
    } finally {
      followingLoading = false;
      initialLoadFollowing = false;
    }
  }

  // Function to switch between "For You" and "Following" tabs
  function switchTab(tab: "for-you" | "following") {
    if (tab === activeTab) return;

    activeTab = tab;

    // Load threads for the selected tab if it's the first time viewing it and no data exists
    if (tab === "following" && followingThreads.length === 0 && initialLoadFollowing) {
      loadFollowingThreads();
    }
  }

  const forYouEmptyMessage = {
    title: "Welcome to your feed!",
    description: "Threads from people you follow and recommendations will show up here.",
  };

  const followingEmptyMessage = {
    title: "Find people to follow",
    description: "Once you follow accounts, their threads will appear here.",
  };

</script>

<div class="home-container">
  <!-- Tab Navigation -->
  <div class="tabs">
    <button
      class="tab-button {activeTab === 'for-you' ? 'active' : ''}"
      onclick={() => switchTab("for-you")}
    >
      For you
    </button>
    <button
      class="tab-button {activeTab === 'following' ? 'active' : ''}"
      onclick={() => switchTab("following")} 
    >
      Following
    </button>
  </div>

  <!-- Create New Thread Form -->
  <ThreadForm />

  <!-- Thread Feed -->
  <div class="threads">
    {#if activeTab === "for-you"}
      <ThreadList
        threads={forYouThreads}
        loading={forYouLoading}
        hasMore={forYouHasMore}
        loadMore={loadForYouThreads}
        emptyMessage={forYouEmptyMessage}
        initialLoad={initialLoadForYou}
      />
    {:else if activeTab === "following"}
      <ThreadList
        threads={followingThreads}
        loading={followingLoading}
        hasMore={followingHasMore}
        loadMore={loadFollowingThreads}
        emptyMessage={followingEmptyMessage}
        initialLoad={initialLoadFollowing}
      />
    {/if}
  </div>
</div>

<style>
  /* Home container styles */
  .home-container {
    max-width: 600px; /* Standard width for main content column */
    width: 100%;
    margin: 0 auto;
    background-color: var(--bg-color); /* Set background color */
    color: var(--text-color);
    border-left: 1px solid var(--border-color);
    border-right: 1px solid var(--border-color);
    min-height: 100vh; /* Ensure it takes full height */
  }

  /* Tab styles */
  .tabs {
    display: flex;
    border-bottom: 1px solid var(--gray-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-color-transparent); 
    backdrop-filter: blur(12px); 
    z-index: 10; 
  }

  .tab-button {
    flex: 1;
    padding: 16px 0;
    background: transparent;
    border: none;
    color: var(--secondary-text-color); /* Dimmer color for inactive tabs */
    font-size: 15px;
    font-weight: 600;
    position: relative;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .tab-button:hover {
    background-color: var(--hover-overlay-color); /* Subtle hover effect */
  }

  .tab-button.active {
    color: var(--text-color); /* Brighter color for active tab */
    font-weight: 700;
  }

  .tab-button.active::after {
    content: "";
    position: absolute;
    bottom: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 56px;
    height: 4px;
    background-color: var(--primary-accent-color); /* Use accent color */
    border-radius: 9999px;
  }

  /* Thread feed styles */
  .threads {
    display: flex;
    flex-direction: column;
  }

</style>
