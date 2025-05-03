<script lang="ts">
  import { onMount } from "svelte";
  import contentService from "../../lib/api/services/content-service";
  import type { ThreadDisplay } from "../../lib/api/dtos/content/response/thread-display";
  import { toastStore } from "../../lib/stores/toastStore";
  import ThreadForm from "../../lib/components/home/ThreadForm.svelte";
  import ThreadList from "../../lib/components/home/ThreadList.svelte";
  import authService from "$lib/api/services/auth-service";

  let activeTab = $state<"for-you" | "following">("for-you");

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

  onMount(async () => {
    const status = await authService.checkAuthStatus();
    if (status.isAuthenticated == false) {
      authService.logout();
    }

    loadForYouThreads();
  });

  async function loadForYouThreads() {
    if (!forYouHasMore || forYouLoading) return;
    forYouLoading = true;

    try {
      const response = await contentService.getThreadDisplays({
        page: forYouPage,
        limit: LIMIT,
      });

      console.log(response)

      await new Promise((r) => setTimeout(r, 1000));

      if (response.statusCode >= 200 && response.statusCode < 300) {
        const data = response.payload;
        if (data && data.threads && data.threads.length > 0) {
          forYouThreads = [...forYouThreads, ...data.threads];
          forYouHasMore = data.has_more_data;
          forYouPage++;
        } else {
          forYouHasMore = false;
        }
      } else {
        forYouHasMore = false;
        toastStore.show(
          "Error",
          `Failed to load 'For You' threads: ${response.error}`,
          "error",
        );
      }
    } catch (e) {
      forYouHasMore = false;
      toastStore.show("Error", e, "error");
    } finally {
      forYouLoading = false;
      initialLoadForYou = false;
    }
  }

  async function loadFollowingThreads() {
    if (!followingHasMore || followingLoading) return;

    followingLoading = true;

    try {
      const response = await contentService.getThreadDisplays({
        page: followingPage,
        limit: LIMIT,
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
      if (error instanceof Error) {
        toastStore.show("Error", error.message, "error");
      }
      followingHasMore = false;
    } finally {
      followingLoading = false;
      initialLoadFollowing = false;
    }
  }

  function switchTab(tab: "for-you" | "following") {
    if (tab === activeTab) return;

    activeTab = tab;

    if (
      tab === "following" &&
      followingThreads.length === 0 &&
      initialLoadFollowing
    ) {
      loadFollowingThreads();
    }
  }

  const forYouEmptyMessage = {
    title: "Welcome to your feed!",
    description:
      "Threads from people you follow and recommendations will show up here.",
  };

  const followingEmptyMessage = {
    title: "Find people to follow",
    description: "Once you follow accounts, their threads will appear here.",
  };
</script>

<div class="home-container">
  <div class="tabs">
    <button
      type="button"
      class="tab-button {activeTab === 'for-you' ? 'active' : ''}"
      onclick={() => switchTab("for-you")}
    >
      For you
    </button>
    <button
      type="button"
      class="tab-button {activeTab === 'following' ? 'active' : ''}"
      onclick={() => switchTab("following")}
    >
      Following
    </button>
  </div>

  <ThreadForm />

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
  .home-container {
    max-width: 1000px;
    width: 100%;
    margin: 0 auto;
    background-color: var(--bg-color);
    color: var(--text-color);
    border-left: 1px solid var(--border-color);
    border-right: 1px solid var(--border-color);
    min-height: 100vh;
  }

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
    color: var(--secondary-text-color);
    font-size: 15px;
    font-weight: 600;
    position: relative;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .tab-button:hover {
    background-color: var(--hover-overlay-color);
  }

  .tab-button.active {
    color: var(--text-color);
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
    background-color: var(--primary-accent-color);
    border-radius: 9999px;
  }

  .threads {
    display: flex;
    flex-direction: column;
  }
  
  @media (max-width: 1024px) {
    .home-container {
      max-width: 100%;
      border-left: none;
      border-right: none;
    }
  }
  
  @media (max-width: 768px) {
    .tab-button {
      padding: 12px 0;
      font-size: 14px;
    }
    
    .tab-button.active::after {
      width: 40px;
      height: 3px;
    }
  }
  
  @media (max-width: 480px) {
    .home-container {
      min-height: 100vh;
    }
    
    .tabs {
      position: sticky;
      top: 0;
    }
  }
</style>
