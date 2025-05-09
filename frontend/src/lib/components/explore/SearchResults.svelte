<script lang="ts">
    import { onMount } from "svelte";
    import ThreadItem from "$lib/components/home/ThreadItem.svelte";
    import LoadingSkeleton from "$lib/components/home/LoadingSkeleton.svelte";
    import CommunityPreview from "$lib/components/community/CommunityPreview.svelte";
    import type { ThreadDisplay } from "$lib/api/dtos/content/response/thread-display";
    import type { UserSummary } from "$lib/api/dtos/content/response/thread-display";
    import type { CommunityPreview as CommunityPreviewType } from "$lib/api/dtos/community/response/community.d";
    
    // Props
    let { query, userFilter, categoryFilter } = $props<{
        query: string;
        userFilter: "all" | "following" | "verified";
        categoryFilter: string | null;
    }>();
    
    // Tabs state
    type TabType = "top" | "latest" | "people" | "media" | "communities";
    let activeTab = $state<TabType>("top");
    
    // Search results state
    let isLoading = $state(true);
    let topProfiles = $state<UserSummary[]>([]);
    let topThreads = $state<ThreadDisplay[]>([]);
    let latestThreads = $state<ThreadDisplay[]>([]);
    let peopleResults = $state<UserSummary[]>([]);
    let mediaThreads = $state<{thread: ThreadDisplay, media_url: string, media_type: string}[]>([]);
    let communities = $state<CommunityPreviewType[]>([]);
    
    // Pagination for people and communities
    let peoplePage = $state(1);
    let peoplePerPage = $state(25);
    let communitiesPage = $state(1);
    let communitiesPerPage = $state(25);
    
    // Load more state
    let hasMorePeople = $state(true);
    let hasMoreCommunities = $state(true);
    let hasMoreMedia = $state(true);
    let isLoadingMore = $state(false);
    
    // Observer for infinite scrolling
    let mediaObserver: IntersectionObserver;
    let mediaObserverTarget: HTMLDivElement;
    
    $effect(() => {
        // Reset search results when query changes
        resetSearchResults();
        performSearch();
    });
    
    $effect(() => {
        // Reset and reload when filters change
        resetSearchResults();
        performSearch();
    });
    
    onMount(() => {
        // Setup infinite scrolling for Media tab
        setupMediaInfiniteScroll();
        
        return () => {
            // Cleanup
            if (mediaObserver) {
                mediaObserver.disconnect();
            }
        };
    });
    
    function setupMediaInfiniteScroll() {
        mediaObserver = new IntersectionObserver((entries) => {
            const [entry] = entries;
            if (entry.isIntersecting && !isLoadingMore && hasMoreMedia && activeTab === "media") {
                loadMoreMedia();
            }
        }, { threshold: 0.1 });
        
        if (mediaObserverTarget) {
            mediaObserver.observe(mediaObserverTarget);
        }
    }
    
    function resetSearchResults() {
        isLoading = true;
        topProfiles = [];
        topThreads = [];
        latestThreads = [];
        peopleResults = [];
        mediaThreads = [];
        communities = [];
        peoplePage = 1;
        communitiesPage = 1;
        hasMorePeople = true;
        hasMoreCommunities = true;
        hasMoreMedia = true;
    }
    
    async function performSearch() {
        try {
            // In a real implementation, these would be API calls
            await mockAPISearchDelay();
            
            // Load data based on the active tab
            switch(activeTab) {
                case "top":
                    await loadTopResults();
                    break;
                case "latest":
                    await loadLatestResults();
                    break;
                case "people":
                    await loadPeopleResults();
                    break;
                case "media":
                    await loadMediaResults();
                    break;
                case "communities":
                    await loadCommunityResults();
                    break;
            }
        } catch (error) {
            console.error("Error performing search:", error);
        } finally {
            isLoading = false;
        }
    }
    
    function switchTab(tab: TabType) {
        if (tab === activeTab) return;
        
        activeTab = tab;
        
        // Load the data for the newly selected tab if it's empty
        if (
            (tab === "top" && topProfiles.length === 0) ||
            (tab === "latest" && latestThreads.length === 0) ||
            (tab === "people" && peopleResults.length === 0) ||
            (tab === "media" && mediaThreads.length === 0) ||
            (tab === "communities" && communities.length === 0)
        ) {
            isLoading = true;
            performSearch();
        }
    }
    
    // Load more functions
    async function loadMorePeople() {
        if (!hasMorePeople || isLoadingMore) return;
        
        isLoadingMore = true;
        peoplePage++;
        
        try {
            await mockAPISearchDelay(500);
            
            const moreResults = generateMockPeopleResults(query, 5);
            peopleResults = [...peopleResults, ...moreResults];
            
            hasMorePeople = peoplePage < 5; // Mock has 5 pages total
        } catch (error) {
            console.error("Error loading more people:", error);
        } finally {
            isLoadingMore = false;
        }
    }
    
    async function loadMoreCommunities() {
        if (!hasMoreCommunities || isLoadingMore) return;
        
        isLoadingMore = true;
        communitiesPage++;
        
        try {
            await mockAPISearchDelay(500);
            
            const moreResults = generateMockCommunityResults(query, 5);
            communities = [...communities, ...moreResults];
            
            hasMoreCommunities = communitiesPage < 5; // Mock has 5 pages total
        } catch (error) {
            console.error("Error loading more communities:", error);
        } finally {
            isLoadingMore = false;
        }
    }
    
    async function loadMoreMedia() {
        if (!hasMoreMedia || isLoadingMore) return;
        
        isLoadingMore = true;
        
        try {
            await mockAPISearchDelay(500);
            
            const moreResults = generateMockMediaResults(query, 9);
            mediaThreads = [...mediaThreads, ...moreResults];
            
            hasMoreMedia = mediaThreads.length < 40; // Mock max of 40 media items
        } catch (error) {
            console.error("Error loading more media:", error);
        } finally {
            isLoadingMore = false;
        }
    }
    
    // Tab-specific load functions
    async function loadTopResults() {
        await mockAPISearchDelay();
        
        topProfiles = generateMockProfileResults(query, 3);
        topThreads = generateMockThreadResults(query, 10);
    }
    
    async function loadLatestResults() {
        await mockAPISearchDelay();
        
        latestThreads = generateMockThreadResults(query, 15, true);
    }
    
    async function loadPeopleResults() {
        await mockAPISearchDelay();
        
        peopleResults = generateMockPeopleResults(query, peoplePerPage);
    }
    
    async function loadMediaResults() {
        await mockAPISearchDelay();
        
        mediaThreads = generateMockMediaResults(query, 18);
    }
    
    async function loadCommunityResults() {
        await mockAPISearchDelay();
        
        communities = generateMockCommunityResults(query, communitiesPerPage);
    }
    
    function handleChangeItemsPerPage(type: 'people' | 'communities', count: number) {
        if (type === 'people') {
            peoplePerPage = count;
            resetPeopleResults();
        } else {
            communitiesPerPage = count;
            resetCommunityResults();
        }
    }
    
    function resetPeopleResults() {
        peopleResults = [];
        peoplePage = 1;
        hasMorePeople = true;
        isLoading = true;
        loadPeopleResults().then(() => {
            isLoading = false;
        });
    }
    
    function resetCommunityResults() {
        communities = [];
        communitiesPage = 1;
        hasMoreCommunities = true;
        isLoading = true;
        loadCommunityResults().then(() => {
            isLoading = false;
        });
    }
    
    // Navigation function
    function navigateToAllPeople() {
        switchTab("people");
    }

    // Mock API delay
    function mockAPISearchDelay(ms = 1000) {
        return new Promise(resolve => setTimeout(resolve, ms));
    }
    
    // Mock data generators
    function generateMockProfileResults(query: string, count: number): UserSummary[] {
        // Filter based on userFilter
        const profiles = [];
        
        for (let i = 0; i < count; i++) {
            profiles.push({
                id: `user-${i}`,
                name: `User ${i} ${query}`,
                username: `user${i}${query.replace(/\s/g, '')}`,
                is_verified: userFilter === "verified" ? true : i % 3 === 0,
                profile_image_url: `https://i.pravatar.cc/150?u=${i}${query}`
            });
        }
        
        return profiles;
    }
    
    function generateMockThreadResults(query: string, count: number, sortByDate = false): ThreadDisplay[] {
        const threads = [];
        
        for (let i = 0; i < count; i++) {
            threads.push({
                id: `thread-${i}-${Date.now()}`,
                user_id: `user-${i}`,
                user: {
                    id: `user-${i}`,
                    name: `User ${i}`,
                    username: `user${i}`,
                    is_verified: userFilter === "verified" ? true : i % 3 === 0,
                    profile_image_url: `https://i.pravatar.cc/150?u=${i}`
                },
                content: `This is a thread about ${query}. Lorem ipsum dolor sit amet. #${query.replace(/\s/g, '')}`,
                created_at: new Date(Date.now() - i * (sortByDate ? 3600000 : Math.random() * 10000000)).toISOString(),
                is_advertisement: false,
                medias: i % 3 === 0 ? [{
                    media_url: `https://picsum.photos/500/300?random=${i}`,
                    media_type: "image"
                }] : [],
                hashtags: [{
                    text: `#${query.replace(/\s/g, '')}`
                }],
                like_count: Math.floor(Math.random() * 1000),
                repost_count: Math.floor(Math.random() * 100),
                comment_count: Math.floor(Math.random() * 50),
                is_liked_by_user: Math.random() > 0.5,
                is_bookmarked_by_user: Math.random() > 0.8,
                is_reposted_by_user: Math.random() > 0.7,
                is_commented_by_user: Math.random() > 0.6,
                categories: categoryFilter ? [categoryFilter] : []
            });
        }
        
        // Sort by date for latest tab
        if (sortByDate) {
            threads.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());
        } else {
            // Sort by likes for top tab
            threads.sort((a, b) => b.like_count - a.like_count);
        }
        
        return threads;
    }
    
    function generateMockPeopleResults(query: string, count: number): UserSummary[] {
        const people = [];
        
        for (let i = 0; i < count; i++) {
            people.push({
                id: `user-${i}-${Date.now()}`,
                name: `User ${i} ${query}`,
                username: `user${i}${query.replace(/\s/g, '')}`,
                is_verified: userFilter === "verified" ? true : i % 3 === 0,
                profile_image_url: `https://i.pravatar.cc/150?u=${i}${Date.now()}`
            });
        }
        
        return people;
    }
    
    function generateMockMediaResults(query: string, count: number) {
        const media = [];
        
        for (let i = 0; i < count; i++) {
            const thread = generateMockThreadResults(query, 1)[0];
            const mediaType = i % 5 === 0 ? "video" : "image";
            
            media.push({
                thread,
                media_url: mediaType === "video" 
                    ? "https://storage.googleapis.com/gtv-videos-bucket/sample/BigBuckBunny.mp4" 
                    : `https://picsum.photos/500/300?random=${i}${Date.now()}`,
                media_type: mediaType
            });
        }
        
        return media;
    }
    
    function generateMockCommunityResults(query: string, count: number): CommunityPreviewType[] {
        const communityResults = [];
        
        for (let i = 0; i < count; i++) {
            communityResults.push({
                id: `community-${i}-${Date.now()}`,
                name: `${query} Community ${i}`,
                description: `This is a community about ${query} and related topics. Join us to discuss everything about ${query}!`,
                logo_url: `https://picsum.photos/200/200?random=${i}${Date.now()}`,
                categories: [
                    { id: "1", name: "Technology" },
                    { id: "2", name: "Entertainment" }
                ],
                member_count: Math.floor(Math.random() * 10000)
            });
        }
        
        return communityResults;
    }
