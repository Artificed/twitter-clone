<script lang="ts">
  import type { CommunityDetails } from "$lib/api/dtos/community/response/community.d";

  let { 
    community, 
    memberCount,
    isUserMember,
    isJoinRequestPending,
    onJoinRequest,
    onShowMembers
  } = $props<{
    community: CommunityDetails;
    memberCount: number;
    isUserMember: boolean;
    isJoinRequestPending: boolean;
    onJoinRequest: () => void;
    onShowMembers: () => void;
  }>();
</script>

<div class="community-header">
  {#if community.banner_url}
    <div class="banner-container">
      <img src={community.banner_url} alt={`${community.name} banner`} class="banner-image" />
    </div>
  {:else}
    <div class="banner-placeholder"></div>
  {/if}
  
  <div class="community-info">
    <div class="community-logo-container">
      <img 
        src={community.logo_url || "https://via.placeholder.com/150"} 
        alt={`${community.name} logo`} 
        class="community-logo" 
      />
    </div>
    
    <div class="community-details">
      <h1 class="community-name">{community.name}</h1>
      
      <div class="community-meta">
        <button 
          type="button" 
          class="member-count-button" 
          onclick={onShowMembers}
        >
          {memberCount} {memberCount === 1 ? "member" : "members"}
        </button>
        
        <div class="community-categories">
          {#each community.categories as category, i}
            <span class="category-tag">
              {category.name}
            </span>
          {/each}
        </div>
      </div>
      
      <p class="community-description">{community.description}</p>
      
      {#if !isUserMember && !isJoinRequestPending}
        <button 
          type="button" 
          class="join-button" 
          onclick={onJoinRequest}
        >
          Request to Join
        </button>
      {:else if isJoinRequestPending}
        <button 
          type="button" 
          class="pending-button" 
          disabled
        >
          Join Request Pending
        </button>
      {:else}
        <button 
          type="button" 
          class="member-button" 
          disabled
        >
          Member
        </button>
      {/if}
    </div>
  </div>
</div>

<style>
  .community-header {
    width: 100%;
    margin-bottom: 24px;
    color: var(--text-color);
  }
  
  .banner-container {
    width: 100%;
    height: 200px;
    overflow: hidden;
    position: relative;
    border-radius: 0 0 16px 16px;
  }
  
  .banner-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .banner-placeholder {
    width: 100%;
    height: 200px;
    background-color: var(--light-gray-color);
    border-radius: 0 0 16px 16px;
  }
  
  .community-info {
    display: flex;
    padding: 0 16px;
    margin-top: -50px;
    position: relative;
  }
  
  .community-logo-container {
    width: 100px;
    height: 100px;
    border-radius: 16px;
    overflow: hidden;
    border: 4px solid var(--bg-color);
    background-color: var(--bg-color);
    margin-right: 16px;
    flex-shrink: 0;
  }
  
  .community-logo {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .community-details {
    flex: 1;
    padding-top: 50px;
  }
  
  .community-name {
    font-size: 24px;
    font-weight: 700;
    margin-bottom: 8px;
    margin-top: 0.5rem;
  }
  
  .community-meta {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 12px;
    margin-bottom: 12px;
  }
  
  .member-count-button {
    background: none;
    border: none;
    color: var(--text-color);
    font-size: 14px;
    cursor: pointer;
    padding: 0;
    text-decoration: underline;
  }
  
  .community-categories {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  
  .category-tag {
    padding: 4px 8px;
    background-color: var(--light-gray-color);
    border-radius: 16px;
    font-size: 12px;
    color: var(--text-color);
  }
  
  .community-description {
    font-size: 14px;
    line-height: 1.5;
    margin-bottom: 16px;
    overflow-wrap: break-word;
  }
  
  .join-button, .pending-button, .member-button {
    padding: 8px 16px;
    border-radius: 9999px;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
    border: none;
  }
  
  .join-button {
    background-color: var(--dark-gray-color);
    color: var(--primary-color);
  }
  
  .join-button:hover {
    opacity: 0.9;
  }
  
  .pending-button {
    background-color: var(--light-gray-color);
    color: var(--text-color);
    cursor: not-allowed;
  }
  
  .member-button {
    background-color: var(--light-gray-color);
    color: var(--text-color);
    cursor: not-allowed;
  }
  
  @media (max-width: 768px) {
    .community-info {
      flex-direction: column;
      align-items: center;
      text-align: center;
    }
    
    .community-logo-container {
      margin-right: 0;
      margin-bottom: 16px;
    }
    
    .community-details {
      padding-top: 0;
      display: flex;
      flex-direction: column;
      align-items: center;
    }
    
    .community-meta {
      justify-content: center;
    }
  }
</style>