<script lang="ts">
  import { onMount } from "svelte";
  import userService from "$lib/api/services/user-service";
  import type { GetUserProfileResponse } from "$lib/api/dtos/user/response/profile";
  import { toastStore } from "$lib/stores/toastStore";
  import authService from "$lib/api/services/auth-service";
  import UserProfilePosts from "$lib/components/user/UserProfilePosts.svelte";
  import UserProfileReplies from "$lib/components/user/UserProfileReplies.svelte";
  import UserProfileMedia from "$lib/components/user/UserProfileMedia.svelte";
//   import ReportUserModal from "$lib/components/user/ReportUserModal.svelte"; // Assuming this component exists or will be created
  import { JwtUtil } from "$lib/utils/jwt";
  import { navigate } from "svelte-routing";

  let { userId = "" } = $props();

  let userProfile = $state<GetUserProfileResponse | null>(null);
  let isLoading = $state(true);
  let errorLoading = $state<string | null>(null);
  let activeTab = $state<'posts' | 'replies' | 'media'>('posts');
  let showReportModal = $state(false);
  let showProfilePictureModal = $state(false);
  let profilePicturePreviewUrl = $state<string | null>(null);

  // State for interaction status
  let currentUserId = $state<string | null>(null);
  let isFollowing = $state(false); // Will be updated from API response
  let isBlocked = $state(false);   // Will be updated from API response

  onMount(async () => {
    currentUserId = JwtUtil.getUserId(localStorage.getItem('access_token'));
    if (!currentUserId) {
      authService.logout(); 
      return;
    }
    if (userId) {
      loadUserProfile();
    } else {
      errorLoading = "User ID is missing.";
      isLoading = false;
    }
  });

  $effect(() => {
    if (userId && userId !== currentUserId) {
      userProfile = null;
      isLoading = true;
      errorLoading = null;
      isFollowing = false;
      isBlocked = false;
      activeTab = 'posts';
      loadUserProfile();
    } else if (userId === currentUserId) {
      navigate('/profile/' + currentUserId, { replace: true });
    }
  });

  async function loadUserProfile() {
    if (!userId || !currentUserId) return;
    isLoading = true;
    errorLoading = null;

    try {
      // Assume API returns is_followed_by_user and is_blocked_by_user
      // You might need to adjust the API call or response handling
      const response = await userService.getUserProfile({ user_id: userId });
      console.log(response)

      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        userProfile = response.payload;
        // --- Update follow/block status from payload ---
        // TODO: Replace with actual fields from your API response if different
        isFollowing = response.payload.is_following ?? false;
        isBlocked = response.payload.is_blocked ?? false;
        // --- End update ---
      } else {
        errorLoading = response.error || "Failed to load user profile.";
        toastStore.show("Error", errorLoading, "error");
      }
    } catch (e: unknown) {
      errorLoading = e instanceof Error ? e.message : "An unexpected error occurred.";
      toastStore.show("Error loading profile", errorLoading, "error");
    } finally {
      isLoading = false;
    }
  }

  // --- Follow/Unfollow Logic ---
  async function toggleFollow() {
    if (!userProfile || isBlocked) return; // Can't follow if blocked

    const originalFollowState = isFollowing;
    isFollowing = !originalFollowState; // Optimistic update

    // try {
    //   if (isFollowing) {
    //     await userService.followUser({ user_id_to_follow: userId });
    //     toastStore.show("Success", `Followed @${userProfile.username}`, "success");
    //     if (userProfile) userProfile.followers_count++; // Optimistic count update
    //   } else {
    //     await userService.unfollowUser({ user_id_to_unfollow: userId });
    //     toastStore.show("Success", `Unfollowed @${userProfile.username}`, "success");
    //     if (userProfile) userProfile.followers_count--; // Optimistic count update
    //   }
    //   // Optionally reload profile to get exact counts and potentially updated private status view
    //   // loadUserProfile();
    // } catch (error) {
    //   isFollowing = originalFollowState; // Revert on error
    //   if (userProfile) { // Revert count if profile exists
    //       userProfile.followers_count = isFollowing ? userProfile.followers_count - 1 : userProfile.followers_count + 1;
    //   }
    //   toastStore.show("Error", `Failed to ${originalFollowState ? 'unfollow' : 'follow'} user`, "error");
    // }
  }

  // --- Block/Unblock Logic ---
  async function toggleBlock() {
    if (!userProfile) return;

    const originalBlockState = isBlocked;

    // try {
    //   if (!originalBlockState) {
    //     if (!confirm(`Are you sure you want to block @${userProfile.username}? They will not be able to follow or message you, and you will not see notifications from them.`)) {
    //       return;
    //     }
    //     await userService.blockUser({ user_id_to_block: userId });
    //     isBlocked = true;
    //     isFollowing = false; // Cannot follow someone you blocked
    //     toastStore.show("Success", `Blocked @${userProfile.username}`, "success");
    //     // Reload profile might be good here to ensure consistency
    //     loadUserProfile();
    //   } else {
    //     await userService.unblockUser({ user_id_to_unblock: userId });
    //     isBlocked = false;
    //     toastStore.show("Success", `Unblocked @${userProfile.username}`, "success");
    //     // Reload profile might be good here
    //     loadUserProfile();
    //   }
    // } catch (error) {
    //   toastStore.show("Error", `Failed to ${originalBlockState ? 'unblock' : 'block'} user`, "error");
    // }
  }

  // --- Report Logic ---
  function openReportModal() {
    if (!userProfile || isBlocked) return;
    showReportModal = true;
  }

  function closeReportModal() {
    showReportModal = false;
  }

  async function submitReport(reason: string) {
    if (!userProfile || !reason) return;

    // try {
    //   // TODO: Replace with your actual report API call structure
    //   await userService.reportUser({ reported_user_id: userId, reason: reason });
    //   toastStore.show("Report Submitted", `Your report for @${userProfile.username} has been submitted.`, "success");
    //   closeReportModal();
    // } catch (error) {
    //   toastStore.show("Report Failed", `Failed to submit report. ${error instanceof Error ? error.message : ''}`, "error");
    // }
  }

  // --- Helper Functions ---
  function formatJoinDate(dateString: string): string {
    try {
      const joinDate = new Date(dateString);
      if (isNaN(joinDate.getTime())) {
         throw new Error("Invalid date format");
      }
      const month = joinDate.toLocaleString('default', { month: 'short' });
      const year = joinDate.getFullYear();
      return `${month} ${year}`;
    } catch (e) {
      console.error("Error formatting join date:", e);
      return "Invalid date";
    }
  }

  function setActiveTab(tab: 'posts' | 'replies' | 'media') {
    activeTab = tab;
  }

  function openProfilePicturePreview() {
    if (userProfile?.profile_image_url && !isBlocked) {
      profilePicturePreviewUrl = userProfile.profile_image_url;
      showProfilePictureModal = true;
    } else if (!isBlocked) {
      toastStore.show("Info", "No profile picture available.", "info");
    }
  }

  function closeProfilePicturePreview() {
    showProfilePictureModal = false;
    profilePicturePreviewUrl = null;
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
        if (showReportModal) {
            closeReportModal();
        } else if (showProfilePictureModal) {
            closeProfilePicturePreview();
        }
    }
  }

  // --- Privacy Check ---
  // TODO: Add is_private field to GetUserProfileResponse if it exists in your API
  const isProfilePrivate = $derived(userProfile?.is_private ?? false);
  // User can view content if the profile isn't private, OR if it is private AND they are following. Blocked users cannot view.
  const canViewContent = $derived(!isBlocked && (!isProfilePrivate || isFollowing));

