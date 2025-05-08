<script lang="ts">
  import { onMount } from "svelte";
  import { navigate, useRouter } from "svelte-routing";
  import communityService from "$lib/api/services/community-service";
  import contentService from "$lib/api/services/content-service";
  import type { CommunityDetails as CommunityDetailsType, MemberSummary } from "$lib/api/dtos/community/response/community.d";
  import { toastStore } from "$lib/stores/toastStore";
  import CommunityHeader from "../../lib/components/community/CommunityHeader.svelte";
  import CommunityTopMembers from "../../lib/components/community/CommunityTopMembers.svelte";
  import CommunityLatestThreads from "../../lib/components/community/CommunityLatestThreads.svelte";
  import CommunityTopThreads from "../../lib/components/community/CommunityTopThreads.svelte";
  import CommunityMediaGrid from "../../lib/components/community/CommunityMediaGrid.svelte";
  import CommunityAbout from "../../lib/components/community/CommunityAbout.svelte";
  import CommunityManageMembers from "../../lib/components/community/CommunityManageMembers.svelte";
  import MembersModal from "../../lib/components/community/MembersModal.svelte";
  import LoadingSpinner from "../../lib/components/ui/LoadingSpinner.svelte";
  import userService from "$lib/api/services/user-service";
  import { JwtUtil } from "$lib/utils/jwt";

  let { communityId } = $props();
  
  let community = $state<CommunityDetailsType | null>(null);
  let memberCount = $state(0);
  let isLoading = $state(true);
  let error = $state("");
  let activeTab = $state("top");
  let showMembersModal = $state(false);
  let isUserMember = $state(false);
  let isUserModerator = $state(false);
  let isJoinRequestPending = $state(false);
  let userRole = $state("none");
  
  onMount(async () => {
    await loadUserRole(); 
    await loadCommunityData();
  });

  async function loadUserRole() {
    const accessToken = localStorage.getItem("access_token");
    if (!accessToken) {
      navigate("/login");
      return;
    }

    try {
      const currentUserId = JwtUtil.getUserId(accessToken);
      if (!currentUserId) {
        userRole = "none";
        isUserMember = false;
        isUserModerator = false;
        console.error("Could not extract user ID from token.");
        return;
      }

      const membersResponse = await communityService.getCommunityMembers({
          community_id: communityId,
          limit: 10000, 
          offset: 0
      });

      if (membersResponse.statusCode === 200 && membersResponse.payload.members) {
        const communityMembers: MemberSummary[] = membersResponse.payload.members;
        const currentUserInCommunity = communityMembers.find(member => member.id === currentUserId);

        if (currentUserInCommunity) {
          userRole = currentUserInCommunity.role;
          isUserMember = true;
          isUserModerator = currentUserInCommunity.role === 'moderator' || currentUserInCommunity.role === 'owner';
        } else {
          userRole = "none";
          isUserMember = false;
          isUserModerator = false;
        }
      } else {
        console.error("Failed to load community members or members list was empty:", membersResponse.error);
        userRole = "none";
        isUserMember = false;
        isUserModerator = false;
      }
    } catch (e) {
      console.error("Error in loadUserRole:", e);
      userRole = "none";
      isUserMember = false;
      isUserModerator = false;
    }
  }
  
  async function loadCommunityData() {
    try {
      isLoading = true;
      error = "";
      
      const response = await communityService.getCommunityDetails({
        community_id: communityId
      });
 
      if (response.statusCode === 200) {
        community = response.payload.community;
        memberCount = response.payload.member_count;
        
        // Check for pending join requests only if the user is not already a member.
        // loadUserRole runs first and sets isUserMember.
        if (!isUserMember) {
          try {
            const pendingCommunitiesResp = await communityService.getPendingJoinCommunities({});
            if (pendingCommunitiesResp.statusCode === 200) {
              isJoinRequestPending = pendingCommunitiesResp.payload.communities.some(c => c.id === communityId);
            } else {
              console.warn("Could not fetch pending join requests:", pendingCommunitiesResp.error);
              isJoinRequestPending = false; // Default if fetch fails
            }
          } catch (e) {
            console.error("Error fetching pending join requests:", e);
            isJoinRequestPending = false; // Default on error
          }
        } else {
          isJoinRequestPending = false; // User is a member, so no pending request for this community
        }
      } else {
        error = `Failed to load community: ${response.error}`;
      }
    } catch (e) {
      console.error("Error loading community data:", e);
      error = "Failed to load community data. Please try again.";
    } finally {
      isLoading = false;
    }
  }
  
  async function handleJoinRequest() {
    try {
      const response = await communityService.createJoinRequest({
        community_id: communityId
      });
      
      if (response.statusCode === 200) {
        isJoinRequestPending = true;
        toastStore.show("Success", "Join request sent successfully", "success");
      } else {
        toastStore.show("Error", `Failed to send join request: ${response.error}`, "error");
      }
    } catch (e) {
      console.error("Error sending join request:", e);
      toastStore.show("Error", "Failed to send join request", "error");
    }
  }
  
  function handleTabChange(tab: string) {
    activeTab = tab;
  }
