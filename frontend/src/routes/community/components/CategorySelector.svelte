<script lang="ts">
  import type { Category } from "$lib/api/dtos/community/response/community.d";

  let { 
    categories = [], 
    selectedCategories = [], 
    onSelectionChange = (categories: Category[]) => {},
    id = "category-selector" 
  } = $props<{ 
    categories?: Category[]; 
    selectedCategories?: Category[]; 
    onSelectionChange?: (categories: Category[]) => void;
    id?: string;
  }>();

  let searchInput = $state("");
  let showDropdown = $state(false);
  let filteredCategories = $derived(
    searchInput.trim() === ""
      ? categories
      : categories.filter(
          (cat) => cat.name.toLowerCase().includes(searchInput.toLowerCase())
        )
  );

  function toggleCategory(category: Category) {
    const isSelected = selectedCategories.some((cat) => cat.id === category.id);
    let newSelection: Category[];
    
    if (isSelected) {
      newSelection = selectedCategories.filter((cat) => cat.id !== category.id);
    } else {
      newSelection = [...selectedCategories, category];
    }
    
    onSelectionChange(newSelection);
    searchInput = "";
  }

  function removeCategory(category: Category) {
    const newSelection = selectedCategories.filter((cat) => cat.id !== category.id);
    onSelectionChange(newSelection);
  }

  function handleInputFocus() {
    showDropdown = true;
  }

  function handleInputBlur() {
    // Delay hiding the dropdown to allow for click events to register
    setTimeout(() => {
      if (!document.activeElement?.closest(".category-selector")) {
        showDropdown = false;
      }
    }, 100);
  }
</script>

<div class="category-selector">
  <div class="selected-categories">
    {#each selectedCategories as category (category.id)}
      <div class="category-tag">
        <span>{category.name}</span>
        <button 
          type="button" 
          class="remove-category" 
          onclick={() => removeCategory(category)}
          aria-label={`Remove ${category.name}`}
        >
          <svg viewBox="0 0 24 24" width="14" height="14">
            <path 
              fill="currentColor" 
              d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"
            />
          </svg>
        </button>
      </div>
    {/each}
  </div>

  <div class="search-container">
    <input
      type="text"
      placeholder="Search categories..."
      bind:value={searchInput}
      onfocus={handleInputFocus}
      onblur={handleInputBlur}
      id={id} 
    />

    {#if showDropdown && filteredCategories.length > 0}
      <div class="categories-dropdown">
        {#each filteredCategories as category (category.id)}
          {@const isSelected = selectedCategories.some((cat) => cat.id === category.id)}
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div 
            class="category-item" 
            class:selected={isSelected}
            onmousedown={() => toggleCategory(category)} 
          >
            <span>{category.name}</span>
            {#if isSelected}
              <span class="check-icon">
                <svg viewBox="0 0 24 24" width="16" height="16">
                  <path 
                    fill="currentColor" 
                    d="M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41L9 16.17z"
                  />
                </svg>
              </span>
            {/if}
          </div>
        {/each}
      </div>
    {:else if showDropdown && searchInput.trim() !== "" && filteredCategories.length === 0}
      <div class="categories-dropdown">
        <div class="no-results">No categories found</div>
      </div>
    {/if}
  </div>
</div>

<style>
  .category-selector {
    display: flex;
    flex-direction: column;
    width: 100%;
  }

  .selected-categories {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    margin-bottom: 0.5rem;
    min-height: 32px;
  }

  .category-tag {
    background-color: var(--bg-color);
    border: 1px solid var(--input-border-color);
    color: var(--text-color);
    padding: 0.25rem 0.5rem;
    border-radius: var(--rounded-border-radius);
    display: flex;
    align-items: center;
    font-size: 0.875rem;
  }

  .remove-category {
    background: none;
    border: none;
    cursor: pointer;
    color: var(--secondary-text-color);
    padding: 0.125rem;
    margin-left: 0.25rem;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .remove-category:hover {
    color: var(--error-color);
  }

  .search-container {
    position: relative;
    width: 100%;
  }

  input {
    width: 100%;
    padding: 0.75rem;
    border: 1px solid var(--input-border-color);
    border-radius: var(--rounded-border-radius);
    background-color: var(--bg-color);
    color: var(--text-color);
    font-size: 1rem;
    transition: border-color var(--transition-speed);
  }

  input:focus {
    outline: none;
    border-color: var(--focus-border-color);
  }

  .categories-dropdown {
    position: absolute;
    top: 100%;
    left: 0;
    width: 100%;
    max-height: 200px;
    overflow-y: auto;
    background-color: var(--bg-color);
    border: 1px solid var(--input-border-color);
    border-top: none;
    border-radius: 0 0 var(--rounded-border-radius) var(--rounded-border-radius);
    z-index: 10;
  }

  .category-item {
    padding: 0.75rem;
    cursor: pointer;
    display: flex;
    justify-content: space-between;
    align-items: center;
    transition: background-color var(--fast-transition-speed);
  }

  .category-item:hover {
    background-color: var(--light-gray-muted-color);
  }

  .category-item.selected {
    background-color: var(--light-gray-color);
  }

  .check-icon {
    color: var(--dark-gray-color);
  }

  .no-results {
    padding: 0.75rem;
    color: var(--secondary-text-color);
    text-align: center;
  }
</style>