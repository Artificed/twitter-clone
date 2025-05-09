<script lang="ts">
    import { onMount, createEventDispatcher } from "svelte";
    
    const dispatch = createEventDispatcher<{
        search: string;
        clearSearch: void;
    }>();

    // Props
    let { onSearch, onClearSearch } = $props<{
        onSearch: (query: string) => void;
        onClearSearch: () => void;
    }>();

    // State
    let searchQuery = $state("");
    let recentSearches = $state<string[]>([]);
    let showRecentSearches = $state(false);
    let isTyping = $state(false);
    let suggestedUsers = $state<{id: string, name: string, username: string, profile_image_url: string, is_verified: boolean}[]>([]);
    
    // Constants
    const STORAGE_KEY = "exploreRecentSearches";
    const DEBOUNCE_DELAY = 300;
    let debounceTimer: number | undefined;

    onMount(() => {
        // Load recent searches from localStorage
        const storedSearches = localStorage.getItem(STORAGE_KEY);
        if (storedSearches) {
            try {
                recentSearches = JSON.parse(storedSearches);
            } catch (e) {
                console.error("Error parsing recent searches from localStorage", e);
                localStorage.removeItem(STORAGE_KEY);
            }
        }
    });

    function handleSearchSubmit() {
        if (!searchQuery.trim()) return;
        
        saveRecentSearch(searchQuery);
        onSearch(searchQuery);
        showRecentSearches = false;
    }

    function saveRecentSearch(query: string) {
        if (!query || query.trim() === "") return;
        
        const trimmedQuery = query.trim();
        
        // Remove the search term if it already exists to avoid duplicates
        recentSearches = recentSearches.filter(s => s !== trimmedQuery);
        
        // Add the new search term to the beginning of the array
        recentSearches = [trimmedQuery, ...recentSearches].slice(0, 3);
        
        // Save to localStorage
        localStorage.setItem(STORAGE_KEY, JSON.stringify(recentSearches));
    }

    function handleRecentSearchClick(search: string) {
        searchQuery = search;
        handleSearchSubmit();
    }

    function clearAllSearches() {
        recentSearches = [];
        localStorage.removeItem(STORAGE_KEY);
        showRecentSearches = false;
    }

    function handleInputFocus() {
        showRecentSearches = true;
    }

    function handleInputBlur() {
        // Small delay to allow click events to register
        setTimeout(() => {
            if (!document.activeElement?.closest(".search-container")) {
                showRecentSearches = false;
            }
        }, 150);
    }
    
    function debouncedSearch(query: string) {
        isTyping = true;
        
        // Clear any existing timer
        if (debounceTimer) {
            clearTimeout(debounceTimer);
        }
        
        // Set a new timer
        debounceTimer = setTimeout(() => {
            if (query.trim()) {
                searchUsers(query);
            } else {
                suggestedUsers = [];
            }
            isTyping = false;
        }, DEBOUNCE_DELAY);
    }
    
    function handleInputChange() {
        debouncedSearch(searchQuery);
        
        if (!searchQuery.trim()) {
            suggestedUsers = [];
            // If search bar is cleared, dispatch clear event
            onClearSearch();
        }
    }
    
    function handleClearInput() {
        searchQuery = "";
        suggestedUsers = [];
        onClearSearch();
    }
    
    function handleKeyDown(e: KeyboardEvent) {
        if (e.key === "Enter") {
            handleSearchSubmit();
        } else if (e.key === "Escape") {
            showRecentSearches = false;
        }
    }
    
    // Mock function to search users
    // In a real implementation, this would call your API service
    async function searchUsers(query: string) {
        // This would be replaced with an actual API call
        // Example: const response = await userService.searchUsers(query);
        
        // For now, we'll use mock data
        suggestedUsers = [
            {
                id: "1",
                name: "John Doe",
                username: "johndoe",
                profile_image_url: "https://via.placeholder.com/40",
                is_verified: true
            },
            {
                id: "2",
                name: "Jane Smith",
                username: "janesmith",
                profile_image_url: "https://via.placeholder.com/40",
                is_verified: false
            },
            {
                id: "3",
                name: "Bob Johnson",
                username: "bobjohnson",
                profile_image_url: "https://via.placeholder.com/40",
                is_verified: true
            }
        ].filter(user => 
            user.name.toLowerCase().includes(query.toLowerCase()) || 
            user.username.toLowerCase().includes(query.toLowerCase())
        );
        
        // In a production environment, you would implement the Damerau-Levenshtein
        // distance algorithm here for fuzzy matching
        
        // Example pseudocode for Damerau-Levenshtein implementation:
        // for each user in allUsers:
        //   nameDistance = calculateDLDistance(user.name, query)
        //   usernameDistance = calculateDLDistance(user.username, query)
        //   minDistance = min(nameDistance, usernameDistance)
        //   if minDistance < threshold:
        //     suggestedUsers.push({...user, relevanceScore: minDistance})
        // sort suggestedUsers by relevanceScore
    }
</script>