</script>

<div class="community-details-page">
  {#if isLoading}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else if error}
    <div class="error-container">
      <p class="error-message">{error}</p>
      <button type="button" class="retry-button" onclick={loadCommunityData}>Retry</button>
    </div>
  {:else if community}
    <CommunityHeader 
      community={community} 
      memberCount={memberCount}
      isUserMember={isUserMember}
      isJoinRequestPending={isJoinRequestPending}
      onJoinRequest={handleJoinRequest}
      onShowMembers={() => showMembersModal = true}
    />
    
    <div class="tabs-container">
      <div class="tabs">
        <button 
          type="button" 
          class="tab-button" 
          class:active={activeTab === "top"}
          onclick={() => handleTabChange("top")}
        >
          Top
        </button>
        <button 
          type="button" 
          class="tab-button" 
          class:active={activeTab === "latest"}
          onclick={() => handleTabChange("latest")}
        >
          Latest
        </button>
        <button 
          type="button" 
          class="tab-button" 
          class:active={activeTab === "media"}
          onclick={() => handleTabChange("media")}
        >
          Media
        </button>
        <button 
          type="button" 
          class="tab-button" 
          class:active={activeTab === "about"}
          onclick={() => handleTabChange("about")}
        >
          About
        </button>
        {#if isUserModerator}
          <button 
            type="button" 
            class="tab-button" 
            class:active={activeTab === "manage"}
            onclick={() => handleTabChange("manage")}
          >
            Manage Members
          </button>
        {/if}
      </div>
    </div>
    
    <div class="tab-content">
      {#if activeTab === "top"}
        <div class="top-tab-content">
          <CommunityTopMembers communityId={communityId} />
          <CommunityTopThreads communityId={communityId} />
        </div>
      {:else if activeTab === "latest"}
        <CommunityLatestThreads communityId={communityId} />
      {:else if activeTab === "media"}
        <CommunityMediaGrid communityId={communityId} />
      {:else if activeTab === "about"}
        <CommunityAbout communityId={communityId} />
      {:else if activeTab === "manage" && isUserModerator}
        <CommunityManageMembers communityId={communityId} />
      {/if}
    </div>
    
    {#if showMembersModal}
      <MembersModal 
        communityId={communityId}
        onClose={() => showMembersModal = false}
        userRole={userRole}
      />
    {/if}
  {/if}
</div>

<style>
  .community-details-page {
    width: 100%;
    max-width: 1200px;
    margin: 0 auto;
    color: var(--text-color);
    background-color: var(--bg-color);
    min-height: 100vh;
  }
  
  .loading-container, .error-container {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    min-height: 300px;
    width: 100%;
  }
  
  .error-message {
    color: var(--error-color);
    margin-bottom: 16px;
    text-align: center;
  }
  
  .retry-button {
    background-color: var(--dark-gray-color);
    color: var(--primary-color);
    border: none;
    border-radius: 9999px;
    padding: 8px 16px;
    font-weight: 600;
    cursor: pointer;
  }
  
  .tabs-container {
    border-bottom: 1px solid var(--border-color);
    margin-bottom: 20px;
  }
  
  .tabs {
    display: flex;
    overflow-x: auto;
    scrollbar-width: none;
  }
  
  .tabs::-webkit-scrollbar {
    display: none;
  }
  
  .tab-button {
    background: none;
    border: none;
    padding: 16px;
    font-size: 16px;
    font-weight: 500;
    color: var(--text-color);
    cursor: pointer;
    position: relative;
    white-space: nowrap;
  }
  
  .tab-button:hover {
    background-color: rgba(231, 233, 234, 0.1);
  }
  
  .tab-button.active {
    font-weight: 600;
  }
  
  .tab-button.active::after {
    content: "";
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    height: 3px;
    background-color: var(--dark-gray-color);
  }

  .top-tab-content {
    display: flex;
    flex-direction: column;
  }
  
  @media (max-width: 768px) {
    .tab-button {
      padding: 12px 16px;
      font-size: 14px;
    }
  }
</style>