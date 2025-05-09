<script lang="ts">
  import { onMount } from "svelte";
  import contentService from "$lib/api/services/content-service"; 
  import type { TrendingHashtagDTO } from "$lib/api/dtos/content/response/trending-hashtags";
    import type { SuggestedUser } from "$lib/api/dtos/user/response/suggested";
    import userService from "$lib/api/services/user-service";

  let trendingHashtags: TrendingHashtagDTO[] = $state([]);
  let isLoadingTrending = $state(true); 
  
  let usersToFollow: SuggestedUser[] = $state([]);
  let isLoadingUserSuggestions = $state(true); 

  let searchQuery = $state("");
  let recentSearches = $state([]);
  let showRecentSearches = $state(false);
  
  let isSidebarVisible = $state(false);

  const STORAGE_KEY = "recentSearches";

  onMount(() => {
    const initializeData = async () => {
      const storedSearches = localStorage.getItem(STORAGE_KEY);
      if (storedSearches) {
        try {
          recentSearches = JSON.parse(storedSearches);
        } catch (e) {
          console.error("Error parsing recent searches from localStorage", e);
          localStorage.removeItem(STORAGE_KEY); 
        }
      }

      try {
        isLoadingTrending = true;
        const response = await contentService.getTrendingHashtags({ limit: 5 }); 
        if (response.statusCode == 200) {
          trendingHashtags = response.payload.trending_hashtags;
        } else {
          console.error("Failed to fetch trending hashtags:", response.error);
        }
      } catch (error) {
        console.error("Error calling getTrendingHashtags:", error);
      } finally {
        isLoadingTrending = false;
      }

      try {
        isLoadingUserSuggestions = true; 
        const response = await userService.getSuggestedUsers(); 
        if (response.statusCode == 200) {
          usersToFollow = response.payload.suggested_users;
        } else {
          console.error("Failed to fetch user suggestions:", response.error);
        }
      } catch (error) {
        console.error("Error calling getSuggestedUsers:", error);
      } finally {
        isLoadingUserSuggestions = false; 
      }
    };

    initializeData();

    const handleClickOutside = (event: MouseEvent) => {
      const sidebar = document.querySelector('.right-sidebar');
      if (isSidebarVisible && sidebar && !sidebar.contains(event.target as Node)) {
        isSidebarVisible = false;
      }
    };

    const handleResize = () => {
      if (window.innerWidth > 900) {
        isSidebarVisible = false; 
      }
    };

    document.addEventListener('click', handleClickOutside);
    window.addEventListener('resize', handleResize);

    return () => {
      document.removeEventListener('click', handleClickOutside);
      window.removeEventListener('resize', handleResize);
    };
  });

  function toggleSidebar() {
    isSidebarVisible = !isSidebarVisible;
  }

  function saveSearch(query) {
    if (!query || query.trim() === "") return;
    const trimmedQuery = query.trim();

    recentSearches = recentSearches.filter((s) => s !== trimmedQuery);
    recentSearches.unshift(trimmedQuery);
    recentSearches = recentSearches.slice(0, 3);
    localStorage.setItem(STORAGE_KEY, JSON.stringify(recentSearches));
  }

  function handleSearchSubmit() {
    saveSearch(searchQuery);
    window.location.href = `/explore?query=${encodeURIComponent(searchQuery)}`;
    showRecentSearches = false; 
  }

  function handleRecentSearchClick(search) {
    searchQuery = search;
    handleSearchSubmit();
  }

  function clearSearches() {
    recentSearches = [];
    localStorage.removeItem(STORAGE_KEY);
    showRecentSearches = false;
  }

  function handleInputFocus() {
    showRecentSearches = true;
  }

  function handleInputBlur() {
    setTimeout(() => {
      if (!document.activeElement?.closest(".search-container")) {
        showRecentSearches = false;
      }
    }, 150);
  }

  function redirectToPremium() {
    window.location.href = "/premium"
  }
</script>