</script>

<div class="search-results">
    <div class="search-header">
        <h2>Results for "{query}"</h2>
    </div>
    
    <div class="tabs">
        <button 
            class="tab-button" 
            class:active={activeTab === "top"}
            on:click={() => switchTab("top")}
        >
            Top
        </button>
        <button 
            class="tab-button" 
            class:active={activeTab === "latest"}
            on:click={() => switchTab("latest")}
        >
            Latest
        </button>
        <button 
            class="tab-button" 
            class:active={activeTab === "people"}
            on:click={() => switchTab("people")}
        >
            People
        </button>
        <button 
            class="tab-button" 
            class:active={activeTab === "media"}
            on:click={() => switchTab("media")}
        >
            Media
        </button>
        <button 
            class="tab-button" 
            class:active={activeTab === "communities"}
            on:click={() => switchTab("communities")}
        >
            Communities
        </button>
    </div>
    
    {#if isLoading}
        <div class="loading-container">
            <LoadingSkeleton />
        </div>
    {:else}
        {#if activeTab === "top"}
            <div class="top-results">
                {#if topProfiles.length > 0}
                    <section class="top-profiles">
                        <h3>People</h3>
                        <div class="profiles-list">
                            {#each topProfiles as profile}
                                <div class="profile-item">
                                    <div class="user-avatar">
                                        <img src={profile.profile_image_url} alt={profile.username} />
                                    </div>
                                    <div class="user-info">
                                        <div class="user-name-container">
                                            <span class="user-name">{profile.name}</span>
                                            {#if profile.is_verified}
                                                <svg
                                                    xmlns="http://www.w3.org/2000/svg"
                                                    width="16"
                                                    height="16"
                                                    viewBox="0 0 24 24"
                                                    class="verified-icon"
                                                >
                                                    <path
                                                        fill="#1DA1F2"
                                                        d="M23,12L20.56,9.22L20.9,5.54L17.29,4.72L15.4,1.54L12,3L8.6,1.54L6.71,4.72L3.1,5.53L3.44,9.21L1,12L3.44,14.78L3.1,18.47L6.71,19.29L8.6,22.47L12,21L15.4,22.46L17.29,19.28L20.9,18.46L20.56,14.78L23,12M10,17L6,13L7.41,11.59L10,14.17L16.59,7.58L18,9L10,17Z"
                                                    />
                                                </svg>
                                            {/if}
                                        </div>
                                        <span class="user-handle">@{profile.username}</span>
                                    </div>
                                    <button type="button" class="follow-button">Follow</button>
                                </div>
                            {/each}
                            
                            <button type="button" class="view-all-button" on:click={navigateToAllPeople}>
                                View all people
                            </button>
                        </div>
                    </section>
                {/if}
                
                {#if topThreads.length > 0}
                    <section class="top-threads">
                        <h3>Threads</h3>
                        {#each topThreads as thread}
                            <ThreadItem {thread} />
                        {/each}
                    </section>
                {:else}
                    <div class="empty-results">
                        <p>No threads found matching "{query}"</p>
                    </div>
                {/if}
            </div>
            
        {:else if activeTab === "latest"}
            <div class="latest-results">
                {#if latestThreads.length > 0}
                    {#each latestThreads as thread}
                        <ThreadItem {thread} />
                    {/each}
                {:else}
                    <div class="empty-results">
                        <p>No recent threads found matching "{query}"</p>
                    </div>
                {/if}
            </div>
            
        {:else if activeTab === "people"}
            <div class="people-results">
                <div class="results-controls">
                    <div class="results-count">
                        Showing {peopleResults.length} results
                    </div>
                    <div class="items-per-page">
                        <span>Show:</span>
                        <select 
                            on:change={(e) => handleChangeItemsPerPage('people', parseInt(e.currentTarget.value))}
                            value={peoplePerPage}
                        >
                            <option value="25">25</option>
                            <option value="30">30</option>
                            <option value="35">35</option>
                        </select>
                    </div>
                </div>
                
                {#if peopleResults.length > 0}
                    <div class="people-list">
                        {#each peopleResults as person}
                            <div class="person-item">
                                <div class="user-avatar">
                                    <img src={person.profile_image_url} alt={person.username} />
                                </div>
                                <div class="user-info">
                                    <div class="user-name-container">
                                        <span class="user-name">{person.name}</span>
                                        {#if person.is_verified}
                                            <svg
                                                xmlns="http://www.w3.org/2000/svg"
                                                width="16"
                                                height="16"
                                                viewBox="0 0 24 24"
                                                class="verified-icon"
                                            >
                                                <path
                                                    fill="#1DA1F2"
                                                    d="M23,12L20.56,9.22L20.9,5.54L17.29,4.72L15.4,1.54L12,3L8.6,1.54L6.71,4.72L3.1,5.53L3.44,9.21L1,12L3.44,14.78L3.1,18.47L6.71,19.29L8.6,22.47L12,21L15.4,22.46L17.29,19.28L20.9,18.46L20.56,14.78L23,12M10,17L6,13L7.41,11.59L10,14.17L16.59,7.58L18,9L10,17Z"
                                                />
                                            </svg>
                                        {/if}
                                    </div>
                                    <span class="user-handle">@{person.username}</span>
                                    <p class="user-bio">I'm interested in {query} and related topics.</p>
                                </div>
                                <button type="button" class="follow-button">Follow</button>
                            </div>
                        {/each}
                    </div>
                    
                    {#if hasMorePeople}
                        <div class="load-more-container">
                            <button 
                                type="button" 
                                class="load-more-button" 
                                on:click={loadMorePeople}
                                disabled={isLoadingMore}
                            >
                                {isLoadingMore ? 'Loading...' : 'Load more'}
                            </button>
                        </div>
                    {/if}
                {:else}
                    <div class="empty-results">
                        <p>No people found matching "{query}"</p>
                    </div>
                {/if}
            </div>
            
        {:else if activeTab === "media"}
            <div class="media-results">
                {#if mediaThreads.length > 0}
                    <div class="media-grid">
                        {#each mediaThreads as item}
                            <div class="media-item">
                                <a href={`/thread/${item.thread.id}`} class="media-content">
                                    {#if item.media_type === 'image'}
                                        <img src={item.media_url} alt="Media content" />
                                    {:else if item.media_type === 'video'}
                                        <div class="video-thumbnail">
                                            <img src="https://picsum.photos/500/300" alt="Video thumbnail" />
                                            <div class="play-button">
                                                <svg viewBox="0 0 24 24" width="24" height="24">
                                                    <path fill="currentColor" d="M8 5v14l11-7z" />
                                                </svg>
                                            </div>
                                        </div>
                                    {/if}
                                </a>
                            </div>
                        {/each}
                    </div>
                    
                    <!-- Infinite scroll observer target -->
                    {#if hasMoreMedia}
                        <div 
                            class="observer-target" 
                            bind:this={mediaObserverTarget}
                        >
                            {#if isLoadingMore}
                                <div class="loading-indicator">Loading more...</div>
                            {/if}
                        </div>
                    {/if}
                {:else}
                    <div class="empty-results">
                        <p>No media found matching "{query}"</p>
                    </div>
                {/if}
            </div>
            
        {:else if activeTab === "communities"}
            <div class="communities-results">
                <div class="results-controls">
                    <div class="results-count">
                        Showing {communities.length} results
                    </div>
                    <div class="items-per-page">
                        <span>Show:</span>
                        <select 
                            on:change={(e) => handleChangeItemsPerPage('communities', parseInt(e.currentTarget.value))}
                            value={communitiesPerPage}
                        >
                            <option value="25">25</option>
                            <option value="30">30</option>
                            <option value="35">35</option>
                        </select>
                    </div>
                </div>
                
                {#if communities.length > 0}
                    <div class="communities-list">
                        {#each communities as community}
                            <CommunityPreview {community} />
                        {/each}
                    </div>
                    
                    {#if hasMoreCommunities}
                        <div class="load-more-container">
                            <button 
                                type="button" 
                                class="load-more-button" 
                                on:click={loadMoreCommunities}
                                disabled={isLoadingMore}
                            >
                                {isLoadingMore ? 'Loading...' : 'Load more'}
                            </button>
                        </div>
                    {/if}
                {:else}
                    <div class="empty-results">
                        <p>No communities found matching "{query}"</p>
                    </div>
                {/if}
            </div>
        {/if}
    {/if}
</div>

<style>
    .search-results {
        width: 100%;
        padding-bottom: 32px;
    }

    .search-header {
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
    }

    .search-header h2 {
        font-size: 18px;
        font-weight: 700;
        margin: 0;
    }

    .tabs {
        display: flex;
        border-bottom: 1px solid var(--border-color);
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

    .loading-container {
        padding: 16px;
    }

    .empty-results {
        padding: 32px 16px;
        text-align: center;
        color: var(--secondary-text-color);
    }

    /* Top tab styles */
    .top-profiles h3,
    .top-threads h3 {
        font-size: 18px;
        font-weight: 700;
        margin: 16px 0 8px 16px;
    }

    .profiles-list {
        padding: 0 16px 16px;
        border-bottom: 1px solid var(--border-color);
    }

    .profile-item {
        display: flex;
        align-items: center;
        padding: 12px 0;
    }

    .user-avatar {
        width: 48px;
        height: 48px;
        border-radius: 50%;
        overflow: hidden;
        margin-right: 12px;
    }

    .user-avatar img {
        width: 100%;
        height: 100%;
        object-fit: cover;
    }

    .user-info {
        flex: 1;
    }

    .user-name-container {
        display: flex;
        align-items: center;
    }

    .user-name {
        font-weight: 700;
        font-size: 15px;
        margin-right: 4px;
    }

    .verified-icon {
        margin-left: 2px;
    }

    .user-handle {
        font-size: 14px;
        color: var(--secondary-text-color);
    }

    .user-bio {
        font-size: 14px;
        margin: 4px 0 0;
        color: var(--text-color);
    }

    .follow-button {
        background-color: white;
        color: black;
        border: none;
        border-radius: 9999px;
        padding: 8px 16px;
        font-weight: 700;
        font-size: 14px;
        cursor: pointer;
    }

    .view-all-button {
        display: block;
        width: 100%;
        margin-top: 8px;
        padding: 8px 0;
        background-color: transparent;
        color: var(--primary-accent-color);
        border: 1px solid var(--primary-accent-color);
        border-radius: 9999px;
        cursor: pointer;
        font-weight: 600;
        font-size: 14px;
        text-align: center;
        transition: background-color 0.2s;
    }

    .view-all-button:hover {
        background-color: rgba(29, 155, 240, 0.1);
    }

    /* People tab styles */
    .results-controls {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
    }

    .results-count {
        font-size: 14px;
        color: var(--secondary-text-color);
    }

    .items-per-page {
        display: flex;
        align-items: center;
        font-size: 14px;
    }

    .items-per-page span {
        margin-right: 8px;
        color: var(--secondary-text-color);
    }

    .items-per-page select {
        padding: 4px 8px;
        border-radius: 4px;
        background-color: var(--bg-color);
        color: var(--text-color);
        border: 1px solid var(--border-color);
    }

    .people-list {
        display: flex;
        flex-direction: column;
    }

    .person-item {
        display: flex;
        align-items: flex-start;
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
    }

    /* Media tab styles */
    .media-grid {
        display: grid;
        grid-template-columns: repeat(3, 1fr);
        gap: 2px;
        padding: 2px;
    }

    .media-item {
        aspect-ratio: 1/1;
        position: relative;
    }

    .media-content {
        display: block;
        width: 100%;
        height: 100%;
        position: relative;
        overflow: hidden;
    }

    .media-content img {
        width: 100%;
        height: 100%;
        object-fit: cover;
    }

    .video-thumbnail {
        position: relative;
        width: 100%;
        height: 100%;
    }

    .play-button {
        position: absolute;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        width: 50px;
        height: 50px;
        border-radius: 50%;
        background-color: rgba(0, 0, 0, 0.6);
        display: flex;
        align-items: center;
        justify-content: center;
        color: white;
    }

    .observer-target {
        width: 100%;
        height: 50px;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .loading-indicator {
        padding: 16px;
        color: var(--secondary-text-color);
        text-align: center;
    }

    /* Load more button */
    .load-more-container {
        padding: 16px;
        display: flex;
        justify-content: center;
    }

    .load-more-button {
        padding: 8px 24px;
        background-color: transparent;
        color: var(--primary-accent-color);
        border: 1px solid var(--primary-accent-color);
        border-radius: 9999px;
        cursor: pointer;
        font-weight: 600;
        font-size: 14px;
        text-align: center;
        transition: background-color 0.2s;
    }

    .load-more-button:hover:not(:disabled) {
        background-color: rgba(29, 155, 240, 0.1);
    }

    .load-more-button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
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
        
        .media-grid {
            grid-template-columns: repeat(2, 1fr);
        }
    }

    @media (max-width: 480px) {
        .tabs {
            overflow-x: auto;
            -ms-overflow-style: none;
            scrollbar-width: none;
        }
        
        .tabs::-webkit-scrollbar {
            display: none;
        }
        
        .tab-button {
            padding: 12px 16px;
            white-space: nowrap;
            flex: none;
        }
        
        .profile-item, 
        .person-item {
            flex-wrap: wrap;
        }
        
        .follow-button {
            margin-top: 8px;
            margin-left: 60px;
        }
    }
</style>