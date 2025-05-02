<script lang="ts">
  import { onMount } from "svelte";
  import contentService from "$lib/api/services/content-service"; 
  import type { TrendingHashtagDTO } from "$lib/api/dtos/content/response/trending-hashtags";
    import type { SuggestedUser } from "$lib/api/dtos/user/response/suggested";
    import userService from "$lib/api/services/user-service";

  let trendingHashtags: TrendingHashtagDTO[];
  let isLoadingTrending = true;
  
  let usersToFollow: SuggestedUser[];
  let isLoadingUserSuggestions = true;

  let searchQuery = "";
  let recentSearches = [];
  let showRecentSearches = false;

  const STORAGE_KEY = "recentSearches";

  onMount(async () => {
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
      isLoadingTrending = false;
    }

  });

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

<aside class="right-sidebar">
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

        {#each trendingHashtags as hashtag, index (hashtag)}
          <div id={index.toString()} class="trending-item">
            <div>
              <span class="trending-category">{hashtag.text}</span>
              <h3 class="trending-title">{hashtag.text}</h3>
              <span class="trending-posts">{hashtag.thread_count}</span>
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

        <a href="/explore" class="show-more">Show more</a>
      </div>
    </div>

    <div class="who-to-follow">
      <h2>Who to follow</h2>
      {#each usersToFollow as user, index (user)}
        <div id={index.toString()} class="user-item">
          <div class="user-avatar">
            <img src={user.profile_image_url} alt={user.username} />
          </div>
          <div class="user-info">
            <div class="user-name-container">
              <span class="user-name">{user.username}</span>
              <!-- {#if true}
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
              {/if} -->
            </div>
            <span class="user-handle">{user.username}</span>
          </div>
          <button type="button" class="follow-button">Follow</button>
        </div>
      {/each}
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
    z-index: 2; /* Ensure dropdown is above other content */
    background-color: var(--bg-color, #000);
    padding: 0.5rem 0;
  }

  .search-bar-wrapper {
    position: relative; /* Needed for absolute positioning of dropdown */
  }

  .search-bar {
    display: flex;
    align-items: center;
    border: 1px solid var(--gray-color);
    border-radius: 9999px;
    padding: 0.75rem 1rem;
    position: relative; /* To potentially layer focus styles if needed */
    z-index: 1; /* Keep input above dropdown background if overlapping */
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
    top: 100%; /* Position below the search bar */
    left: 0;
    right: 0;
    background-color: var(--bg-color, #000);
    border: 1px solid var(--gray-color);
    border-top: none; /* Avoid double border with search bar */
    border-radius: 0 0 16px 16px; /* Match bottom corners */
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
    z-index: 0; /* Below the input field itself */
    padding: 0.5rem 0;
    margin-top: -1px; /* Overlap slightly to connect visually */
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
    width: calc(100% - 2rem); /* Full width minus padding */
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

  /* Add styles for the recent search button */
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
    display: block; /* Ensure it behaves like a block element within the li */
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
  }

  .user-avatar {
    margin-right: 0.75rem;
  }

  .user-avatar img {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
  }

  .user-info {
    display: flex;
    flex-direction: column;
    flex: 1;
  }

  .user-name-container {
    display: flex;
    align-items: center;
  }

  .user-name {
    font-weight: 700;
    margin-right: 0.25rem;
  }

  /* .verified-icon {
    margin-left: 2px;
  } */

  /* .user-tag, */
  .user-handle {
    font-size: 0.9rem;
    color: #6e767d;
    margin-top: 0.1rem;
  }

  .follow-button {
    background-color: white;
    color: black;
    border: none;
    border-radius: 9999px;
    padding: 0.4rem 1rem;
    font-weight: 700;
    font-size: 0.85rem;
    cursor: pointer;
    height: fit-content;
    align-self: center;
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
</style>