<aside class="right-sidebar" class:visible={isSidebarVisible}>
  <button type="button" class="toggle-right-sidebar-button" onclick={toggleSidebar} aria-label="Toggle sidebar">
    <svg viewBox="0 0 24 24" width="24" height="24">
      <path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z" fill="currentColor"></path>
    </svg>
  </button>
  <div class="sidebar-content">
    <div class="search-container">
      <div class="search-bar-wrapper">
        <div class="search-bar">
          <div class="search-icon">
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="18"
              height="18"
              viewBox="0 0 24 24"
            >
              <path
                fill="currentColor"
                d="M9.5,3A6.5,6.5 0 0,1 16,9.5C16,11.11 15.41,12.59 14.44,13.73L14.71,14H15.5L20.5,19L19,20.5L14,15.5V14.71L13.73,14.44C12.59,15.41 11.11,16 9.5,16A6.5,6.5 0 0,1 3,9.5A6.5,6.5 0 0,1 9.5,3M9.5,5C7,5 5,7 5,9.5C5,12 7,14 9.5,14C12,14 14,12 14,9.5C14,7 12,5 9.5,5Z"
              />
            </svg>
          </div>
          <input
            type="text"
            placeholder="Search"
            bind:value={searchQuery}
            onfocus={handleInputFocus}
            onblur={handleInputBlur}
            onkeydown={(e) => e.key === "Enter" && handleSearchSubmit()}
          />
        </div>
        {#if showRecentSearches && recentSearches.length > 0}
          <div class="recent-searches-dropdown">
            <ul>
              {#each recentSearches as search (search)}
                <li>
                  <button 
                    type="button" 
                    class="recent-search-button" 
                    onmousedown={() => handleRecentSearchClick(search)}
                  >
                    {search}
                  </button>
                </li>
              {/each}
            </ul>
            <button class="clear-all-button" onmousedown={clearSearches}
              >Clear All</button
            >
          </div>
        {/if}
      </div>
    </div>

    <div class="premium-container">
      <h2>Subscribe to Premium</h2>
      <p>
        Subscribe to unlock new features and if eligible, receive a share of
        revenue.
      </p>
      <button class="subscribe-button" type="button" onclick={redirectToPremium}>Subscribe</button>
    </div>

    <div class="whats-happening">
      <h2>What's happening</h2>
      <div class="trending-container">
        <div class="trending-item live">
          <div class="trending-content">
            <span class="trending-category">LIVE</span>
            <span class="trending-title"
              >From the Desk of Anthony Pompliano</span
            >
          </div>
          <div class="trending-image">
            <img src="https://picsum.photos/400" alt="Anthony Pompliano" />
          </div>
        </div>

        {#if isLoadingTrending}
          <p>Loading trends...</p> 
        {:else if trendingHashtags.length === 0}
          <p>No trending topics right now.</p>
        {:else}
          {#each trendingHashtags as hashtag, index (hashtag)}
            <div id={index.toString()} class="trending-item">
              <div>
                <h3 class="trending-title">{hashtag.text}</h3>
                <span class="trending-posts">{hashtag.thread_count} posts</span>
              </div>
              <div class="more-options">
                <svg
                  xmlns="http://www.w3.org/2000/svg"
                  width="18"
                  height="18"
                  viewBox="0 0 24 24"
                >
                  <path
                    fill="currentColor"
                    d="M12,16A2,2 0 0,1 14,18A2,2 0 0,1 12,20A2,2 0 0,1 10,18A2,2 0 0,1 12,16M12,10A2,2 0 0,1 14,12A2,2 0 0,1 12,14A2,2 0 0,1 10,12A2,2 0 0,1 12,10M12,4A2,2 0 0,1 14,6A2,2 0 0,1 12,8A2,2 0 0,1 10,6A2,2 0 0,1 12,4Z"
                  />
                </svg>
              </div>
            </div>
          {/each}
        {/if}

        <a href="/explore" class="show-more">Show more</a>
      </div>
    </div>

    <div class="who-to-follow">
      <h2>Who to follow</h2>
      {#if isLoadingUserSuggestions}
        <p>Loading suggestions...</p>
      {:else if usersToFollow.length === 0}
        <p>No suggestions available.</p>
      {:else}
        {#each usersToFollow as user, index (user)}
          <div id={index.toString()} class="user-item">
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
              <span class="user-handle">{user.username}</span>
            </div>
            <button type="button" class="follow-button">Follow</button>
          </div>
        {/each}
      {/if}
      <a href="/connect" class="show-more">Show more</a>
    </div>

    <div class="footer-links">
      <a href="/terms" class="footer-link">Terms of Service</a>
      <a href="/privacy" class="footer-link">Privacy Policy</a>
      <a href="/cookies" class="footer-link">Cookie Policy</a>
      <a href="/accessibility" class="footer-link">Accessibility</a>
      <a href="/ads" class="footer-link">Ads info</a>
      <span class="footer-link">More...</span>
      <span class="copyright">© 2024 React, Inc.</span>
    </div>
  </div>
</aside>

<button type="button" class="sidebar-open-button" onclick={toggleSidebar} aria-label="Open sidebar">
  <svg viewBox="0 0 24 24" width="24" height="24">
    <path d="M19.43 12.98c.04-.32.07-.64.07-.98 0-.34-.03-.66-.07-.98l2.11-1.65c.19-.15.24-.42.12-.64l-2-3.46c-.12-.22-.39-.3-.61-.22l-2.49 1c-.52-.4-1.08-.73-1.69-.98l-.38-2.65C14.46 2.18 14.25 2 14 2h-4c-.25 0-.46.18-.49.42l-.38 2.65c-.61.25-1.17.59-1.69.98l-2.49-1c-.23-.09-.49 0-.61.22l-2 3.46c-.13.22-.07.49.12.64l2.11 1.65c-.04.32-.07.65-.07.98 0 .33.03.66.07.98l-2.11 1.65c-.19.15-.24.42-.12.64l2 3.46c.12.22.39.3.61.22l2.49-1c.52.4 1.08.73 1.69.98l.38 2.65c.03.24.24.42.49.42h4c.25 0 .46-.18.49-.42l.38-2.65c.61-.25 1.17-.59 1.69-.98l2.49 1c.23.09.49 0 .61-.22l2-3.46c.12-.22.07-.49-.12-.64l-2.11-1.65zm-7.43 2.52c-1.93 0-3.5-1.57-3.5-3.5s1.57-3.5 3.5-3.5 3.5 1.57 3.5 3.5-1.57 3.5-3.5 3.5z" fill="currentColor"></path>
  </svg>
</button>

<style>
  .right-sidebar {
    width: 350px;
    min-width: 290px;
    height: 100vh;
    overflow-y: auto;
    background-color: var(--bg-color, #000);
    border-left: 1px solid rgb(47, 51, 54);
    display: flex;
    justify-content: flex-start;
    position: relative;
    transition: width 0.3s ease, transform 0.3s ease;
  }

  .sidebar-content {
    width: 88%;
    padding-left: 16px;
    display: flex;
    flex-direction: column;
    gap: 1rem;
    color: var(--text-color, #fff);
  }

  .search-container {
    position: sticky;
    top: 0;
    z-index: 2;
    background-color: var(--bg-color, #000);
    padding: 0.5rem 0;
  }

  .search-bar-wrapper {
    position: relative; 
  }

  .search-bar {
    display: flex;
    align-items: center;
    border: 1px solid var(--gray-color);
    border-radius: 9999px;
    padding: 0.75rem 1rem;
    position: relative; 
    z-index: 1; 
  }

  .search-icon {
    margin-right: 0.75rem;
  }

  .search-bar input {
    background: transparent;
    border: none;
    outline: none;
    width: 100%;
    color: var(--text-color, #fff);
    font-size: 1rem;
  }

  .search-bar input::placeholder {
    color: #6e767d;
  }

  .recent-searches-dropdown {
    position: absolute;
    top: 100%; 
    left: 0;
    right: 0;
    background-color: var(--bg-color, #000);
    border: 1px solid var(--gray-color);
    border-top: none; 
    border-radius: 0 0 16px 16px; 
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
    z-index: 0;
    padding: 0.5rem 0;
    margin-top: -1px;
  }

  .recent-searches-dropdown ul {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .recent-searches-dropdown li {
    padding: 0.75rem 1rem;
    cursor: pointer;
    color: var(--text-color, #fff);
  }

  .recent-searches-dropdown li:hover {
    background-color: rgba(255, 255, 255, 0.05);
  }

  .clear-all-button {
    display: block;
    width: calc(100% - 2rem); 
    margin: 0.5rem 1rem 0.5rem 1rem;
    padding: 0.5rem;
    background-color: transparent;
    color: rgb(29, 155, 240);
    border: 1px solid rgb(29, 155, 240);
    border-radius: 9999px;
    cursor: pointer;
    font-weight: bold;
    text-align: center;
  }

  .clear-all-button:hover {
    background-color: rgba(29, 155, 240, 0.1);
  }

  .recent-search-button {
    background: none;
    border: none;
    padding: 0;
    margin: 0;
    color: inherit;
    font: inherit;
    text-align: left;
    width: 100%;
    cursor: pointer;
    display: block; 
  }

  h2 {
    font-size: 1.25rem;
    font-weight: 800;
    margin-bottom: 0.75rem;
  }

  .premium-container,
  .whats-happening,
  .who-to-follow {
    border: 1px solid var(--gray-color);
    border-radius: 16px;
    padding: 1rem;
    margin-bottom: 1rem;
  }

  .premium-container p {
    font-size: 0.9rem;
    color: var(--dark-gray-color);
    margin-bottom: 1rem;
  }

  .subscribe-button {
    background-color: rgb(29, 155, 240);
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 0.5rem 1rem;
    font-weight: 700;
    font-size: 0.9rem;
    cursor: pointer;
  }

  .trending-container {
    display: flex;
    flex-direction: column;
  }

  .trending-item {
    display: flex;
    padding: 0.75rem 0;
    border-bottom: 1px solid rgba(255, 255, 255, 0.08);
    justify-content: space-between;
  }

  .trending-content {
    display: flex;
    flex-direction: column;
  }

  .trending-category {
    font-size: 0.8rem;
    color: #6e767d;
  }

  .trending-title {
    font-size: 0.95rem;
    font-weight: 700;
    margin: 0.15rem 0;
  }

  .trending-posts {
    font-size: 0.8rem;
    color: #6e767d;
  }

  .trending-item.live {
    display: flex;
    justify-content: space-between;
  }

  .trending-image img {
    width: 60px;
    height: 60px;
    border-radius: 12px;
    object-fit: cover;
  }

  .more-options {
    color: #6e767d;
    cursor: pointer;
    height: 18px;
  }

  .show-more {
    color: rgb(29, 155, 240);
    font-size: 0.9rem;
    padding: 0.75rem 0;
    text-decoration: none;
  }

  .user-item {
    display: flex;
    padding: 0.75rem 0;
    border-bottom: 1px solid rgba(255, 255, 255, 0.08);
    align-items: center;
    width: 100%;
    flex-wrap: nowrap;
  }

  .user-avatar {
    margin-right: 0.75rem;
    flex-shrink: 0;
  }

  .user-avatar img {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
  }

  .user-info {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-width: 0; 
    margin-right: 8px; 
  }

  .user-name-container {
    display: flex;
    align-items: center;
    width: 100%;
    overflow: hidden;
  }

  .user-name {
    font-weight: 700;
    margin-right: 0.25rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 100%;
  }

  .verified-icon {
    margin-left: 2px;
    flex-shrink: 0; 
  }

  .user-handle {
    font-size: 0.85rem;
    color: #6e767d;
    margin-top: 0.1rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 100%;
  }

  .follow-button {
    background-color: white;
    color: black;
    border: none;
    border-radius: 9999px;
    padding: 0.4rem 0.8rem;
    font-weight: 700;
    font-size: 0.85rem;
    cursor: pointer;
    height: fit-content;
    align-self: center;
    flex-shrink: 0; 
    white-space: nowrap;
  }

  .footer-links {
    padding: 0.75rem 1rem;
    font-size: 0.8rem;
  }

  .footer-link {
    color: #6e767d;
    text-decoration: none;
    margin-right: 0.75rem;
    margin-bottom: 0.5rem;
    display: inline-block;
  }

  .copyright {
    display: block;
    color: #6e767d;
    margin-top: 0.5rem;
  }

  @media (max-width: 1280px) { 
    .right-sidebar {
      width: 290px; 
      min-width: 290px;
    }

    .follow-button {
      padding: 0.3rem 0.7rem;
      font-size: 0.8rem;
    }
    
    .user-avatar img {
      width: 36px;
      height: 36px;
    }
  }

  @media (max-width: 1000px) { 
    .right-sidebar {
      width: 270px; 
      min-width: 270px;
    }
    
    .sidebar-content {
      width: 95%;
    }
    
    h2 {
      font-size: 1.1rem;
    }
    
    .premium-container p {
      font-size: 0.8rem;
    }
    
    .trending-title {
      font-size: 0.9rem;
    }

    .user-item {
      padding: 0.5rem 0;
    }
    
    .follow-button {
      padding: 0.25rem 0.6rem;
      font-size: 0.75rem;
    }
    
    .user-avatar img {
      width: 32px;
      height: 32px;
    }
    
    .user-name {
      font-size: 0.9rem;
    }
    
    .user-handle {
      font-size: 0.8rem;
    }
  }

  @media (max-width: 900px) { 
    .right-sidebar {
      position: fixed;
      right: 0;
      top: 0;
      z-index: 1000;
      width: 320px;
      transform: translateX(100%);
      box-shadow: -5px 0 15px rgba(0, 0, 0, 0.1);
    }
    
    .right-sidebar.visible {
      transform: translateX(0);
    }
  }

  @media (max-width: 480px) {
    .right-sidebar {
      width: 100%;
    }
    
    .user-info {
      max-width: 140px;
    }
  }

  .toggle-right-sidebar-button {
    display: none;
    position: absolute;
    top: 10px;
    left: 10px;
    background: none;
    border: none;
    color: var(--text-color);
    padding: 8px;
    border-radius: 50%;
    cursor: pointer;
    z-index: 10;
  }
  
  .toggle-right-sidebar-button:hover {
    background-color: rgba(231, 233, 234, 0.1);
  }
  
  .sidebar-open-button {
    display: none;
    position: fixed;
    bottom: 20px;
    right: 20px;
    width: 50px;
    height: 50px;
    border-radius: 50%;
    background-color: var(--dark-gray-color);
    color: var(--primary-color);
    border: none;
    cursor: pointer;
    z-index: 999;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.3);
    align-items: center;
    justify-content: center;
  }
  
  @media (max-width: 900px) { 
    .toggle-right-sidebar-button {
      display: block;
    }
    
    .sidebar-open-button {
      display: flex;
    }
  }
</style>
