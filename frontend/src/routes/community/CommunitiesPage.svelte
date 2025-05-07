<script lang="ts">
  import { onMount } from "svelte";
  import communityService from "$lib/api/services/community-service";
  import type { CommunityPreview, Category } from "$lib/api/dtos/community/response/community.d";
  import CommunityList from "$lib/components/community/CommunityList.svelte";
  import SearchAndFilter from "$lib/components/community/SearchAndFilter.svelte";
  
  // State variables for handling different community lists
  let activeTab = $state("all"); // "all", "joined", "pending"
  
  // Community data
  let allCommunities = $state<CommunityPreview[]>([]);
  let joinedCommunities = $state<CommunityPreview[]>([]);
  let pendingCommunities = $state<CommunityPreview[]>([]);
  let filteredCommunities = $state<CommunityPreview[]>([]);
  
  // Search and filter
  let searchQuery = $state("");
  let selectedCategories = $state<string[]>([]);
  let allCategories = $state<Category[]>([]);
  
  // Pagination
  let pageSize = $state(25);
  let currentPage = $state(1);
  let totalPages = $state(1);
  let totalItems = $state(0);
  
  // Loading states
  let isLoadingAll = $state(true);
  let isLoadingJoined = $state(true);
  let isLoadingPending = $state(true);
  let isLoadingCategories = $state(true);
  
  // Error states
  let error = $state("");
  
  onMount(async () => {
    // Load categories for filtering
    try {
      isLoadingCategories = true;
      const categoriesResponse = await communityService.getAllCommunityCategories();
      if (categoriesResponse.statusCode === 200) {
        allCategories = categoriesResponse.payload.categories;
      } else {
        console.error("Failed to load categories:", categoriesResponse.error);
      }
    } catch (err) {
      console.error("Error loading categories:", err);
    } finally {
      isLoadingCategories = false;
    }
    
    // Load initial data based on active tab
    loadCommunities();
  });
  
  async function loadCommunities() {
    error = "";
    
    if (activeTab === "all") {
      await loadAllCommunities();
    } else if (activeTab === "joined") {
      await loadJoinedCommunities();
    } else if (activeTab === "pending") {
      await loadPendingCommunities();
    }
    
    applyFilters();
  }
  
  async function loadAllCommunities() {
    try {
      isLoadingAll = true;
      const response = await communityService.getAllCommunities({
        page: currentPage,
        limit: pageSize
      });
      
      if (response.statusCode === 200) {
        allCommunities = response.payload.communities;
        totalItems = response.payload.total;
        totalPages = Math.ceil(response.payload.total / response.payload.limit);
      } else {
        error = `Failed to load communities: ${response.error}`;
      }
    } catch (err) {
      error = "Error loading communities. Please try again.";
      console.error("Error loading all communities:", err);
    } finally {
      isLoadingAll = false;
    }
  }
  
  async function loadJoinedCommunities() {
    try {
      isLoadingJoined = true;
      const response = await communityService.getJoinedCommunities({
        page: currentPage,
        limit: pageSize
      });
      
      if (response.statusCode === 200) {
        joinedCommunities = response.payload.communities;
        totalItems = response.payload.total;
        totalPages = Math.ceil(response.payload.total / response.payload.limit);
      } else {
        error = `Failed to load joined communities: ${response.error}`;
      }
    } catch (err) {
      error = "Error loading joined communities. Please try again.";
      console.error("Error loading joined communities:", err);
    } finally {
      isLoadingJoined = false;
    }
  }
  
  async function loadPendingCommunities() {
    try {
      isLoadingPending = true;
      const response = await communityService.getPendingJoinCommunities({
        page: currentPage,
        limit: pageSize
      });
      
      if (response.statusCode === 200) {
        pendingCommunities = response.payload.communities;
        totalItems = response.payload.total;
        totalPages = Math.ceil(response.payload.total / response.payload.limit);
      } else {
        error = `Failed to load pending communities: ${response.error}`;
      }
    } catch (err) {
      error = "Error loading pending communities. Please try again.";
      console.error("Error loading pending communities:", err);
    } finally {
      isLoadingPending = false;
    }
  }
  
  // Handle tab change
  function handleTabChange(tab: string) {
    if (tab !== activeTab) {
      activeTab = tab;
      currentPage = 1; // Reset to first page when changing tabs
      loadCommunities();
    }
  }
  
  // Handle pagination change
  function handlePageChange(newPage: number) {
    currentPage = newPage;
    loadCommunities();
  }
  
  // Handle page size change
  function handlePageSizeChange(newSize: number) {
    pageSize = newSize;
    currentPage = 1; // Reset to first page when changing page size
    loadCommunities();
  }
  
  // Apply search and category filters
  function applyFilters() {
    let communitiesToFilter: CommunityPreview[] = [];
    
    if (activeTab === "all") {
      communitiesToFilter = [...allCommunities];
    } else if (activeTab === "joined") {
      communitiesToFilter = [...joinedCommunities];
    } else if (activeTab === "pending") {
      communitiesToFilter = [...pendingCommunities];
    }
    
    // Apply search filter
    if (searchQuery) {
      const query = searchQuery.toLowerCase();
      communitiesToFilter = communitiesToFilter.filter(community => 
        community.name.toLowerCase().includes(query) || 
        community.description.toLowerCase().includes(query)
      );
    }
    
    // Apply category filter
    if (selectedCategories.length > 0) {
      communitiesToFilter = communitiesToFilter.filter(community => 
        community.categories.some(category => 
          selectedCategories.includes(category.id)
        )
      );
    }
    
    filteredCommunities = communitiesToFilter;
  }
  
  // Handle search query change
  function handleSearchChange(query: string) {
    searchQuery = query;
    applyFilters();
  }
  
  // Handle category selection change
  function handleCategoryChange(categories: string[]) {
    selectedCategories = categories;
    applyFilters();
  }
  
  // Navigate to create community page
  function navigateToCreateCommunity() {
    // Placeholder - will be implemented later
    window.location.href = "/communities/create";
  }
  
  // Computed property to determine which list to show based on active tab
  const currentCommunityList = $derived(activeTab === "joined" 
    ? joinedCommunities 
    : activeTab === "pending"
    ? pendingCommunities
    : allCommunities);
    
  const isLoadingCurrentTab = $derived(activeTab === "joined" 
    ? isLoadingJoined 
    : activeTab === "pending" 
    ? isLoadingPending 
    : isLoadingAll);
