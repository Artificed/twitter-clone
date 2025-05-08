<script lang="ts">
  import { onMount } from "svelte";
  import communityService from "$lib/api/services/community-service";
  import type { JoinRequest } from "$lib/api/dtos/community/response/community.d";
  import { toastStore } from "$lib/stores/toastStore";
  import LoadingSpinner from "../ui/LoadingSpinner.svelte";

  let { communityId } = $props<{ communityId: string }>();
  
  let joinRequests = $state<JoinRequest[]>([]);
  let isLoading = $state(true);
  let error = $state("");
  
  onMount(async () => {
    await loadJoinRequests();
  });
  
  async function loadJoinRequests() {
    try {
      isLoading = true;
      error = "";
      
      const response = await communityService.getJoinRequests({
        community_id: communityId
      });

      console.log(response)
      
      if (response.statusCode === 200) {
        joinRequests = response.payload.join_requests;
      } else {
        error = `Failed to load join requests: ${response.error}`;
      }
    } catch (e) {
      console.error("Error loading join requests:", e);
      error = "Failed to load join requests. Please try again.";
    } finally {
      isLoading = false;
    }
  }
  
  async function handleRequest(requestId: string, status: "approved" | "rejected") {
    try {
      const response = await communityService.updateJoinRequestStatus({
        request_id: requestId,
        status: status
      });
      
      if (response.statusCode === 200) {
        joinRequests = joinRequests.filter(request => request.user_summary.id !== requestId);
        
        toastStore.show(
          "Success", 
          `Request ${status === "approved" ? "approved" : "rejected"}`,
          "success"
        );
      } else {
        toastStore.show(
          "Error", 
          `Failed to ${status === "approved" ? "approve" : "reject"} request: ${response.error}`,
          "error"
        );
      }
    } catch (e) {
      console.error(`Error ${status === "approved" ? "approving" : "rejecting"} request:`, e);
      toastStore.show(
        "Error", 
        `Failed to ${status === "approved" ? "approve" : "reject"} request`,
        "error"
      );
    }
  }
</script>

<div class="manage-members-section">
  <h2 class="section-title">Manage Join Requests</h2>
  
  {#if isLoading}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else if error}
    <div class="error-message">{error}</div>
  {:else if joinRequests.length === 0}
    <div class="empty-state">No pending join requests</div>
  {:else}
    <div class="requests-list">
      {#each joinRequests as request}
        <div class="request-card">
          <div class="user-info">
            <div class="user-avatar">
              <img 
                src={request.user_summary.profile_image_url || "https://via.placeholder.com/60"} 
                alt={request.user_summary.name} 
              />
            </div>
            <div class="user-details">
              <div class="user-name">
                {request.user_summary.name}
                {#if request.user_summary.is_verified}
                  <span class="verified-badge">
                    <svg viewBox="0 0 24 24" aria-label="Verified account" width="16" height="16">
                      <g fill="currentColor">
                        <path d="M22.5 12.5c0-1.58-.875-2.95-2.148-3.6.154-.435.238-.905.238-1.4 0-2.21-1.71-3.998-3.818-3.998-.47 0-.92.084-1.336.25C14.818 2.415 13.51 1.5 12 1.5s-2.816.917-3.437 2.25c-.415-.165-.866-.25-1.336-.25-2.11 0-3.818 1.79-3.818 4 0 .494.083.964.237 1.4-1.272.65-2.147 2.018-2.147 3.6 0 1.495.782 2.798 1.942 3.486-.02.17-.032.34-.032.514 0 2.21 1.708 4 3.818 4 .47 0 .92-.086 1.335-.25.62 1.334 1.926 2.25 3.437 2.25 1.512 0 2.818-.916 3.437-2.25.415.163.865.248 1.336.248 2.11 0 3.818-1.79 3.818-4 0-.174-.012-.344-.033-.513 1.158-.687 1.943-1.99 1.943-3.484zm-6.616-3.334l-4.334 6.5c-.145.217-.382.334-.625.334-.143 0-.288-.04-.416-.126l-.115-.094-2.415-2.415c-.293-.293-.293-.768 0-1.06s.768-.294 1.06 0l1.77 1.767 3.825-5.74c.23-.345.696-.436 1.04-.207.346.23.44.696.21 1.04z"></path>
                      </g>
                    </svg>
                  </span>
                {/if}
              </div>
              <div class="user-username">@{request.user_summary.username}</div>
              <div class="user-email">{request.user_summary.email}</div>
              <div class="user-follower-count">{request.user_summary.follow_count} followers</div>
            </div>
          </div>
          
          <div class="request-actions">
            <button 
              type="button" 
              class="accept-button" 
              onclick={() => handleRequest(request.id, "approved")}
            >
              Accept
            </button>
            <button 
              type="button" 
              class="reject-button" 
              onclick={() => handleRequest(request.id, "rejected")}
            >
              Reject
            </button>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .manage-members-section {
    width: 100%;
    padding: 0 16px;
    background-color: var(--bg-color);
  }
  
  .section-title {
    font-size: 20px;
    font-weight: 700;
    margin-bottom: 16px;
    color: var(--text-color);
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
    background-color: var(--light-gray-color);
    border-radius: 16px;
  }
  
  .requests-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }
  
  .request-card {
    border: 1px solid var(--border-color);
    border-radius: 16px;
    padding: 16px;
    background-color: var(--bg-color);
  }
  
  .user-info {
    display: flex;
    margin-bottom: 16px;
  }
  
  .user-avatar {
    width: 60px;
    height: 60px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 16px;
    flex-shrink: 0;
  }
  
  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .user-details {
    flex: 1;
  }
  
  .user-name {
    font-weight: 600;
    font-size: 16px;
    margin-bottom: 2px;
    display: flex;
    align-items: center;
    gap: 4px;
  }
  
  .verified-badge {
    color: var(--primary-accent-color);
    display: inline-flex;
  }
  
  .user-username {
    color: var(--secondary-text-color);
    font-size: 14px;
    margin-bottom: 2px;
  }
  
  .user-email {
    font-size: 14px;
    margin-bottom: 2px;
  }
  
  .user-follower-count {
    font-size: 14px;
    color: var(--secondary-text-color);
  }
  
  .request-actions {
    display: flex;
    gap: 12px;
  }
  
  .accept-button, .reject-button {
    padding: 8px 16px;
    border-radius: 9999px;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
    border: none;
  }
  
  .accept-button {
    background-color: var(--dark-gray-color);
    color: var(--primary-color);
  }
  
  .accept-button:hover {
    opacity: 0.9;
  }
  
  .reject-button {
    background-color: transparent;
    border: 1px solid var(--error-color);
    color: var(--error-color);
  }
  
  .reject-button:hover {
    background-color: rgba(244, 33, 46, 0.1);
  }
  
  @media (max-width: 640px) {
    .user-info {
      flex-direction: column;
      align-items: center;
      text-align: center;
    }
    
    .user-avatar {
      margin-right: 0;
      margin-bottom: 12px;
    }
    
    .request-actions {
      justify-content: center;
    }
  }
</style>