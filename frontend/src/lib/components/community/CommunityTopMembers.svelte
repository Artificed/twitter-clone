<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import communityService from "$lib/api/services/community-service";
  import type { MemberSummary } from "$lib/api/dtos/community/response/community.d";
  import LoadingSpinner from "../ui/LoadingSpinner.svelte";

  let { communityId } = $props<{ communityId: string }>();
  
  let topMembers = $state<MemberSummary[]>([]);
  let isLoading = $state(true);
  let error = $state("");
  
  onMount(async () => {
    await loadTopMembers();
  });
  
  async function loadTopMembers() {
    try {
      isLoading = true;
      error = "";
      
      const response = await communityService.getTopMembers({
        community_id: communityId
      });
      
      if (response.statusCode === 200) {
        topMembers = response.payload.top_members;
      } else {
        error = `Failed to load top members: ${response.error}`;
      }
    } catch (e) {
      console.error("Error loading top members:", e);
      error = "Failed to load top members. Please try again.";
    } finally {
      isLoading = false;
    }
  }
  
  function navigateToProfile(userId: string) {
    navigate(`/profile/${userId}`);
  }
</script>

<div class="top-members-section">
  <h2 class="section-title">Top Members</h2>
  
  {#if isLoading}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else if error}
    <div class="error-message">{error}</div>
  {:else if topMembers.length === 0}
    <div class="empty-state">No top members found</div>
  {:else}
    <div class="members-grid">
      {#each topMembers as member, index}
        <div 
          class="member-card" 
          onclick={() => navigateToProfile(member.id)}
          onkeydown={(e) => e.key === 'Enter' && navigateToProfile(member.id)}
          tabindex="0"
          role="button"
        >
          <div class="member-rank">#{index + 1}</div>
          <div class="member-avatar">
            <img 
              src={member.profile_image_url || "https://via.placeholder.com/100"} 
              alt={member.name} 
            />
          </div>
          <div class="member-info">
            <div class="member-name">
              {member.name}
              {#if member.is_verified}
                <span class="verified-badge">
                  <svg viewBox="0 0 24 24" aria-label="Verified account" width="16" height="16">
                    <g fill="currentColor">
                      <path d="M22.5 12.5c0-1.58-.875-2.95-2.148-3.6.154-.435.238-.905.238-1.4 0-2.21-1.71-3.998-3.818-3.998-.47 0-.92.084-1.336.25C14.818 2.415 13.51 1.5 12 1.5s-2.816.917-3.437 2.25c-.415-.165-.866-.25-1.336-.25-2.11 0-3.818 1.79-3.818 4 0 .494.083.964.237 1.4-1.272.65-2.147 2.018-2.147 3.6 0 1.495.782 2.798 1.942 3.486-.02.17-.032.34-.032.514 0 2.21 1.708 4 3.818 4 .47 0 .92-.086 1.335-.25.62 1.334 1.926 2.25 3.437 2.25 1.512 0 2.818-.916 3.437-2.25.415.163.865.248 1.336.248 2.11 0 3.818-1.79 3.818-4 0-.174-.012-.344-.033-.513 1.158-.687 1.943-1.99 1.943-3.484zm-6.616-3.334l-4.334 6.5c-.145.217-.382.334-.625.334-.143 0-.288-.04-.416-.126l-.115-.094-2.415-2.415c-.293-.293-.293-.768 0-1.06s.768-.294 1.06 0l1.77 1.767 3.825-5.74c.23-.345.696-.436 1.04-.207.346.23.44.696.21 1.04z"></path>
                    </g>
                  </svg>
                </span>
              {/if}
            </div>
            <div class="member-username">@{member.username}</div>
            <div class="member-role">{member.role}</div>
            <div class="member-followers">{member.follow_count} followers</div>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .top-members-section {
    background-color: var(--bg-color);
    padding-inline: 1rem;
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
    padding: 20px;
    color: var(--secondary-text-color);
  }
  
  .members-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 16px;
  }
  
  .member-card {
    display: flex;
    align-items: center;
    padding: 12px;
    border-radius: 12px;
    background-color: var(--light-gray-color);
    transition: transform 0.2s, background-color 0.2s;
    position: relative;
    cursor: pointer;
  }
  
  .member-card:hover {
    transform: translateY(-2px);
    background-color: var(--light-gray-muted-color);
  }
  
  .member-card:focus {
    outline: 2px solid var(--focus-border-color);
  }

  .member-rank {
    position: absolute;
    top: 8px;
    right: 8px;
    font-weight: 700;
    font-size: 14px;
    color: var(--text-color);
  }
  
  .member-avatar {
    width: 60px;
    height: 60px;
    overflow: hidden;
    margin-right: 12px;
    flex-shrink: 0;
  }
  
  .member-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .member-info {
    flex: 1;
  }
  
  .member-name {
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
  
  .member-username {
    color: var(--secondary-text-color);
    font-size: 14px;
    margin-bottom: 4px;
  }
  
  .member-role {
    font-size: 12px;
    background-color: var(--bg-color);
    display: inline-block;
    padding: 2px 6px;
    border-radius: 10px;
    margin-bottom: 4px;
    color: var(--text-color);
  }
  
  .member-followers {
    font-size: 12px;
    color: var(--secondary-text-color);
  }
  
  @media (max-width: 768px) {
    .members-grid {
      grid-template-columns: 1fr;
    }
  }
</style>