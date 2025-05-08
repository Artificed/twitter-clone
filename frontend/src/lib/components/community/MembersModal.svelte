<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import communityService from "$lib/api/services/community-service";
  import type { MemberSummary } from "$lib/api/dtos/community/response/community.d";
  import { toastStore } from "$lib/stores/toastStore";
  import LoadingSpinner from "../ui/LoadingSpinner.svelte";

  let { 
    communityId, 
    onClose,
    userRole 
  } = $props<{ 
    communityId: string; 
    onClose: () => void;
    userRole: string;
  }>();
  
  let allCommunityMembersFromAPI = $state<MemberSummary[]>([]);
  let filteredMembers = $state<MemberSummary[]>([]); // This is the paginated list for display
  let isLoading = $state(true);
  let error = $state("");
  let activeTab = $state("members");
  let searchQuery = $state("");
  let currentPage = $state(1); // For the current view/tab
  let pageSize = $state(25);
  
  let totalItemsInCurrentView = $state(0);
  let totalPagesForCurrentView = $state(1);

  let isPromoting = $state(false);
  let isDemoting = $state(false);
  
  function handleOutsideClick(event: MouseEvent) {
    if (event.target === event.currentTarget) {
      onClose();
    }
  }
  
  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Escape") {
      onClose();
    }
  }
  
  onMount(() => {
    initialLoadMembers();
    document.addEventListener("keydown", handleKeydown);
    
    return () => {
      document.removeEventListener("keydown", handleKeydown);
    };
  });

  async function initialLoadMembers() {
    isLoading = true;
    error = "";
    try {
      // Attempt to fetch all members. Adjust limit as necessary or implement
      // progressive loading if communities can be extremely large.
      const response = await communityService.getCommunityMembers({
        community_id: communityId,
        limit: 10000, // Assuming a large limit fetches most/all members
        offset: 0
      });
      
      if (response.statusCode === 200) {
        allCommunityMembersFromAPI = response.payload.members;
        updateFilteredAndPaginatedView();
      } else {
        error = `Failed to load members: ${response.error}`;
      }
    } catch (e) {
      console.error("Error loading members:", e);
      error = "Failed to load members. Please try again.";
    } finally {
      isLoading = false;
    }
  }

  function updateFilteredAndPaginatedView() {
    let processedMembers = [...allCommunityMembersFromAPI];
    
    // 1. Filter by search query
    if (searchQuery) {
      const query = searchQuery.toLowerCase();
      processedMembers = processedMembers.filter(member => 
        member.name.toLowerCase().includes(query) || 
        member.username.toLowerCase().includes(query)
      );
    }
    
    // 2. Filter by active tab (role)
    if (activeTab === "moderators") {
      processedMembers = processedMembers.filter(member => member.role === "moderator");
    } else if (activeTab === "members") {
      processedMembers = processedMembers.filter(member => member.role === "member");
    }
    
    // 3. Update total items and pages for the current view
    totalItemsInCurrentView = processedMembers.length;
    totalPagesForCurrentView = Math.ceil(totalItemsInCurrentView / pageSize) || 1;
    
    // 4. Ensure currentPage is valid
    if (currentPage > totalPagesForCurrentView) {
      currentPage = totalPagesForCurrentView;
    }
    if (currentPage < 1 && totalPagesForCurrentView > 0) {
      currentPage = 1;
    }
     if (totalItemsInCurrentView === 0) { // Handles empty list
        currentPage = 1;
        totalPagesForCurrentView = 1;
    }

    // 5. Paginate the processedMembers for display
    const startIndex = (currentPage - 1) * pageSize;
    const endIndex = startIndex + pageSize;
    filteredMembers = processedMembers.slice(startIndex, endIndex);
  }
  
  function handleTabChange(tab: string) {
    activeTab = tab;
    currentPage = 1; // Reset page when tab changes
    updateFilteredAndPaginatedView();
  }
  
  function handleSearch(event: Event) {
    const target = event.target as HTMLInputElement;
    searchQuery = target.value;
    currentPage = 1; // Reset page when search query changes
    updateFilteredAndPaginatedView();
  }
  
  function handlePageChange(newPage: number) {
    if (newPage >= 1 && newPage <= totalPagesForCurrentView && newPage !== currentPage) {
      currentPage = newPage;
      updateFilteredAndPaginatedView();
    }
  }
  
  function handlePageSizeChange(event: Event) {
    const target = event.target as HTMLSelectElement;
    pageSize = parseInt(target.value);
    currentPage = 1; // Reset page when page size changes
    updateFilteredAndPaginatedView();
  }
  
  function navigateToProfile(userId: string) {
    navigate(`/profile/${userId}`);
    onClose();
  }
  
  async function promoteMember(userId: string) {
    if (isPromoting) return;
    
    try {
      isPromoting = true;
      
      const response = await communityService.promoteMember({
        community_id: communityId,
        user_id: userId
      });
      
      if (response.statusCode === 200) {
        allCommunityMembersFromAPI = allCommunityMembersFromAPI.map(member => 
          member.id === userId 
            ? { ...member, role: "moderator" } 
            : member
        );
        updateFilteredAndPaginatedView();
        toastStore.show(
          "Success", 
          "Member promoted to moderator",
          "success"
        );
      } else {
        toastStore.show(
          "Error", 
          `Failed to promote member: ${response.error}`,
          "error"
        );
      }
    } catch (e) {
      console.error("Error promoting member:", e);
      toastStore.show(
        "Error", 
        "Failed to promote member",
        "error"
      );
    } finally {
      isPromoting = false;
    }
  }
  
  async function demoteModerator(userId: string) {
    if (isDemoting) return;
    
    try {
      isDemoting = true;
      
      const response = await communityService.demoteModerator({
        community_id: communityId,
        user_id: userId
      });
      
      if (response.statusCode === 200) {
        allCommunityMembersFromAPI = allCommunityMembersFromAPI.map(member => 
          member.id === userId 
            ? { ...member, role: "member" } 
            : member
        );
        updateFilteredAndPaginatedView();
        toastStore.show(
          "Success", 
          "Moderator demoted to member",
          "success"
        );
      } else {
        toastStore.show(
          "Error", 
          `Failed to demote moderator: ${response.error}`,
          "error"
        );
      }
    } catch (e) {
      console.error("Error demoting moderator:", e);
      toastStore.show(
        "Error", 
        "Failed to demote moderator",
        "error"
      );
    } finally {
      isDemoting = false;
    }
  }
