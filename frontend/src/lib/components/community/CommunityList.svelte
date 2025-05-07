<script lang="ts">
  import type { CommunityPreview } from "$lib/api/dtos/community/response/community.d";
  import CommunityPreviewComponent from "./CommunityPreview.svelte";
  
  let { 
    communities = [], 
    pageSize = 25, 
    currentPage = 1, 
    totalPages = 1, 
    totalItems = 0, 
    isLoading = false, 
    onPageChange, 
    onPageSizeChange,
    showJoinButton = true // Added showJoinButton prop
  } = $props<{
    communities?: CommunityPreview[];
    pageSize?: number;
    currentPage?: number;
    totalPages?: number;
    totalItems?: number;
    isLoading?: boolean;
    onPageChange: (page: number) => void;
    onPageSizeChange: (size: number) => void;
    showJoinButton?: boolean;
  }>();
  
  const pageSizeOptions = [25, 30, 35];
  
  // Calculate pagination range
  const getPaginationRange = () => {
    let start = Math.max(1, currentPage - 2);
    let end = Math.min(totalPages, start + 4);
    
    // Adjust start if we're near the end
    if (end === totalPages) {
      start = Math.max(1, end - 4);
    }
    
    const range: number[] = [];
    for (let i = start; i <= end; i++) {
      range.push(i);
    }
    
    return range;
  };
  
  let showPagination = $derived(totalItems > pageSize);
  let paginationRange = $derived(getPaginationRange());
  let startItem = $derived((currentPage - 1) * pageSize + 1);
  let endItem = $derived(Math.min(startItem + pageSize - 1, totalItems));
  
  function handlePageSizeChange(event: Event) {
    const target = event.target as HTMLSelectElement;
    onPageSizeChange(parseInt(target.value, 10));
  }
</script>

<div class="community-list">
  {#if isLoading}
    <div class="loading-spinner">
      <div class="spinner"></div>
      <span>Loading communities...</span>
    </div>
  {:else if communities.length === 0}
    <div class="no-communities">
      <p>No communities found</p>
    </div>
  {:else}
    <div class="communities-container">
      {#each communities as community, index(community)}
        <CommunityPreviewComponent {community} {showJoinButton} />
      {/each}
    </div>
    
    {#if showPagination}
      <div class="pagination-container">
        <div class="pagination-info">
          <span>Showing {startItem} to {endItem} of {totalItems} communities</span>
          <div class="page-size-selector">
            <label for="pageSize">Show:</label>
            <select 
              id="pageSize" 
              bind:value={pageSize} 
              onchange={handlePageSizeChange}
            >
              {#each pageSizeOptions as size}
                <option value={size}>{size}</option>
              {/each}
            </select>
          </div>
        </div>
        
        <div class="pagination-controls">
          <button 
            type="button"
            class="page-button"
            disabled={currentPage === 1} 
            onclick={() => onPageChange(1)}
          >
            &laquo;
          </button>
          
          <button 
            type="button"
            class="page-button"
            disabled={currentPage === 1} 
            onclick={() => onPageChange(currentPage - 1)}
          >
            &lsaquo;
          </button>
          
          {#each paginationRange as page}
            <button 
              type="button"
              class="page-button" 
              class:active={page === currentPage} 
              onclick={() => onPageChange(page)}
            >
              {page}
            </button>
          {/each}
          
          <button 
            type="button"
            class="page-button"
            disabled={currentPage === totalPages} 
            onclick={() => onPageChange(currentPage + 1)}
          >
            &rsaquo;
          </button>
          
          <button 
            type="button"
            class="page-button"
            disabled={currentPage === totalPages} 
            onclick={() => onPageChange(totalPages)}
          >
            &raquo;
          </button>
        </div>
      </div>
    {/if}
  {/if}
</div>

<style>
  .community-list {
    margin-top: 16px;
  }
  
  .loading-spinner {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 40px 0;
    color: var(--secondary-text-color);
  }
  
  .spinner {
    width: 40px;
    height: 40px;
    border: 3px solid var(--gray-color);
    border-radius: 50%;
    border-top-color: var(--dark-gray-color);
    animation: spin 1s linear infinite;
    margin-bottom: 12px;
  }
  
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  
  .no-communities {
    text-align: center;
    padding: 40px 0;
    color: var(--secondary-text-color);
  }
  
  .communities-container {
    border: 1px solid var(--border-color);
    border-radius: 8px;
    overflow: hidden;
  }
  
  .communities-container > :global(*:first-child) {
    border-top: none;
  }
  
  .communities-container > :global(*:last-child) {
    border-bottom: none;
  }
  
  .pagination-container {
    margin-top: 20px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  
  .pagination-info {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 14px;
    color: var(--secondary-text-color);
  }
  
  .page-size-selector {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  
  .page-size-selector select {
    padding: 4px 8px;
    border-radius: 4px;
    border: 1px solid var(--gray-color);
    background-color: transparent;
    color: var(--text-color);
  }
  
  .pagination-controls {
    display: flex;
    justify-content: center;
    gap: 4px;
  }
  
  .page-button {
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    border: 1px solid var(--border-color);
    border-radius: 4px;
    background-color: transparent;
    color: var(--text-color);
    cursor: pointer;
    font-size: 14px;
    transition: background-color 0.2s;
  }
  
  .page-button:hover:not(:disabled) {
    background-color: var(--hover-overlay-color);
  }
  
  .page-button.active {
    background-color: var(--dark-gray-color);
    color: var(--primary-color);
    border-color: var(--dark-gray-color);
  }
  
  .page-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  
  @media (max-width: 768px) {
    .pagination-info {
      flex-direction: column;
      align-items: flex-start;
      gap: 8px;
    }
    
    .pagination-controls {
      overflow-x: auto;
      width: 100%;
      justify-content: flex-start;
      padding-bottom: 4px;
    }
  }
</style>