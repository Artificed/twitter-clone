<script lang="ts">
    import { onMount } from "svelte";
    import { navigate } from "svelte-routing";
    import contentService from "$lib/api/services/content-service";
    import type { TrendingHashtagDTO } from "$lib/api/dtos/content/response/trending-hashtags";
    import SearchBar from "$lib/components/explore/SearchBar.svelte";
    import TrendingSection from "$lib/components/explore/TrendingSection.svelte";
    import SearchResults from "$lib/components/explore/SearchResults.svelte";
    import LoadingSkeleton from "$lib/components/home/LoadingSkeleton.svelte";

    // Authentication check
    let isLoading = $state(true);
    
    // Search state
    let searchQuery = $state("");
    let isSearching = $state(false);
    
    // Trending hashtags
    let trendingHashtags = $state<TrendingHashtagDTO[]>([]);
    let isLoadingTrending = $state(true);
    
    // Filter states
    let selectedUserFilter = $state<"all" | "following" | "verified">("all");
    let selectedCategoryFilter = $state<string | null>(null);
    
    // Available categories (to be fetched from API)
    let categories = $state<{id: string, name: string}[]>([
        { id: "1", name: "Technology" },
        { id: "2", name: "Sports" },
        { id: "3", name: "Politics" },
        { id: "4", name: "Entertainment" },
        { id: "5", name: "Science" }
    ]);

    onMount(async () => {
        const accessToken = localStorage.getItem("access_token");
        if (!accessToken) {
            navigate('/login');
            return;
        }
        
        // Load trending hashtags
        try {
            const response = await contentService.getTrendingHashtags({ limit: 10 });
            if (response.statusCode === 200) {
                trendingHashtags = response.payload.trending_hashtags;
            } else {
                console.error("Failed to fetch trending hashtags:", response.error);
            }
        } catch (error) {
            console.error("Error fetching trending hashtags:", error);
        } finally {
            isLoadingTrending = false;
            isLoading = false;
        }
        
        // Load categories
        try {
            // Placeholder for actual API call
            // const categoriesResponse = await contentService.getCategories();
            // if (categoriesResponse.statusCode === 200) {
            //     categories = categoriesResponse.payload.categories;
            // }
        } catch (error) {
            console.error("Error fetching categories:", error);
        }
    });

    function handleSearch(query: string) {
        searchQuery = query;
        if (query) {
            isSearching = true;
        }
    }

    function handleClearSearch() {
        searchQuery = "";
        isSearching = false;
    }

    function setUserFilter(filter: "all" | "following" | "verified") {
        selectedUserFilter = filter;
    }

    function setCategoryFilter(categoryId: string | null) {
        selectedCategoryFilter = categoryId;
    }
</script>

<div class="explore-container">
    <div class="explore-header">
        <h1>Explore</h1>
    </div>
    
    <div class="search-section">
        <SearchBar 
            onSearch={handleSearch} 
            onClearSearch={handleClearSearch}
        />
        
        <div class="filters-container">
            <div class="filter-group">
                <h3>People</h3>
                <div class="filter-buttons">
                    <button 
                        class:active={selectedUserFilter === "all"}
                        on:click={() => setUserFilter("all")}
                    >
                        Everyone
                    </button>
                    <button 
                        class:active={selectedUserFilter === "following"}
                        on:click={() => setUserFilter("following")}
                    >
                        People you follow
                    </button>
                    <button 
                        class:active={selectedUserFilter === "verified"}
                        on:click={() => setUserFilter("verified")}
                    >
                        Verified only
                    </button>
                </div>
            </div>
            
            <div class="filter-group">
                <h3>Categories</h3>
                <div class="filter-buttons categories">
                    <button 
                        class:active={selectedCategoryFilter === null}
                        on:click={() => setCategoryFilter(null)}
                    >
                        All
                    </button>
                    {#each categories as category}
                        <button 
                            class:active={selectedCategoryFilter === category.id}
                            on:click={() => setCategoryFilter(category.id)}
                        >
                            {category.name}
                        </button>
                    {/each}
                </div>
            </div>
        </div>
    </div>
    
    {#if isLoading}
        <div class="loading-container">
            <LoadingSkeleton />
        </div>
    {:else if searchQuery && isSearching}
        <SearchResults 
            query={searchQuery}
            userFilter={selectedUserFilter}
            categoryFilter={selectedCategoryFilter}
        />
    {:else}
        <TrendingSection 
            hashtags={trendingHashtags} 
            isLoading={isLoadingTrending} 
        />
    {/if}
</div>

<style>
    .explore-container {
        max-width: 1000px;
        width: 100%;
        margin: 0 auto;
        background-color: var(--bg-color);
        color: var(--text-color);
        border-left: 1px solid var(--border-color);
        border-right: 1px solid var(--border-color);
        min-height: 100vh;
    }

    .explore-header {
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
        position: sticky;
        top: 0;
        z-index: 10;
        background-color: var(--bg-color-transparent);
        backdrop-filter: blur(12px);
    }

    .explore-header h1 {
        font-size: 20px;
        font-weight: 700;
        margin: 0;
    }

    .search-section {
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
    }

    .filters-container {
        margin-top: 16px;
    }

    .filter-group {
        margin-bottom: 16px;
    }

    .filter-group h3 {
        font-size: 16px;
        font-weight: 600;
        margin-bottom: 8px;
    }

    .filter-buttons {
        display: flex;
        flex-wrap: wrap;
        gap: 8px;
    }

    .filter-buttons button {
        padding: 8px 16px;
        border-radius: 9999px;
        background-color: transparent;
        border: 1px solid var(--border-color);
        color: var(--text-color);
        font-size: 14px;
        cursor: pointer;
        transition: all 0.2s ease;
    }

    .filter-buttons button:hover {
        background-color: rgba(255, 255, 255, 0.1);
    }

    .filter-buttons button.active {
        background-color: var(--dark-gray-color);
        color: var(--primary-color);
        border-color: var(--primary-color);
    }

    .loading-container {
        padding: 16px;
    }

    @media (max-width: 768px) {
        .explore-container {
            border-left: none;
            border-right: none;
        }
        
        .filter-buttons.categories {
            display: flex;
            overflow-x: auto;
            padding-bottom: 8px;
            -ms-overflow-style: none;
            scrollbar-width: none;
        }
        
        .filter-buttons.categories::-webkit-scrollbar {
            display: none;
        }
    }
</style>