</script>

<div class="modal-backdrop" onclick={handleOutsideClick} onmousedown={handleOutsideClick} role="presentation">
  <div class="modal-content" role="dialog" aria-modal="true" aria-labelledby="modal-title">
    <div class="modal-header">
      <h2 id="modal-title" class="modal-title">Community Members</h2>
      <button type="button" class="close-button" onclick={onClose} aria-label="Close">
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <g>
            <path d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"></path>
          </g>
        </svg>
      </button>
    </div>

    <div class="modal-tabs">
      <button
        type="button"
        class="tab-button"
        class:active={activeTab === "members"}
        onclick={() => handleTabChange("members")}
      >
        Members
      </button>
      <button
        type="button"
        class="tab-button"
        class:active={activeTab === "moderators"}
        onclick={() => handleTabChange("moderators")}
      >
        Moderators
      </button>
    </div>

    <div class="search-container">
      <input
        type="text"
        class="search-input"
        placeholder="Search members..."
        value={searchQuery}
        oninput={handleSearch}
      />
    </div>

    <div class="members-list-container">
      {#if isLoading}
        <div class="loading-container">
          <LoadingSpinner />
        </div>
      {:else if error}
        <div class="error-message">{error}</div>
      {:else if filteredMembers.length === 0}
        <div class="empty-state">
          {#if searchQuery && totalItemsInCurrentView === 0}
            No members found matching your search.
          {:else if activeTab === "members"}
            No members in this community yet.
          {:else if activeTab === "moderators"}
            No moderators in this community yet.
          {/if}
        </div>
      {:else}
        <div class="members-list">
          {#each filteredMembers as member}
            <div class="member-item">
              <div 
                class="member-info" 
                onclick={() => navigateToProfile(member.id)}
                onkeydown={(e) => e.key === 'Enter' && navigateToProfile(member.id)}
                tabindex="0"
                role="button"
              >
                <div class="member-avatar">
                  <img 
                    src={member.profile_image_url || "https://via.placeholder.com/40"} 
                    alt={member.name} 
                  />
                </div>
                <div class="member-details">
                  <div class="member-name">
                    {member.name}
                    {#if member.is_verified}
                      <span class="verified-badge">
                        <svg viewBox="0 0 24 24" aria-label="Verified account" width="14" height="14">
                          <g fill="currentColor">
                            <path d="M22.5 12.5c0-1.58-.875-2.95-2.148-3.6.154-.435.238-.905.238-1.4 0-2.21-1.71-3.998-3.818-3.998-.47 0-.92.084-1.336.25C14.818 2.415 13.51 1.5 12 1.5s-2.816.917-3.437 2.25c-.415-.165-.866-.25-1.336-.25-2.11 0-3.818 1.79-3.818 4 0 .494.083.964.237 1.4-1.272.65-2.147 2.018-2.147 3.6 0 1.495.782 2.798 1.942 3.486-.02.17-.032.34-.032.514 0 2.21 1.708 4 3.818 4 .47 0 .92-.086 1.335-.25.62 1.334 1.926 2.25 3.437 2.25 1.512 0 2.818-.916 3.437-2.25.415.163.865.248 1.336.248 2.11 0 3.818-1.79 3.818-4 0-.174-.012-.344-.033-.513 1.158-.687 1.943-1.99 1.943-3.484zm-6.616-3.334l-4.334 6.5c-.145.217-.382.334-.625.334-.143 0-.288-.04-.416-.126l-.115-.094-2.415-2.415c-.293-.293-.293-.768 0-1.06s.768-.294 1.06 0l1.77 1.767 3.825-5.74c.23-.345.696-.436 1.04-.207.346.23.44.696.21 1.04z"></path>
                          </g>
                        </svg>
                      </span>
                    {/if}
                  </div>
                  <div class="member-username">@{member.username}</div>
                  <div class="member-role">{member.role}</div>
                </div>
              </div>
              
              {#if userRole === "owner" && activeTab === "members" && member.role === "member"}
                <button 
                  type="button" 
                  class="action-button promote-button" 
                  onclick={() => promoteMember(member.id)} 
                  disabled={isPromoting}
                >
                  Promote to Moderator
                </button>
              {:else if userRole === "owner" && activeTab === "moderators" && member.role === "moderator"}
                <button 
                  type="button" 
                  class="action-button demote-button" 
                  onclick={() => demoteModerator(member.id)} 
                  disabled={isDemoting}
                >
                  Demote to Member
                </button>
              {/if}
            </div>
          {/each}
        </div>
      {/if}
    </div>
    
    {#if totalPagesForCurrentView > 1}
      <div class="pagination">
        <div class="page-size">
          <select 
            class="page-size-select" 
            value={pageSize} 
            onchange={handlePageSizeChange}
          >
            <option value="25">25 per page</option>
            <option value="30">30 per page</option>
            <option value="35">35 per page</option>
          </select>
        </div>
        
        <div class="pagination-controls">
          <button 
            type="button" 
            class="pagination-button" 
            disabled={currentPage === 1}
            onclick={() => handlePageChange(currentPage - 1)}
          >
            Previous
          </button>
          
          <span class="pagination-info">
            Page {currentPage} of {totalPagesForCurrentView}
          </span>
          
          <button 
            type="button" 
            class="pagination-button" 
            disabled={currentPage === totalPagesForCurrentView}
            onclick={() => handlePageChange(currentPage + 1)}
          >
            Next
          </button>
        </div>
      </div>
    {/if}
  </div>
</div>

<style>
  .modal-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.7);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 1000;
    padding: 16px;
  }
  
  .modal-content {
    background-color: var(--bg-color);
    border-radius: 16px;
    width: 100%;
    max-width: 600px;
    max-height: 90vh;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    color: var(--text-color);
  }
  
  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }
  
  .modal-title {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
  }
  
  .close-button {
    background: none;
    border: none;
    color: var(--text-color);
    cursor: pointer;
    padding: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
    transition: background-color 0.2s;
  }
  
  .close-button:hover {
    background-color: var(--light-gray-color);
  }
  
  .close-button svg {
    width: 20px;
    height: 20px;
  }
  
  .modal-tabs {
    display: flex;
    border-bottom: 1px solid var(--border-color);
  }
  
  .tab-button {
    flex: 1;
    background: none;
    border: none;
    padding: 16px;
    font-size: 16px;
    font-weight: 500;
    color: var(--text-color);
    cursor: pointer;
    position: relative;
  }
  
  .tab-button:hover {
    background-color: var(--light-gray-muted-color);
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
    border-radius: 3px 3px 0 0;
  }
  
  .search-container {
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }
  
  .search-input {
    width: 100%;
    padding: 10px 16px;
    border: 1px solid var(--input-border-color);
    border-radius: 9999px;
    font-size: 14px;
    color: var(--text-color);
    background-color: var(--bg-color);
    transition: border-color 0.2s;
  }
  
  .search-input:focus {
    outline: none;
    border-color: var(--dark-gray-color);
  }
  
  .members-list-container {
    flex: 1;
    overflow-y: auto;
    padding: 16px;
  }
  
  .loading-container {
    display: flex;
    justify-content: center;
    padding: 20px 0;
  }
  
  .error-message {
    color: var(--error-color);
    padding: 12px;
    text-align: center;
  }
  
  .empty-state {
    text-align: center;
    padding: 40px 0;
    color: var(--secondary-text-color);
  }
  
  .members-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  
  .member-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px;
    border-radius: 8px;
    transition: background-color 0.2s;
  }
  
  .member-item:hover {
    background-color: var(--light-gray-muted-color);
  }
  
  .member-info {
    display: flex;
    flex: 1;
    cursor: pointer;
  }
  
  .member-info:focus {
    outline: none;
  }
  
  .member-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
  }
  
  .member-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .member-details {
    flex: 1;
  }
  
  .member-name {
    font-weight: 600;
    display: flex;
    align-items: center;
    gap: 4px;
  }
  
  .verified-badge {
    color: var(--primary-accent-color);
    display: inline-flex;
  }
  
  .member-username {
    font-size: 14px;
    color: var(--secondary-text-color);
  }
  
  .member-role {
    font-size: 12px;
    display: inline-block;
    padding: 2px 6px;
    background-color: var(--light-gray-color);
    border-radius: 10px;
    margin-top: 4px;
  }
  
  .action-button {
    background: none;
    border: none;
    cursor: pointer;
    padding: 6px 12px;
    border-radius: 9999px;
    font-size: 12px;
    font-weight: 600;
    white-space: nowrap;
  }
  
  .promote-button {
    color: var(--primary-color);
    background-color: var(--dark-gray-color);
  }
  
  .promote-button:hover {
    opacity: 0.9;
  }
  
  .demote-button {
    color: var(--error-color);
    border: 1px solid var(--error-color);
  }
  
  .demote-button:hover {
    background-color: rgba(244, 33, 46, 0.1);
  }
  
  .action-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  
  .pagination {
    padding: 16px;
    border-top: 1px solid var(--border-color);
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  
  .page-size-select {
    padding: 8px;
    border-radius: 8px;
    border: 1px solid var(--input-border-color);
    background-color: var(--bg-color);
    color: var(--text-color);
    font-size: 0.875rem;
  }

  .page-size-select option {
    background-color: var(--bg-color); 
    color: var(--primary-color);
  }
  
  .pagination-controls {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  
  .pagination-button {
    background-color: var(--light-gray-color);
    border: none;
    padding: 6px 12px;
    border-radius: 9999px;
    font-size: 14px;
    cursor: pointer;
    color: var(--text-color);
  }
  
  .pagination-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  
  .pagination-info {
    font-size: 14px;
  }
  
  @media (max-width: 768px) {
    .member-item {
      flex-direction: column;
      align-items: flex-start;
      gap: 8px;
    }
    
    .action-button {
      margin-left: 52px;
    }
  }
  
  @media (max-width: 480px) {
    .pagination {
      flex-direction: column;
      gap: 12px;
    }
    
    .pagination-controls {
      width: 100%;
      justify-content: space-between;
    }
  }
</style>