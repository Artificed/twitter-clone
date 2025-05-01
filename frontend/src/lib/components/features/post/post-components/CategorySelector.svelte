<script lang="ts">
  import contentService from "$lib/api/services/content-service";
  import { createEventDispatcher, onMount } from "svelte";
  import type { CategoryDTO } from "$lib/api/dtos/content/response/thread-display.d";

  const { selectedCategories = [] }: { selectedCategories: string[] } =
    $props();

  let availableCategories = $state<CategoryDTO[]>([]);
  let isLoading = $state(true);
  let error = $state<string | null>(null);

  const dispatch = createEventDispatcher<{
    categoryToggle: { categoryId: string };
    availableCategoriesUpdate: { categories: CategoryDTO[] };
  }>();

  onMount(async () => {
    isLoading = true;
    error = null;
    const response = await contentService.getCategories();
    if (response.statusCode === 200 && response.payload) {
      availableCategories = response.payload.categories;
      dispatch("availableCategoriesUpdate", {
        categories: availableCategories,
      });
    } else {
      console.error("Failed to fetch categories:", response.error);
      error = "Failed to load categories.";
      dispatch("availableCategoriesUpdate", { categories: [] });
    }
    isLoading = false;
  });

  let showDropdown = $state(false);

  function toggleCategory(categoryId: string) {
    dispatch("categoryToggle", { categoryId });
  }

  function toggleDropdown() {
    showDropdown = !showDropdown;
  }

  function handleClickOutside(event: MouseEvent) {
    const target = event.target as HTMLElement;
    if (!target.closest(".category-selector")) {
      showDropdown = false;
    }
  }
</script>

<svelte:window on:click={handleClickOutside} />

<div class="category-selector">
  <button
    type="button"
    class="media-button"
    title="Add category"
    aria-label="Add category"
    onclick={toggleDropdown}
    aria-haspopup="true"
    aria-expanded={showDropdown}
  >
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <g>
        <path
          d="M3 6.25c0-.966.784-1.75 1.75-1.75h14.5c.966 0 1.75.784 1.75 1.75v12.5c0 .966-.784 1.75-1.75 1.75H4.75C3.784 20.5 3 19.716 3 18.75V6.25zm1.75-.25c-.136 0-.25.114-.25.25v12.5c0 .136.114.25.25.25h14.5c.136 0 .25-.114.25-.25V6.25c0-.136-.114-.25-.25-.25H4.75zM9 9h6v2H9V9zm3 4h3v2h-3v-2zm-3 0h2v2H9v-2z"
        ></path>
      </g>
    </svg>
  </button>

  {#if showDropdown}
    <div class="dropdown-content">
      {#if isLoading}
        <span class="loading-message">Loading categories...</span>
      {:else if error}
        <span class="error-message">{error}</span>
      {:else if availableCategories.length === 0}
        <span class="empty-message">No categories available.</span>
      {:else}
        {#each availableCategories as category (category.id)}
          <button
            type="button"
            class="category-option"
            class:selected={selectedCategories.includes(category.id)}
            onclick={() => toggleCategory(category.id)}
            role="option"
            aria-selected={selectedCategories.includes(category.id)}
          >
            {#if selectedCategories.includes(category.id)}
              <svg
                viewBox="0 0 24 24"
                aria-hidden="true"
                class="category-check"
              >
                <g>
                  <path
                    d="M9 20c-.264 0-.52-.104-.707-.293l-4.785-4.785c-.39-.39-.39-1.023 0-1.414s1.023-.39 1.414 0l3.946 3.945L18.075 4.41c.32-.45.94-.558 1.395-.24.45.318.56.942.24 1.394L9.817 19.577c-.17.24-.438.395-.732.42-.028.002-.057.003-.085.003z"
                  ></path>
                </g>
              </svg>
            {/if}
            {category.name}
          </button>
        {/each}
      {/if}
    </div>
  {/if}
</div>

<style>
  .category-selector {
    position: relative;
  }

  .media-button {
    background: none;
    border: none;
    color: var(--text-color);
    width: 34px;
    height: 34px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background-color var(--fast-transition-speed);
    padding: 0;
  }

  .media-button:hover {
    background-color: var(--light-gray-muted-color);
  }

  .media-button svg {
    width: 20px;
    height: 20px;
    fill: currentColor;
  }

  .dropdown-content {
    position: absolute;
    bottom: 100%; 
    left: 50%;
    transform: translateX(-50%);
    margin-bottom: 5px;
    min-width: 160px;
    background-color: var(--bg-color);
    box-shadow: 0px 4px 12px 0px rgba(0, 0, 0, 0.15);
    border-radius: var(--rounded-border-radius);
    z-index: 1000;
    border: 1px solid var(--light-gray-color);
    max-height: 250px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
  }

  .category-option {
    background: none;
    border: none;
    font-family: inherit;
    font-size: 14px;
    color: inherit;
    text-align: left;
    width: 100%;
    padding: 8px 12px;
    cursor: pointer;
    position: relative;
    padding-left: 35px;
  }

  .category-option:hover {
    background-color: var(--light-gray-muted-color);
  }

  .category-option.selected {
    font-weight: bold;
  }

  .category-option:focus {
    outline: 2px solid;
    outline-offset: -2px;
    background-color: var(--light-gray-muted-color);
  }

  .category-check {
    position: absolute;
    left: 10px;
    top: 50%;
    transform: translateY(-50%);
    width: 16px;
    height: 16px;
    fill: var(--text-color);
  }

  .loading-message,
  .error-message,
  .empty-message {
    padding: 12px 16px;
    color: var(--text-muted-color);
    font-style: italic;
  }
</style>