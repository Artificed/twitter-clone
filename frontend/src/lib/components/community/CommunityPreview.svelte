<script lang="ts">
  import type { CommunityPreview as CommunityPreviewType } from "$lib/api/dtos/community/response/community.d";
  import communityService from "$lib/api/services/community-service";
  import type { CreateJoinRequestRequest } from "$lib/api/dtos/community/request/community.d";
    import { toastStore } from "$lib/stores/toastStore";
  
  let { community, showJoinButton = true } = $props<{
    community: CommunityPreviewType;
    showJoinButton?: boolean;
  }>();
  
  function navigateToCommunity() {
    window.location.href = `/communities/details/${community.id}`;
  }
  
  async function handleJoinRequest(e: MouseEvent) {
    e.stopPropagation();

    const payload: CreateJoinRequestRequest = {
      community_id: community.id,
    };

    try {
      const response = await communityService.createJoinRequest(payload);
      console.log(response)
      if (response.payload.request_id) {
        toastStore.show("Success", "Request sent successfully!", "success");
      } else {
        toastStore.show("Error", "Failed to send join request!", "error");
      }
    } catch (error) {
      console.error("Error sending join request:", error);
      alert("An error occurred while sending the join request.");
    }
  }
  
  function handleImageError(event: Event & { currentTarget: EventTarget & HTMLImageElement }) {
    event.currentTarget.src = "https://via.placeholder.com/80";
  }
</script>

<!-- svelte-ignore a11y_interactive_supports_focus -->
<!-- svelte-ignore a11y_click_events_have_key_events -->
<div class="community-preview" role="button" onclick={navigateToCommunity} onmousedown={navigateToCommunity}>
  <div class="community-logo">
    <img 
      src={community.logo_url || "https://via.placeholder.com/80"} 
      alt={`${community.name} logo`}
      onerror={handleImageError}
    />
  </div>
  
  <div class="community-info">
    <h3 class="community-name">{community.name}</h3>
    <p class="community-description">{community.description}</p>
    
    <div class="categories">
      {#each community.categories as category, i}
        {#if i < 3}
          <span 
            class="category-badge"
          >
            {category.name}
          </span>
        {/if}
      {/each}
      
      {#if community.categories.length > 3}
        <span class="category-badge more">
          +{community.categories.length - 3}
        </span>
      {/if}
    </div>
  </div>
  
  {#if showJoinButton}
    <button 
      type="button" 
      class="join-button" 
      onclick={handleJoinRequest}
    >
      Request to Join
    </button>
  {/if}
</div>

<style>
  .community-preview {
    display: flex;
    align-items: center;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
    transition: background-color 0.2s;
    cursor: pointer;
  }
  
  .community-preview:hover {
    background-color: var(--hover-overlay-color);
  }
  
  .community-logo {
    width: 60px;
    height: 60px;
    min-width: 60px; /* Prevent logo from shrinking */
    margin-right: 16px;
    border-radius: 12px; /* Using rounded corners instead of perfect circle */
    overflow: hidden;
  }
  
  .community-logo img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .community-info {
    flex: 1;
    overflow: hidden;
    margin-right: 12px;
  }
  
  .community-name {
    font-size: 16px;
    font-weight: 700;
    margin: 0 0 4px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  
  .community-description {
    font-size: 14px;
    margin: 0 0 8px;
    color: var(--secondary-text-color);
    overflow: hidden;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
  }
  
  .categories {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 8px;
  }
  
  .category-badge {
    display: inline-block;
    padding: 4px 8px;
    border-radius: 9999px;
    background-color: transparent;
    border: 1px solid var(--secondary-color);
    color: white;
    font-size: 12px;
    font-weight: 500;
  }
  
  .category-badge.more {
    background-color: var(--gray-color);
    opacity: 0.8;
  }
  
  .join-button {
    background-color: var(--dark-gray-color);
    color: var(--primary-color);
    border: none;
    border-radius: 9999px;
    padding: 8px 16px;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    white-space: nowrap;
    transition: background-color 0.2s;
  }
  
  .join-button:hover {
    opacity: 0.9;
  }
  
  @media (max-width: 480px) {
    .community-logo {
      width: 48px;
      height: 48px;
      min-width: 48px;
    }
    
    .join-button {
      padding: 6px 12px;
      font-size: 12px;
    }
    
    .community-description {
      -webkit-line-clamp: 1;
      line-clamp: 1;
    }
  }
</style>