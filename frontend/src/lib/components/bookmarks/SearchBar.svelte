<script lang="ts">
  interface Props {
    searchQuery: string;
  }
  let { searchQuery = $bindable() } = $props();
</script>

<div class="search-bar-container">
  <input
    type="search"
    bind:value={searchQuery}
    placeholder="Search your bookmarks..."
    class="search-input"
    aria-label="Search bookmarks"
  />
  <svg class="search-icon" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
    <path d="M15.5 14h-.79l-.28-.27A6.471 6.471 0 0 0 16 9.5 6.5 6.5 0 1 0 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"/>
  </svg>
</div>

<style>
  .search-bar-container {
    position: relative;
    display: flex;
    align-items: center;
    margin: 1.5rem;
    background-color: var(--bg-color);
    border: 1px solid var(--input-border-color);
    border-radius: 1rem;
    padding: 0.5rem 1rem;
    box-shadow: 0 1px 3px rgba(0,0,0,0.1); 
  }

  .search-input {
    width: 100%;
    border: none;
    outline: none;
    background-color: transparent;
    color: var(--text-color);
    font-size: 1rem;
    padding: 0.5rem;
  }

  .search-input::placeholder {
    color: var(--gray-color);
  }

  .search-icon {
    width: 20px;
    height: 20px;
    fill: var(--text-color);
    margin-left: 0.5rem;
  }
</style>
