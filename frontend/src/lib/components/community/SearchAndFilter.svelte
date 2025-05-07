<script lang="ts">
  import type { Category } from "$lib/api/dtos/community/response/community.d";

  let { 
    searchQuery: initialSearchQuery, 
    selectedCategories: initialSelectedCategories, 
    allCategories, 
    isLoading = false, 
    onSearchChange, 
    onCategoryChange 
  } = $props<{
    searchQuery: string;
    selectedCategories: string[];
    allCategories: Category[];
    isLoading?: boolean;
    onSearchChange: (query: string) => void;
    onCategoryChange: (categories: string[]) => void;
  }>();

  let showCategoryDropdown = $state(false);
  let searchInputValue = $state(initialSearchQuery);
  let currentSelectedCategories = $state(initialSelectedCategories);

  $effect(() => {
    searchInputValue = initialSearchQuery;
  });

  $effect(() => {
    currentSelectedCategories = initialSelectedCategories;
  });

  function handleSearch() {
    onSearchChange(searchInputValue);
  }

  function handleInputKeyDown(e: KeyboardEvent) {
    if (e.key === "Enter") {
      handleSearch();
    }
  }

  function toggleCategory(categoryId: string) {
    const isSelected = currentSelectedCategories.includes(categoryId);
    const newCategories = isSelected 
      ? currentSelectedCategories.filter(id => id !== categoryId) 
      : [...currentSelectedCategories, categoryId];
    
    onCategoryChange(newCategories);
  }

  function clearAllCategories() {
    onCategoryChange([]);
  }

  function getSelectedCategoryCount() {
    return currentSelectedCategories.length;
  }
</script>

<div class="search-and-filter">
  <div class="search-container">
    <div class="search-input">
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
        placeholder="Search communities"
        bind:value={searchInputValue}
        onkeydown={handleInputKeyDown}
      />
      <button type="button" class="search-button" onclick={handleSearch}>Search</button>
    </div>
  </div>

  <div class="filter-container">
    <div class="filter-dropdown">
      <button 
        type="button"
        class="filter-button" 
        onclick={() => (showCategoryDropdown = !showCategoryDropdown)}
      >
        <span>Categories {getSelectedCategoryCount() > 0 ? `(${getSelectedCategoryCount()})` : ""}</span>
        <svg
          xmlns="http://www.w3.org/2000/svg"
          width="16"
          height="16"
          viewBox="0 0 24 24"
          class:open={showCategoryDropdown}
        >
          <path
            fill="currentColor"
            d="M7.41,8.58L12,13.17L16.59,8.58L18,10L12,16L6,10L7.41,8.58Z"
          />
        </svg>
      </button>

      {#if showCategoryDropdown}
        <div class="dropdown-content">
          <div class="dropdown-header">
            <h3>Filter by Category</h3>
            {#if currentSelectedCategories.length > 0}
              <button type="button" class="clear-button" onclick={clearAllCategories}>
                Clear All
              </button>
            {/if}
          </div>

          <div class="categories-list">
            {#if isLoading}
              <div class="loading-categories">Loading categories...</div>
            {:else if allCategories.length === 0}
              <div class="no-categories">No categories available</div>
            {:else}
              {#each allCategories as category (category.id)}
                <label class="category-checkbox">
                  <input
                    type="checkbox"
                    checked={currentSelectedCategories.includes(category.id)}
                    onchange={() => toggleCategory(category.id)}
                  />
                  <span>{category.name}</span>
                </label>
              {/each}
            {/if}
          </div>
        </div>
      {/if}
    </div>
  </div>
</div>

<style>
  .search-and-filter {
    margin-bottom: 20px;
    display: flex;
    gap: 12px;
    flex-wrap: wrap;
  }

  .search-container {
    flex-grow: 1;
  }

  .search-input {
    position: relative;
    display: flex;
    align-items: center;
  }

  .search-icon {
    position: absolute;
    left: 12px;
    color: var(--gray-color);
  }

  .search-input input {
    flex-grow: 1;
    padding: 10px 10px 10px 40px;
    border: 1px solid var(--gray-color);
    border-radius: 9999px;
    background-color: transparent;
    color: var(--text-color);
    outline: none;
    font-size: 0.95rem;
  }

  .search-input input:focus {
    border-color: var(--dark-gray-color);
  }

  .search-button {
    position: absolute;
    right: 4px;
    padding: 6px 16px;
    background-color: var(--dark-gray-color);
    color: var(--primary-color);
    border: none;
    border-radius: 9999px;
    font-weight: 600;
    cursor: pointer;
  }

  .filter-container {
    position: relative;
    min-width: 150px;
  }

  .filter-dropdown {
    position: relative;
  }

  .filter-button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 10px 16px;
    width: 100%;
    border: 1px solid var(--gray-color);
    border-radius: 9999px;
    background-color: transparent;
    color: var(--text-color);
    cursor: pointer;
    font-size: 0.95rem;
  }

  .filter-button:hover {
    border-color: var(--dark-gray-color);
  }

  .filter-button svg {
    margin-left: 8px;
    transition: transform 0.2s ease;
  }

  .filter-button svg.open {
    transform: rotate(180deg);
  }

  .dropdown-content {
    position: absolute;
    top: calc(100% + 8px);
    right: 0;
    width: 250px;
    max-height: 300px;
    overflow-y: auto;
    background-color: var(--bg-color);
    border: 1px solid var(--gray-color);
    border-radius: 12px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    z-index: 10;
  }

  .dropdown-header {
    padding: 12px 16px;
    border-bottom: 1px solid var(--gray-color);
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .dropdown-header h3 {
    margin: 0;
    font-size: 16px;
    font-weight: 600;
  }

  .clear-button {
    background: none;
    border: none;
    color: var(--dark-gray-color);
    font-size: 14px;
    cursor: pointer;
    padding: 0;
  }

  .categories-list {
    padding: 12px 16px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .loading-categories,
  .no-categories {
    padding: 16px 0;
    text-align: center;
    color: var(--secondary-text-color);
  }

  .category-checkbox {
    display: flex;
    align-items: center;
    cursor: pointer;
  }

  .category-checkbox input {
    margin-right: 10px;
  }

  @media (max-width: 768px) {
    .search-and-filter {
      flex-direction: column;
    }

    .filter-container {
      width: 100%;
    }

    .dropdown-content {
      width: 100%;
    }
  }
</style>