<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import communityService from "$lib/api/services/community-service";
  import type { MemberSummary } from "$lib/api/dtos/community/response/community.d";
  import LoadingSpinner from "../ui/LoadingSpinner.svelte";
  import { formatDate } from "$lib/utils/dateUtils";

  let { communityId } = $props<{ communityId: string }>();
  
  let creatorName = $state("");
  let creationDate = $state("");
  let rules = $state("");
  let moderators = $state<MemberSummary[]>([]);
  let isLoading = $state(true);
  let error = $state("");
  
  onMount(async () => {
    await loadCommunityAbout();
  });
  
  async function loadCommunityAbout() {
    try {
      isLoading = true;
      error = "";
      
      const response = await communityService.getCommunityAbout({
        community_id: communityId
      });
      
      if (response.statusCode === 200) {
        creatorName = response.payload.creator_name;
        creationDate = response.payload.creation_date;
        rules = response.payload.rules;
        moderators = response.payload.moderators;
      } else {
        error = `Failed to load community information: ${response.error}`;
      }
    } catch (e) {
      console.error("Error loading community about:", e);
      error = "Failed to load community information. Please try again.";
    } finally {
      isLoading = false;
    }
  }
  
  function navigateToProfile(userId: string) {
    navigate(`/profile/${userId}`);
  }
</script>

<div class="about-section">
  {#if isLoading}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else if error}
    <div class="error-message">{error}</div>
  {:else}
    <div class="about-card">
      <h2 class="section-title">About this Community</h2>
      
      <div class="info-item">
        <span class="info-label">Created by</span>
        <span class="info-value">{creatorName}</span>
      </div>
      
      <div class="info-item">
        <span class="info-label">Created</span>
        <span class="info-value">{new Date(creationDate).toLocaleDateString("en-US", {year: "numeric", month: "short", day: "numeric"})}</span>
      </div>
      
      {#if rules}
        <div class="rules-container">
          <h3 class="rules-title">Community Rules</h3>
          <div class="rules-content">
            {#if rules.trim()}
              <p>{rules}</p>
            {:else}
              <p class="empty-rules">No community rules have been set.</p>
            {/if}
          </div>
        </div>
      {/if}
      
      {#if moderators.length > 0}
        <div class="moderators-container">
          <h3 class="moderators-title">Moderators</h3>
          <div class="moderators-list">
            {#each moderators as moderator}
              <div 
                class="moderator-item" 
                onclick={() => navigateToProfile(moderator.id)}
                onkeydown={(e) => e.key === 'Enter' && navigateToProfile(moderator.id)}
                tabindex="0"
                role="button"
              >
                <div class="moderator-avatar">
                  <img 
                    src={moderator.profile_image_url || "https://via.placeholder.com/40"} 
                    alt={moderator.name} 
                  />
                </div>
                <div class="moderator-info">
                  <div class="moderator-name">
                    {moderator.name}
                    {#if moderator.is_verified}
                      <span class="verified-badge">
                        <svg viewBox="0 0 24 24" aria-label="Verified account" width="14" height="14">
                          <g fill="currentColor">
                            <path d="M22.5 12.5c0-1.58-.875-2.95-2.148-3.6.154-.435.238-.905.238-1.4 0-2.21-1.71-3.998-3.818-3.998-.47 0-.92.084-1.336.25C14.818 2.415 13.51 1.5 12 1.5s-2.816.917-3.437 2.25c-.415-.165-.866-.25-1.336-.25-2.11 0-3.818 1.79-3.818 4 0 .494.083.964.237 1.4-1.272.65-2.147 2.018-2.147 3.6 0 1.495.782 2.798 1.942 3.486-.02.17-.032.34-.032.514 0 2.21 1.708 4 3.818 4 .47 0 .92-.086 1.335-.25.62 1.334 1.926 2.25 3.437 2.25 1.512 0 2.818-.916 3.437-2.25.415.163.865.248 1.336.248 2.11 0 3.818-1.79 3.818-4 0-.174-.012-.344-.033-.513 1.158-.687 1.943-1.99 1.943-3.484zm-6.616-3.334l-4.334 6.5c-.145.217-.382.334-.625.334-.143 0-.288-.04-.416-.126l-.115-.094-2.415-2.415c-.293-.293-.293-.768 0-1.06s.768-.294 1.06 0l1.77 1.767 3.825-5.74c.23-.345.696-.436 1.04-.207.346.23.44.696.21 1.04z"></path>
                          </g>
                        </svg>
                      </span>
                    {/if}
                  </div>
                  <div class="moderator-username">@{moderator.username}</div>
                </div>
              </div>
            {/each}
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .about-section {
    padding: 0 16px;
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
  
  .about-card {
    background-color: var(--bg-color);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    padding: 20px;
  }
  
  .section-title {
    font-size: 20px;
    font-weight: 700;
    margin-bottom: 20px;
    color: var(--text-color);
  }
  
  .info-item {
    display: flex;
    margin-bottom: 16px;
    align-items: baseline;
  }
  
  .info-label {
    font-weight: 600;
    min-width: 100px;
    color: var(--secondary-text-color);
    font-size: 14px;
  }
  
  .info-value {
    font-size: 14px;
  }
  
  .rules-container {
    margin-top: 24px;
    border-top: 1px solid var(--border-color);
    padding-top: 16px;
  }
  
  .rules-title {
    font-size: 16px;
    font-weight: 700;
    margin-bottom: 12px;
  }
  
  .rules-content {
    font-size: 14px;
    line-height: 1.5;
    white-space: pre-line;
  }
  
  .empty-rules {
    color: var(--secondary-text-color);
    font-style: italic;
  }
  
  .moderators-container {
    margin-top: 24px;
    border-top: 1px solid var(--border-color);
    padding-top: 16px;
  }
  
  .moderators-title {
    font-size: 16px;
    font-weight: 700;
    margin-bottom: 12px;
  }
  
  .moderators-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  
  .moderator-item {
    display: flex;
    align-items: center;
    padding: 8px;
    border-radius: 8px;
    cursor: pointer;
    transition: background-color 0.2s;
  }
  
  .moderator-item:hover {
    background-color: var(--light-gray-color);
  }
  
  .moderator-item:focus {
    outline: 2px solid var(--focus-border-color);
  }
  
  .moderator-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
  }
  
  .moderator-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .moderator-info {
    flex: 1;
  }
  
  .moderator-name {
    font-weight: 600;
    display: flex;
    align-items: center;
    gap: 4px;
  }
  
  .verified-badge {
    color: var(--primary-accent-color);
    display: inline-flex;
  }
  
  .moderator-username {
    font-size: 14px;
    color: var(--secondary-text-color);
  }
</style>