</script>

<!-- Report Modal -->
<!-- {#if showReportModal && userProfile}
  <ReportUserModal
    username={userProfile.username}
    close={closeReportModal}
    submit={submitReport}
  />
{/if} -->

<!-- Profile Picture Modal -->
<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
{#if showProfilePictureModal}
  <div class="modal-overlay profile-picture-overlay" onclick={closeProfilePicturePreview}>
    <div class="modal-content profile-picture-content" onclick={(e) => {e.stopPropagation()}}>
      <button class="modal-close-button" onclick={closeProfilePicturePreview}>&times;</button>
      {#if profilePicturePreviewUrl}
        <img src={profilePicturePreviewUrl} alt={`${userProfile?.username}'s profile picture`} class="preview-image" />
      {:else}
        <p>No image to display.</p>
      {/if}
    </div>
  </div>
{/if}

<svelte:window on:keydown={handleKeydown}/>

<div class="profile-container">
  {#if isLoading && !userProfile}
    <div class="loading-indicator">Loading profile...</div>
  {:else if errorLoading}
    <div class="error-message">
      <h2>Error Loading Profile</h2>
      <p>{errorLoading}</p>
      <button onclick={loadUserProfile}>Retry</button>
    </div>
  {:else if userProfile}
    {#if isBlocked}
      <div class="blocked-message">
        You have blocked @{userProfile.username}.
        <button onclick={toggleBlock} class="unblock-button">Unblock</button>
      </div>
    {/if}

    <div class="profile-header" class:is-blocked={isBlocked}>
      <div class="banner-container">
        {#if userProfile.banner_image_url}
          <img src={userProfile.banner_image_url} alt="User banner" class="banner-image" />
        {:else}
          <div class="banner-placeholder"></div>
        {/if}
      </div>
      <div class="profile-info-bar">
         <div class="profile-picture-container">
           <button class="profile-picture-button" onclick={openProfilePicturePreview} disabled={isBlocked}>
             {#if userProfile.profile_image_url}
               <img src={userProfile.profile_image_url} alt="User profile" class="profile-picture" />
             {:else}
               <div class="profile-picture-placeholder"></div>
             {/if}
           </button>
         </div>
         <div class="profile-actions">
            <!-- Follow/Unfollow Button -->
            <button
              class="action-button follow-button"
              class:following={isFollowing}
              onclick={toggleFollow}
              disabled={isBlocked}
            >
              {isFollowing ? 'Following' : 'Follow'}
            </button>
            <!-- Report Button -->
            <button class="action-button report-button" onclick={openReportModal} disabled={isBlocked}>
              Report
            </button>
            <!-- Block Button -->
            <button class="action-button block-button" onclick={toggleBlock}>
              {isBlocked ? 'Unblock' : 'Block'}  
            </button>
         </div>
      </div>

      <div class="user-details">
        <div class="user-name-line">
          <h1 class="user-name">{userProfile.name} </h1>
          {#if userProfile.is_verified}
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="20"
              height="20"
              viewBox="0 0 24 24"
              class="verified-icon"
            >
              <path
                fill="#1DA1F2"
                d="M23,12L20.56,9.22L20.9,5.54L17.29,4.72L15.4,1.54L12,3L8.6,1.54L6.71,4.72L3.1,5.53L3.44,9.21L1,12L3.44,14.78L3.1,18.47L6.71,19.29L8.6,22.47L12,21L15.4,22.46L17.29,19.28L20.9,18.46L20.56,14.78L23,12M10,17L6,13L7.41,11.59L10,14.17L16.59,7.58L18,9L10,17Z"
              />
            </svg>
          {/if}
        </div>
        <p class="user-username light-font">@{userProfile.username}</p>
        {#if userProfile.bio}
          <p class="user-bio">{userProfile.bio}</p>
        {/if}
        <p class="user-joined">Joined {formatJoinDate(userProfile.joined_at)}</p>
        <div class="user-stats">
          <span><strong>{userProfile.following_count}</strong> <span class="light-font">Following</span></span>
          <span><strong>{userProfile.followers_count}</strong> <span class="light-font">Followers</span></span>
        </div>
      </div>
    </div>

    <!-- Tabs and Content (conditionally render based on block/privacy) -->
    {#if !isBlocked}
      <div class="profile-tabs">
        <button class:active={activeTab === 'posts'} onclick={() => setActiveTab('posts')} disabled={!canViewContent}>Posts</button>
        <button class:active={activeTab === 'replies'} onclick={() => setActiveTab('replies')} disabled={!canViewContent}>Replies</button>
        <button class:active={activeTab === 'media'} onclick={() => setActiveTab('media')} disabled={!canViewContent}>Media</button>
      </div>

      <div class="tab-content">
        {#if !canViewContent && isProfilePrivate}
          <div class="private-profile-message">
            <h2>This account is private</h2>
            <p>Only approved followers can see @{userProfile.username}'s posts and other activity.</p>
            {#if !isFollowing}
              <!-- Show follow button again here if needed, or rely on the header button -->
               <button
                 class="action-button follow-button"
                 onclick={toggleFollow}
               >
                 Follow
               </button>
            {/if}
          </div>
        {:else if canViewContent}
           {#if activeTab === 'posts'}
             <UserProfilePosts userId={userId} />
           {:else if activeTab === 'replies'}
             <!-- Pass redirectToParent to ensure replies link back to the original thread -->
             <UserProfileReplies userId={userId} />
           {:else if activeTab === 'media'}
             <UserProfileMedia userId={userId} />
           {/if}
        {:else if isBlocked}
           <!-- Content is hidden due to block, message shown above -->
        {:else}
           <!-- Fallback for unexpected state, shouldn't normally be reached -->
           <div class="loading-indicator">Loading content...</div>
        {/if}
      </div>
    {:else}
       <!-- Content area is hidden when blocked, block message is shown in header area -->
    {/if}

  {:else}
    <div class="not-found">
      <h2>User Not Found</h2>
      <p>The profile you are looking for does not exist or could not be loaded.</p>
    </div>
  {/if}
</div>

<style>
  /* Base styles similar to UserProfile.svelte */
  .profile-container {
    max-width: 1000px;
    width: 100%;
    margin: 0 auto;
    background-color: var(--bg-color);
    color: var(--text-color);
    border-left: 1px solid var(--gray-color);
    border-right: 1px solid var(--gray-color);
    min-height: 100vh;
    display: flex;
    flex-direction: column;
    padding-bottom: 50px;
  }

  .loading-indicator,
  .error-message,
  .not-found {
    padding: 48px 16px;
    text-align: center;
    color: var(--text-color);
  }
   .error-message h2, .not-found h2 {
     font-size: 1.5rem;
     font-weight: bold;
     margin-bottom: 8px;
   }
   .error-message p, .not-found p {
     font-size: 1rem;
     color: var(--dark-gray-color);
     margin-bottom: 16px;
   }
   .error-message button {
     padding: 8px 16px;
     background-color: var(--secondary-color);
     color: var(--primary-color);
     border: 1px solid var(--secondary-color);
     border-radius: 999px;
     cursor: pointer;
     font-weight: bold;
     transition: background-color var(--fast-transition-speed);
   }
   .error-message button:hover {
      opacity: 0.9;
   }

  .profile-header {
    border-bottom: 1px solid var(--gray-color);
    position: relative; /* Needed for blocked overlay */
  }

  .profile-header.is-blocked::after {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.1); /* Slight dimming */
    z-index: 2; /* Above content but below buttons */
    pointer-events: none; /* Allow clicks through to buttons */
  }

  .blocked-message {
    padding: 16px;
    background-color: var(--warning-bg-color, #fff3cd);
    color: var(--warning-text-color, #856404);
    border: 1px solid var(--warning-border-color, #ffeeba);
    border-radius: 4px;
    margin: 16px;
    text-align: center;
    z-index: 3; /* Above dimming */
    position: relative;
  }
  .unblock-button {
    margin-left: 10px;
    padding: 4px 8px;
    font-size: 0.9em;
    border: 1px solid currentColor;
    background-color: transparent;
    color: inherit;
    border-radius: 4px;
    cursor: pointer;
  }
  .unblock-button:hover {
    background-color: rgba(0, 0, 0, 0.1);
  }

  .banner-container {
    position: relative;
    height: 200px;
    background-color: var(--light-gray-color);
  }

  .banner-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
   .banner-placeholder {
      width: 100%;
      height: 100%;
      background-color: var(--light-gray-muted-color);
   }

  .profile-info-bar {
     display: flex;
     justify-content: space-between;
     align-items: flex-end;
     padding: 0 16px;
     margin-top: -60px;
     position: relative;
     z-index: 3; /* Above banner and dimming */
  }

  .profile-picture-container {
     border: 4px solid var(--bg-color);
     border-radius: 50%;
     background-color: var(--bg-color);
     width: 120px;
     height: 120px;
  }

  .profile-picture-button {
     padding: 0;
     border: none;
     background: none;
     cursor: pointer;
     border-radius: 50%;
     display: block;
     width: 100%;
     height: 100%;
  }
  .profile-picture-button:disabled {
      cursor: not-allowed;
  }

  .profile-picture {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 50%;
  }
   .profile-picture-placeholder {
      width: 100%;
      height: 100%;
      border-radius: 50%;
      background-color: var(--gray-color);
   }

   .profile-actions {
      display: flex;
      gap: 8px;
      position: relative; /* Ensure buttons are clickable over dimming */
      z-index: 4; /* Above dimming */
   }

   .action-button {
      padding: 8px 16px;
      border: 1px solid var(--dark-gray-color);
      background-color: transparent;
      color: var(--text-color);
      border-radius: 999px;
      cursor: pointer;
      font-weight: bold;
      transition: background-color var(--fast-transition-speed);
      white-space: nowrap; /* Prevent wrapping */
   }
   .action-button:disabled {
       opacity: 0.5;
       cursor: not-allowed;
   }
   .action-button:not(:disabled):hover {
      background-color: var(--light-gray-muted-color);
   }

   .follow-button {
      min-width: 100px; /* Ensure consistent width */
      text-align: center;
   }
   .follow-button.following {
      background-color: var(--primary-accent-color);
      color: white;
      border-color: var(--primary-accent-color);
   }
   .follow-button.following:hover {
      background-color: var(--primary-accent-hover-color);
   }
   /* Add hover style for unfollow state */
   .follow-button.following:hover {
      background-color: var(--error-color); /* Red background on hover */
      border-color: var(--error-color);
      color: white;
   }
   .follow-button.following:hover::before {
      content: 'Unfollow'; /* Change text on hover */
      display: inline-block;
   }
   .follow-button.following span {
      display: none; /* Hide original text on hover */
   }
   .follow-button.following:not(:hover)::before {
      content: 'Following'; /* Original text */
      display: inline-block;
   }


   .report-button, .block-button {
      /* Add specific styles if needed */
   }
   .block-button:not(:disabled):hover {
       background-color: rgba(255, 0, 0, 0.1); /* Subtle red hover for block */
       border-color: var(--error-color);
       color: var(--error-color);
   }


  .user-details {
    padding: 16px;
  }

  .user-name-line {
    display: flex;
    align-items: center;
    gap: 6px; /* Adjust gap as needed */
    margin-bottom: 4px;
  }

  .user-name {
    font-size: 1.5rem;
    font-weight: bold;
    margin: 0; /* Remove default margin */
    color: var(--text-color);
  }

  .verified-icon {
    vertical-align: middle; 
    flex-shrink: 0;
    width: 20px;
    height: 20px;
  }

  .user-username {
    font-size: 1rem;
    color: var(--dark-gray-color);
    margin-bottom: 12px;
  }

  .user-bio {
    font-size: 1rem;
    margin-bottom: 12px;
    color: var(--text-color);
    white-space: pre-wrap;
  }

  .user-joined {
    font-size: 0.9rem;
    margin-bottom: 12px;
    color: var (--gray-color);
  }

  .user-stats {
    display: flex;
    gap: 16px;
    font-size: 0.9rem;
    color: var(--dark-gray-color);
  }
  .user-stats strong {
     color: var(--text-color);
     font-weight: bold;
     /* display: block; */ /* Removed to keep Following/Followers inline */
     font-size: 1.1rem;
     margin-right: 4px; /* Space between count and label */
  }
  .user-stats span { /* Target the outer span containing count+label */
      display: flex;
      align-items: baseline; /* Align count and label nicely */
  }

  .profile-tabs {
    display: flex;
    border-bottom: 1px solid var(--gray-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-color);
    z-index: 10;
  }

  .profile-tabs button {
    flex: 1;
    padding: 16px;
    background: none;
    border: none;
    color: var(--dark-gray-color);
    font-weight: bold;
    cursor: pointer;
    position: relative;
    transition: color var(--fast-transition-speed);
    padding: 15px 0;
    font-size: 1rem;
    font-weight: 600;
  }
  .profile-tabs button:disabled {
      color: var(--disabled-text-color, #aaa);
      cursor: not-allowed;
  }
  .profile-tabs button:not(:disabled):hover {
    background-color: var(--light-gray-muted-color);
    color: var(--text-color);
    background-color: var(--hover-overlay-color);
  }

  .profile-tabs button.active:not(:disabled) {
    color: var(--text-color);
    font-weight: 700;
  }

  .profile-tabs button.active:not(:disabled)::after {
    content: '';
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    height: 4px;
    background-color: var(--primary-accent-color);
    border-radius: 2px;
  }

  .light-font {
    font-weight: 100;
    color: var(--gray-color);
  }

  .tab-content {
      /* Styles for the area holding the tab's component */
  }

  .private-profile-message {
      padding: 48px 16px;
      text-align: center;
      border-top: 1px solid var(--gray-color);
  }
  .private-profile-message h2 {
      font-size: 1.5rem;
      font-weight: bold;
      margin-bottom: 8px;
      color: var(--text-color);
  }
  .private-profile-message p {
      font-size: 1rem;
      color: var(--dark-gray-color);
      margin-bottom: 16px;
  }
  .private-profile-message .follow-button {
      /* Reuse follow button styles or define specific ones */
      margin-top: 16px;
  }


  /* Modal Styles (copied from UserProfile, ensure consistency) */
  .modal-overlay.profile-picture-overlay {
    z-index: 10001;
    background-color: rgba(0, 0, 0, 0.7);
    display: flex;
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
  }
  .modal-content.profile-picture-content {
     max-width: 90vw;
     max-height: 90vh;
     overflow: auto;
     padding: 20px;
     z-index: 10002;
     padding: 15px;
     display: flex;
     flex-direction: column;
     align-items: center;
     justify-content: center;
     background-color: var(--bg-color, white); /* Ensure modal bg matches theme */
     color: var(--text-color, black);
     border-radius: 8px;
     position: relative;
     box-shadow: 0 5px 15px rgba(0,0,0,0.3);
  }

  .modal-close-button {
    position: absolute;
    top: 10px;
    right: 10px;
    background: rgba(0, 0, 0, 0.3);
    border: none;
    border-radius: 50%;
    width: 30px;
    height: 30px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.5rem;
    color: white;
    cursor: pointer;
    line-height: 1;
    padding: 0;
    z-index: 10003; /* Above image */
  }
  .modal-close-button:hover {
    background: rgba(0, 0, 0, 0.5);
  }

  .preview-image {
    display: block;
    max-width: 100%;
    max-height: calc(90vh - 60px); /* Adjust max height considering padding/button */
    object-fit: contain;
    margin: auto;
    border-radius: 4px;
  }
</style>