</script>

<div class="communities-page">
  <header class="page-header">
    <h1>Communities</h1>
    <button type="button" class="create-button" onclick={navigateToCreateCommunity}>Create Community</button>
  </header>
  
  <SearchAndFilter
    searchQuery={searchQuery}
    selectedCategories={selectedCategories}
    allCategories={allCategories}
    onSearchChange={handleSearchChange}
    onCategoryChange={handleCategoryChange}
    isLoading={isLoadingCategories}
  />
  
  <div class="tabs">
    <button 
      type="button" 
      class="tab-button" 
      class:active={activeTab === "all"}
      onclick={() => handleTabChange("all")}
    >
      All Communities
    </button>
    <button 
      type="button" 
      class="tab-button" 
      class:active={activeTab === "joined"}
      onclick={() => handleTabChange("joined")}
    >
      My Communities
    </button>
    <button 
      type="button" 
      class="tab-button" 
      class:active={activeTab === "pending"}
      onclick={() => handleTabChange("pending")}
    >
      Pending Requests
    </button>
  </div>
  
  {#if error}
    <div class="error-message">
      {error}
    </div>
  {/if}
  
  <CommunityList
    communities={searchQuery || selectedCategories.length ? filteredCommunities : currentCommunityList}
    pageSize={pageSize}
    currentPage={currentPage}
    totalPages={totalPages}
    totalItems={totalItems}
    isLoading={isLoadingCurrentTab}
    onPageChange={handlePageChange}
    onPageSizeChange={handlePageSizeChange}
  />
</div>

<style>
  .communities-page {
    color: var(--text-color);
    padding: 20px;
    width: 100%;
    max-width: 1200px;
    margin: 0 auto;
  }
  
  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 24px;
  }
  
  h1 {
    font-size: 24px;
    font-weight: 700;
  }
  
  .create-button {
    background-color: var(--dark-gray-color);
    color: var(--primary-color);
    border: none;
    border-radius: 9999px;
    padding: 8px 16px;
    font-weight: 700;
    cursor: pointer;
    font-size: 14px;
  }
  
  .create-button:hover {
    opacity: 0.9;
  }
  
  .tabs {
    display: flex;
    border-bottom: 1px solid var(--border-color);
    margin-bottom: 16px;
  }
  
  .tab-button {
    background: none;
    border: none;
    padding: 12px 16px;
    font-size: 16px;
    color: var(--text-color);
    cursor: pointer;
    position: relative;
    font-weight: 500;
  }
  
  .tab-button:hover {
    background-color: rgba(231, 233, 234, 0.1);
  }
  
  .tab-button.active {
    font-weight: 700;
  }
  
  .tab-button.active::after {
    content: "";
    position: absolute;
    bottom: -1px;
    left: 0;
    right: 0;
    height: 3px;
    background-color: var(--dark-gray-color);
    border-radius: 3px;
  }
  
  .error-message {
    color: var(--error-color);
    padding: 16px;
    margin: 16px 0;
    border: 1px solid var(--error-color);
    border-radius: 8px;
    background-color: rgba(239, 68, 68, 0.1);
  }
  
  @media (max-width: 768px) {
    .page-header {
      flex-direction: column;
      align-items: flex-start;
      gap: 12px;
      margin-bottom: 16px;
    }
    
    .tabs {
      width: 100%;
      overflow-x: auto;
    }
    
    .tab-button {
      padding: 10px 12px;
      font-size: 14px;
      white-space: nowrap;
    }
  }
</style>