<div class="search-container">
    <div class="search-bar-wrapper">
        <div class="search-bar">
            <div class="search-icon">
                <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24">
                    <path fill="currentColor" d="M9.5,3A6.5,6.5 0 0,1 16,9.5C16,11.11 15.41,12.59 14.44,13.73L14.71,14H15.5L20.5,19L19,20.5L14,15.5V14.71L13.73,14.44C12.59,15.41 11.11,16 9.5,16A6.5,6.5 0 0,1 3,9.5A6.5,6.5 0 0,1 9.5,3M9.5,5C7,5 5,7 5,9.5C5,12 7,14 9.5,14C12,14 14,12 14,9.5C14,7 12,5 9.5,5Z" />
                </svg>
            </div>
            <input
                type="text"
                placeholder="Search"
                bind:value={searchQuery}
                on:focus={handleInputFocus}
                on:blur={handleInputBlur}
                on:keydown={handleKeyDown}
                on:input={handleInputChange}
            />
            {#if searchQuery}
                <button 
                    type="button" 
                    class="clear-button" 
                    on:click={handleClearInput}
                    aria-label="Clear search"
                >
                    <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24">
                        <path fill="currentColor" d="M19,6.41L17.59,5L12,10.59L6.41,5L5,6.41L10.59,12L5,17.59L6.41,19L12,13.41L17.59,19L19,17.59L13.41,12L19,6.41Z" />
                    </svg>
                </button>
            {/if}
        </div>
        
        {#if showRecentSearches && recentSearches.length > 0}
            <div class="recent-searches-dropdown">
                <h3>Recent searches</h3>
                <ul>
                    {#each recentSearches as search}
                        <li>
                            <button 
                                type="button" 
                                class="recent-search-button" 
                                on:mousedown={() => handleRecentSearchClick(search)}
                            >
                                <div class="search-history-icon">
                                    <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24">
                                        <path fill="currentColor" d="M13,3A9,9 0 0,0 4,12H1L4.89,15.89L4.96,16.03L9,12H6A7,7 0 0,1 13,5A7,7 0 0,1 20,12A7,7 0 0,1 13,19C11.07,19 9.32,18.21 8.06,16.94L6.64,18.36C8.27,20 10.5,21 13,21A9,9 0 0,0 22,12A9,9 0 0,0 13,3M12,8V13L16.28,15.54L17,14.33L13.5,12.25V8H12Z" />
                                    </svg>
                                </div>
                                {search}
                            </button>
                        </li>
                    {/each}
                </ul>
                <button class="clear-all-button" on:mousedown={clearAllSearches}>
                    Clear All
                </button>
            </div>
        {:else if searchQuery && suggestedUsers.length > 0}
            <div class="user-suggestions-dropdown">
                <h3>Suggested users</h3>
                <ul>
                    {#each suggestedUsers as user}
                        <li>
                            <a 
                                href={`/profile/${user.id}`} 
                                class="user-suggestion-item"
                            >
                                <div class="user-avatar">
                                    <img src={user.profile_image_url} alt={user.username} />
                                </div>
                                <div class="user-info">
                                    <div class="user-name-container">
                                        <span class="user-name">{user.name}</span>
                                        {#if user.is_verified}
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
                                    <span class="user-handle">@{user.username}</span>
                                </div>
                            </a>
                        </li>
                    {/each}
                </ul>
                <button 
                    class="view-all-button" 
                    on:click={handleSearchSubmit}>
                    Search for "{searchQuery}"
                </button>
            </div>
        {/if}
    </div>
</div>

<style>
    .search-container {
        position: relative;
        z-index: 2;
        width: 100%;
    }

    .search-bar-wrapper {
        position: relative;
    }

    .search-bar {
        display: flex;
        align-items: center;
        border: 1px solid var(--border-color);
        border-radius: 9999px;
        padding: 0.75rem 1rem;
        position: relative;
        z-index: 1;
        background-color: var(--bg-color);
    }

    .search-icon {
        margin-right: 0.75rem;
        color: var(--secondary-text-color);
    }

    .search-bar input {
        background: transparent;
        border: none;
        outline: none;
        width: 100%;
        color: var(--text-color);
        font-size: 1rem;
    }

    .search-bar input::placeholder {
        color: var(--secondary-text-color);
    }

    .clear-button {
        background: none;
        border: none;
        cursor: pointer;
        color: var(--secondary-text-color);
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 4px;
        margin-left: 8px;
    }

    .clear-button:hover {
        color: var(--text-color);
    }

    .recent-searches-dropdown,
    .user-suggestions-dropdown {
        position: absolute;
        top: 100%;
        left: 0;
        right: 0;
        background-color: var(--bg-color);
        border: 1px solid var(--border-color);
        border-top: none;
        border-radius: 0 0 16px 16px;
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
        z-index: 0;
        padding: 0.5rem 0;
        margin-top: -1px;
    }

    h3 {
        font-size: 14px;
        font-weight: 600;
        padding: 8px 16px;
        margin: 0;
        color: var(--secondary-text-color);
    }

    ul {
        list-style: none;
        padding: 0;
        margin: 0;
    }

    li {
        padding: 0;
    }

    .recent-search-button {
        display: flex;
        align-items: center;
        width: 100%;
        background: none;
        border: none;
        padding: 12px 16px;
        text-align: left;
        color: var(--text-color);
        cursor: pointer;
        font-size: 15px;
    }

    .search-history-icon {
        display: flex;
        align-items: center;
        margin-right: 12px;
        color: var(--secondary-text-color);
    }

    .recent-search-button:hover {
        background-color: rgba(255, 255, 255, 0.05);
    }

    .clear-all-button,
    .view-all-button {
        display: block;
        width: calc(100% - 32px);
        margin: 8px 16px;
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

    .clear-all-button:hover,
    .view-all-button:hover {
        background-color: rgba(29, 155, 240, 0.1);
    }

    .user-suggestion-item {
        display: flex;
        align-items: center;
        padding: 12px 16px;
        text-decoration: none;
        color: var(--text-color);
    }

    .user-suggestion-item:hover {
        background-color: rgba(255, 255, 255, 0.05);
    }

    .user-avatar {
        width: 40px;
        height: 40px;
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
        margin-right: 4px;
    }

    .user-handle {
        font-size: 14px;
        color: var(--secondary-text-color);
    }

    .verified-icon {
        margin-left: 4px;
    }
</style>