<script lang="ts">
  import { onMount } from "svelte";
  import userService from "$lib/api/services/user-service";
  import type { GetUserProfileResponse } from "$lib/api/dtos/user/response/profile";
  import { toastStore } from "$lib/stores/toastStore";
  import authService from "$lib/api/services/auth-service";
    import EditProfileModal from "$lib/components/user/EditProfileModal.svelte";

  const props = $props();

  let userProfile = $state<GetUserProfileResponse | null>(null);
  let isLoading = $state(true);
  let errorLoading = $state<string | null>(null);
  let activeTab = $state<'posts' | 'replies' | 'likes' | 'media'>('posts');
  let showProfilePictureModal = $state(false);
  let showEditProfileModal = $state(false); 

  onMount(async () => {
    const status = await authService.checkAuthStatus();
    if (status.isAuthenticated == false) {
      authService.logout();
    }
  });

  $effect(() => {
    if (props.userId) {
      loadUserProfile();
    }
  });

  async function loadUserProfile() {
    if (!props.userId) return;
    isLoading = true;
    errorLoading = null;
    // Keep existing profile while loading to avoid flicker if modal was open
    // userProfile = null;

    try {
      const response = await userService.getUserProfile({ user_id: props.userId });
      // Remove artificial delay unless needed for testing
      // await new Promise(r => setTimeout(r, 500));

      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        userProfile = response.payload;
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

  function setActiveTab(tab: 'posts' | 'replies' | 'likes' | 'media') {
    activeTab = tab;
  }

  function openEditProfileModal() {
    if (userProfile) {
      showEditProfileModal = true;
    } else {
      toastStore.show("Info", "Profile data not loaded yet.", "info");
    }
  }

  function closeEditProfileModal() {
    showEditProfileModal = false;
  }

  function openProfilePicturePreview() {
    if (userProfile?.profile_image_url) {
      showProfilePictureModal = true;
    } else {
      toastStore.show("Info", "No profile picture available to preview.", "info");
    }
  }

  function closeProfilePicturePreview() {
    showProfilePictureModal = false;
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
        if (showEditProfileModal) {
            closeEditProfileModal();
        } else if (showProfilePictureModal) {
            closeProfilePicturePreview();
        }
    }
  }
</script>

<svelte:window on:keydown={handleKeydown}/>

{#if showEditProfileModal && userProfile}
  <EditProfileModal userProfile={userProfile} close={closeEditProfileModal} />
{/if}

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
{#if showProfilePictureModal}
  <div class="modal-overlay profile-picture-overlay" onclick={closeProfilePicturePreview}>
    <div class="modal-content profile-picture-content" onclick={(e) => e.stopPropagation()}>
      <button class="modal-close-button" onclick={closeProfilePicturePreview}>&times;</button>
      {#if userProfile?.profile_image_url}
        <img src={userProfile.profile_image_url} alt={`${userProfile.username}'s profile picture`} class="preview-image" />
      {:else}
        <p>No image to display.</p>
      {/if}
    </div>
  </div>
{/if}

<div class="profile-container">
  {#if isLoading && !userProfile} <!-- Show loading only if no profile data exists yet -->
    <div class="loading-indicator">Loading profile...</div>
  {:else if errorLoading}
    <div class="error-message">
      <h2>Error Loading Profile</h2>
      <p>{errorLoading}</p>
      <button onclick={loadUserProfile}>Retry</button>
    </div>
  {:else if userProfile}
    <div class="profile-header">
      <div class="banner-container">
        {#if userProfile.banner_image_url}
          <img src={userProfile.banner_image_url} alt="User banner" class="banner-image" />
        {:else}
          <div class="banner-placeholder"></div>
        {/if}
      </div>
      <div class="profile-info-bar">
         <div class="profile-picture-container">
           <button class="profile-picture-button" onclick={openProfilePicturePreview}>
             {#if userProfile.profile_image_url}
               <img src={userProfile.profile_image_url} alt="User profile" class="profile-picture" />
             {:else}
               <div class="profile-picture-placeholder"></div>
             {/if}
           </button>
         </div>
         <div class="profile-actions">
            <button class="edit-profile-button" onclick={openEditProfileModal}>Edit profile</button>
         </div>
      </div>

      <div class="user-details">
        <h1 class="user-name">{userProfile.name}</h1>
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

    <div class="profile-tabs">
      <button class:active={activeTab === 'posts'} onclick={() => setActiveTab('posts')}>Posts</button>
      <button class:active={activeTab === 'replies'} onclick={() => setActiveTab('replies')}>Replies</button>
      <button class:active={activeTab === 'likes'} onclick={() => setActiveTab('likes')}>Likes</button>
      <button class:active={activeTab === 'media'} onclick={() => setActiveTab('media')}>Media</button>
    </div>

    <div class="tab-content">
      {#if activeTab === 'posts'}
        <div class="tab-pane">Posts content goes here (Not Implemented)</div>
      {:else if activeTab === 'replies'}
        <div class="tab-pane">Replies content goes here (Not Implemented)</div>
      {:else if activeTab === 'likes'}
        <div class="tab-pane">Likes content goes here (Not Implemented)</div>
      {:else if activeTab === 'media'}
        <div class="tab-pane">Media content goes here (Not Implemented)</div>
      {/if}
    </div>

  {:else}
    <div class="not-found">
      <h2>User Not Found</h2>
      <p>The profile you are looking for does not exist or could not be loaded.</p>
    </div>
  {/if}
</div>

<style>
  .profile-container {
    max-width: 600px; /* Adjust as needed, similar to ThreadDetails */
    width: 100%;
    margin: 0 auto;
    background-color: var(--bg-color);
    color: var(--text-color);
    border-left: 1px solid var(--gray-color); /* Use CSS var */
    border-right: 1px solid var(--gray-color); /* Use CSS var */
    min-height: 100vh;
    display: flex;
    flex-direction: column;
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
     color: var(--dark-gray-color); /* Use CSS var */
     margin-bottom: 16px;
   }
   .error-message button {
     padding: 8px 16px;
     background-color: var(--secondary-color); /* Use CSS var */
     color: var(--primary-color); /* Use CSS var */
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
    border-bottom: 1px solid var(--gray-color); /* Use CSS var */
  }

  .banner-container {
    position: relative;
    height: 200px; /* Adjust height as needed */
    background-color: var(--light-gray-color); /* Placeholder bg */
  }

  .banner-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
   .banner-placeholder {
      width: 100%;
      height: 100%;
      background-color: var(--light-gray-muted-color); /* Placeholder bg */
   }

  .profile-info-bar {
     display: flex;
     justify-content: space-between;
     align-items: flex-end;
     padding: 0 16px;
     margin-top: -60px; /* Overlap banner */
     position: relative;
     z-index: 1;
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

   /* .profile-actions {
      Styles for action buttons like Edit Profile, Follow, etc
   } */

   .edit-profile-button {
      padding: 8px 16px;
      border: 1px solid var(--dark-gray-color);
      background-color: transparent;
      color: var(--text-color);
      border-radius: 999px;
      cursor: pointer;
      font-weight: bold;
      transition: background-color var(--fast-transition-speed);
   }
   .edit-profile-button:hover {
      background-color: var(--light-gray-muted-color);
   }


  .user-details {
    padding: 16px;
  }

  .user-name {
    font-size: 1.5rem;
    font-weight: bold;
    margin: 0 0 4px 0;
    color: var(--text-color);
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
  }

  .profile-tabs {
    display: flex;
    border-bottom: 1px solid var(--gray-color);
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
  }

  .light-font {
    font-weight: 100;
  }

  .profile-tabs button:hover {
    background-color: var(--light-gray-muted-color);
    color: var(--text-color);
  }

  .profile-tabs button.active {
    color: var(--text-color);
  }

  .profile-tabs button.active::after {
    content: '';
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    height: 4px;
    background-color: var(--secondary-color);
    border-radius: 2px;
  }

  .tab-pane {
     padding: 24px 16px;
     text-align: center;
     color: var(--dark-gray-color);
  }

  .modal-overlay.profile-picture-overlay {
    z-index: 10001;
  }
  .modal-content.profile-picture-content {
     max-width: 90vw;
     max-height: 90vh;
     overflow: auto;
     padding: 20px;
     z-index: 10002;
  }

  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background-color: rgba(0, 0, 0, 0.7);
    display: flex;
    justify-content: center;
    align-items: center;
  }

  .modal-content {
    background-color: var(--bg-color, white);
    color: var(--text-color, black);
    border-radius: 8px;
    position: relative;
    box-shadow: 0 5px 15px rgba(0,0,0,0.3);
  }

   .modal-close-button {
    position: absolute;
    top: 5px;
    right: 10px;
    background: none;
    border: none;
    font-size: 1.8rem;
    color: var(--dark-gray-color);
    cursor: pointer;
    line-height: 1;
    padding: 0 5px;
  }
  .modal-close-button:hover {
    color: var(--text-color);
  }

  .preview-image {
    display: block;
    max-width: 100%;
    max-height: 80vh;
    object-fit: contain;
    margin: auto;
  }
</style>
