<script lang="ts">
  import { toastStore } from "$lib/stores/toastStore";
  import type { UserProfileResponse } from "$lib/api/dtos/user/response/profile.d";
  import authService from "$lib/api/services/auth-service";
  import communityService from "$lib/api/services/community-service";
  import Modal from "$lib/components/ui/Modal.svelte";
  import MediaUploader from "$lib/components/features/post/post-components/MediaUploader.svelte";
  import PollCreator from "$lib/components/features/post/post-components/PollCreator.svelte";
  import CategorySelector from "$lib/components/features/post/post-components/CategorySelector.svelte";
  import ReplyOptions from "$lib/components/features/post/post-components/ReplyOptions.svelte";
  import PostActions from "$lib/components/features/post/post-components/PostActions.svelte";
  import type { CategoryDTO } from "$lib/api/dtos/content/response/get-categories.d";
  import contentService from "$lib/api/services/content-service";
  import type { CreateThreadFormData } from "$lib/api/dtos/content/request/create-thread";
  import type { CommunityPreview } from "$lib/api/dtos/community/response/community.d"; 

  const { show = false, onClose = () => {} } = $props();

  let user = $state<UserProfileResponse | null>(null);
  let isLoading = $state(true);
  let isSubmitting = $state(false);
  let postContent = $state("");
  let selectedFiles = $state<File[]>([]);
  let filePreviewUrls = $state<string[]>([]);
  let replyOption = $state("everyone");
  let selectedCategories = $state<CategoryDTO[]>([]);
  let scheduledDateTime = $state<string | null>(null);
  let isScheduled = $state(false);
  let postTarget = $state("personal");
  let selectedCommunity = $state("");
  
  let communities = $state<CommunityPreview[]>([]);
  let loadingCommunities = $state(false);
  
  let showPoll = $state(false);
  let pollOptions = $state(["", ""]);
  let pollDuration = $state("1d");

  const MAX_CHARS = 280;
  let remainingChars = $derived(MAX_CHARS - postContent.length);
  let circlePercent = $derived((postContent.length / MAX_CHARS) * 100);

  let availableCategories = $state<CategoryDTO[]>([]);

  $effect(() => {
    if (show) {
      loadUserProfile();
      loadJoinedCommunities(); 
    }
  });

  async function loadUserProfile() {
    isLoading = true;
    try {
      const response = await authService.getCurrentUserProfile();
      if (
        response.statusCode >= 200 &&
        response.statusCode < 300 &&
        response.payload
      ) {
        user = response.payload;
      } else {
        toastStore.show("Failed to get user profile", response.error, "error");
        user = null;
      }
    } catch (e: unknown) {
      if (e instanceof Error)
        toastStore.show("Exception fetching user profile", e.message, "error");
      user = null;
    } finally {
      isLoading = false;
    }
  }

  async function loadJoinedCommunities() {
    try {
      const response = await communityService.getJoinedCommunities({
        page: 1,
        limit: 1000
      });

      console.log(response);
      
      if (
        response.statusCode >= 200 &&
        response.statusCode < 300 &&
        response.payload
      ) {
        communities = response.payload.communities; 
      } else {
        communities = [];
        toastStore.show(
          "Failed to load communities",
          response.error || "Could not retrieve your communities.",
          "error"
        );
      }
    } catch (e) {
      console.error("Error loading joined communities:", e);
      return [];
    }
  }

  function handleCategoryToggle(categoryId: string) {
    const categoryIndex = selectedCategories.findIndex(
      (c) => c.id === categoryId,
    );

    if (categoryIndex > -1) {
      selectedCategories = selectedCategories.filter(
        (c) => c.id !== categoryId,
      );
    } else {
      const categoryToAdd = availableCategories.find(
        (c) => c.id === categoryId,
      );
      if (categoryToAdd) {
        selectedCategories = [...selectedCategories, categoryToAdd];
      }
    }
  }

  function parseDurationToMinutes(duration: string): number {
    const value = parseInt(duration.slice(0, -1));
    const unit = duration.slice(-1);
    switch (unit) {
      case "d":
        return value * 24 * 60;
      case "h":
        return value * 60;
      case "m":
        return value;
      default:
        return 24 * 60;
    }
  }

  async function submitPost() {
    if (isSubmitting) return;
    
    if (postTarget === "community" && !selectedCommunity) {
      toastStore.show(
        "Community Required",
        "Please select a community to post in",
        "error"
      );
      return;
    }

    isSubmitting = true;

    const formData: CreateThreadFormData = {
      content: postContent,
      reply_permission: replyOption as "Everyone" | "Following" | "Verified",
      medias: selectedFiles,
    };

    if (isScheduled && scheduledDateTime) {
      try {
        formData.scheduled_post_time = new Date(
          scheduledDateTime,
        ).toISOString();
      } catch (e) {
        console.error("Error parsing scheduled date:", e);
        toastStore.show(
          "Invalid Date",
          "Scheduled date format is invalid.",
          "error",
        );
        isSubmitting = false;
        return;
      }
    }

    if (postTarget === "community" && selectedCommunity) {
      formData.community_id = selectedCommunity;
    }

    if (selectedCategories.length > 0) {
      formData.category_ids = JSON.stringify(
        selectedCategories.map((c) => c.id),
      );
    }

    if (showPoll) {
      const pollData = {
        duration_minutes: parseDurationToMinutes(pollDuration),
        options: pollOptions
          .filter((opt) => opt.trim() !== "")
          .map((opt) => ({ option_text: opt })),
      };
      if (pollData.options.length < 2) {
        toastStore.show(
          "Invalid Poll",
          "A poll must have at least two options.",
          "error",
        );
        isSubmitting = false;
        return;
      }
      formData.poll = JSON.stringify(pollData);
    }

    try {
      const response = await contentService.createThread(formData);

      if (
        response.statusCode >= 200 &&
        response.statusCode < 300 &&
        response.payload
      ) {
        const targetType = postTarget === "community" ? 
          "in community" : 
          "to your profile";
        
        toastStore.show(
          "Success!",
          `Thread posted ${targetType} successfully`,
          "success",
        );
        resetForm();
        onClose();

        await new Promise((r) => setTimeout(r, 500));

        window.location.reload();
      } else {
        toastStore.show(
          "Failed to create thread",
          response.error || "An unknown error occurred",
          "error",
        );
      }
    } catch (e: unknown) {
      console.error("Error submitting post:", e);
      if (e instanceof Error) {
        toastStore.show("Submission Error", e.message, "error");
      } else {
        toastStore.show(
          "Submission Error",
          "An unexpected error occurred.",
          "error",
        );
      }
    } finally {
      isSubmitting = false;
    }
  }

  function resetForm() {
    postContent = "";
    selectedFiles = [];
    filePreviewUrls.forEach((url) => URL.revokeObjectURL(url));
    filePreviewUrls = [];
    replyOption = "everyone";
    selectedCategories = [];
    scheduledDateTime = null;
    isScheduled = false;
    postTarget = "personal";
    selectedCommunity = "";
    showPoll = false;
    pollOptions = ["", ""];
    pollDuration = "1d";
  }

  function handleClose() {
    resetForm();
    onClose();
  }

  function handleFileUpload(e: CustomEvent) {
    const { files, previews } = e.detail;
    selectedFiles = files;
    filePreviewUrls = previews;
  }

  function handleFileRemove(e: CustomEvent) {
    const { files, previews } = e.detail;
    selectedFiles = files;
    filePreviewUrls = previews;
  }

  function handlePollUpdate(e: CustomEvent) {
    const { options, duration } = e.detail;
    pollOptions = options;
    pollDuration = duration;
  }

  function toggleScheduling() {
    isScheduled = !isScheduled;
    if (isScheduled && !scheduledDateTime) {
      const now = new Date();
      now.setMinutes(now.getMinutes() + 30);
      scheduledDateTime = now.toISOString().slice(0, 16);
    }
  }

  function handleAvailableCategoriesUpdate(
    event: CustomEvent<{ categories: CategoryDTO[] }>,
  ) {
    availableCategories = event.detail.categories;
  }
</script>

<Modal {show} on:close={handleClose}>
  <div class="create-post-modal">
    <div class="modal-header">
      <button
        aria-label="close-button"
        class="close-button"
        type="button"
        onclick={handleClose}
      >
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <g>
            <path
              d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"
            ></path>
          </g>
        </svg>
      </button>
      <div class="post-target-selector">
        {#if postTarget === "community"}
          <select bind:value={selectedCommunity} class="community-select" disabled={loadingCommunities}>
            <option value="" disabled>Select a community</option>
            {#if loadingCommunities}
              <option value="" disabled>Loading communities...</option>
            {:else}
              {#each communities as community (community.id)}
                <option value={community.id}>{community.name}</option>
              {/each}
            {/if}
          </select>
        {:else}
          <span class="post-target-label">Personal Post</span>
        {/if}
      </div>
    </div>

    <div class="modal-body">
      <div class="user-info">
        {#if isLoading}
          <div class="avatar-placeholder"></div>
        {:else if user}
          <div class="user-avatar">
            <img
              src={user.profile_image_url || "https://via.placeholder.com/40"}
              alt="User avatar"
            />
          </div>
        {:else}
          <div class="avatar-placeholder"></div>
        {/if}
        <div class="post-line"></div>
      </div>

      <div class="post-content">
        <textarea
          placeholder="What's happening?"
          bind:value={postContent}
          maxlength={MAX_CHARS}
          rows="4"
        ></textarea>

        {#if filePreviewUrls.length > 0}
          <MediaUploader
            files={selectedFiles}
            previews={filePreviewUrls}
            on:fileRemove={handleFileRemove}
            readOnly={true}
          />
        {/if}

        {#if showPoll}
          <PollCreator
            options={pollOptions}
            duration={pollDuration}
            on:pollUpdate={handlePollUpdate}
            on:removePoll={() => (showPoll = false)}
          />
        {/if}

        {#if selectedCategories.length > 0}
          <div class="selected-categories">
            {#each selectedCategories as category (category.id)}
              <span id={category.id} class="category-tag">
                {category.name}
                <button
                  type="button"
                  onclick={() => handleCategoryToggle(category.id)}>×</button
                >
              </span>
            {/each}
          </div>
        {/if}

        {#if isScheduled}
          <div class="schedule-container">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g>
                <path
                  d="M6 3V2h2v1h6V2h2v1h1.5C18.88 3 20 4.119 20 5.5v2h-2v-2c0-.276-.22-.5-.5-.5H18v1h-2V5H8v1H6V5H4.5c-.28 0-.5.224-.5.5v12c0 .276.22.5.5.5h3v2h-3C3.12 20 2 18.881 2 17.5v-12C2 4.119 3.12 3 4.5 3H6zm9.5 8c-2.49 0-4.5 2.015-4.5 4.5s2.01 4.5 4.5 4.5 4.5-2.015 4.5-4.5-2.01-4.5-4.5-4.5zM15.5 7h2v2h-2V7zm-8 3.5v-2h11v2h-11zm.5 5.5h2v2h-2v-2zm3 0h2v2h-2v-2z"
                ></path>
              </g>
            </svg>
            <input
              type="datetime-local"
              bind:value={scheduledDateTime}
              min={new Date().toISOString().slice(0, 16)}
            />
            <button
              type="button"
              class="remove-schedule"
              onclick={() => (isScheduled = false)}>×</button
            >
          </div>
        {/if}
      </div>
    </div>

    <div class="modal-footer">
      <div class="media-options">
        <MediaUploader
          files={selectedFiles}
          previews={filePreviewUrls}
          on:fileUpload={handleFileUpload}
          maxFiles={4}
          currentFiles={selectedFiles.length}
        />

        <button
          aria-label="button"
          type="button"
          class="media-button"
          title="Create poll"
          disabled={showPoll}
          onclick={() => (showPoll = !showPoll)}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <g>
              <path
                d="M6 5c-1.1 0-2 .895-2 2s.9 2 2 2 2-.895 2-2-.9-2-2-2zM2 7c0-2.209 1.79-4 4-4s4 1.791 4 4-1.79 4-4 4-4-1.791-4-4zm20 1H12V6h10v2zM6 15c-1.1 0-2 .895-2 2s.9 2 2 2 2-.895 2-2-.9-2-2-2zm-4 2c0-2.209 1.79-4 4-4s4 1.791 4 4-1.79 4-4 4-4-1.791-4-4zm20 1H12v-2h10v2zM7 7c0 .552-.45 1-1 1s-1-.448-1-1 .45-1 1-1 1 .448 1 1z"
              ></path>
            </g>
          </svg>
        </button>

        <CategorySelector
          selectedCategories={selectedCategories.map((c) => c.id)}
          on:categoryToggle={(event) =>
            handleCategoryToggle(event.detail.categoryId)}
          on:availableCategoriesUpdate={handleAvailableCategoriesUpdate}
        />

        <button
          aria-label="media-button"
          type="button"
          class="media-button"
          title="Schedule post"
          onclick={toggleScheduling}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <g>
              <path
                d="M6 3V2h2v1h6V2h2v1h1.5C18.88 3 20 4.119 20 5.5v2h-2v-2c0-.276-.22-.5-.5-.5H18v1h-2V5H8v1H6V5H4.5c-.28 0-.5.224-.5.5v12c0 .276.22.5.5.5h3v2h-3C3.12 20 2 18.881 2 17.5v-12C2 4.119 3.12 3 4.5 3H6zm9.5 8c-2.49 0-4.5 2.015-4.5 4.5s2.01 4.5 4.5 4.5 4.5-2.015 4.5-4.5-2.01-4.5-4.5-4.5zM15.5 7h2v2h-2V7zm-8 3.5v-2h11v2h-11zm.5 5.5h2v2h-2v-2zm3 0h2v2h-2v-2z"
              ></path>
            </g>
          </svg>
        </button>

        <div class="target-selector">
          <button
            type="button"
            class="target-button"
            class:active={postTarget === "personal"}
            onclick={() => {
              postTarget = "personal";
              selectedCommunity = "";
            }}
          >
            Personal
          </button>
          <button
            type="button"
            class="target-button"
            class:active={postTarget === "community"}
            onclick={() => {
              postTarget = "community";
              if (communities.length === 0 && !loadingCommunities) {
                loadJoinedCommunities();
              }
            }}
          >
            Community
          </button>
        </div>

        <ReplyOptions
          selectedOption={replyOption}
          on:optionChange={(e) => (replyOption = e.detail.option)}
        />
      </div>

      <PostActions
        {remainingChars}
        {circlePercent}
        disabled={isSubmitting ||
          remainingChars < 0 ||
          (postContent.trim() === "" &&
            selectedFiles.length === 0 &&
            !showPoll) ||
          (postTarget === "community" && !selectedCommunity)} 
        on:submitPost={submitPost}
      />
    </div>
  </div>
</Modal>

<style>
  .create-post-modal {
    color: var(--text-color);
    width: 600px;
    max-width: 100%;
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--light-gray-color);
  }

  .close-button {
    background: none;
    border: none;
    color: var(--text-color);
    width: 34px;
    height: 34px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background-color var(--fast-transition-speed);
    padding: 0;
  }

  .close-button:hover {
    background-color: var(--light-gray-muted-color);
  }

  .close-button svg {
    width: 20px;
    height: 20px;
    fill: currentColor;
  }

  .post-target-selector {
    display: flex;
    align-items: center;
  }

  .post-target-label {
    font-weight: bold;
    font-size: 15px;
  }

  .community-select {
    background-color: var(--bg-color);
    color: var(--text-color);
    border: 1px solid var(--light-gray-color);
    padding: 8px 12px;
    border-radius: var(--rounded-border-radius);
    font-weight: bold;
    min-width: 200px;
  }
  
  .community-select:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }

  .modal-body {
    padding: 16px 0;
    display: flex;
  }

  .user-info {
    margin-right: 12px;
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .avatar-placeholder {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background-color: var(--light-gray-color);
  }

  .post-line {
    width: 2px;
    flex-grow: 1;
    background-color: var(--light-gray-color);
    margin-top: 8px;
  }

  .post-content {
    flex-grow: 1;
    overflow-y: hidden;
  }

  textarea {
    width: 100%;
    border: none;
    resize: none;
    font-family: var(--font-family);
    font-size: 20px;
    background-color: transparent;
    color: var(--text-color);
    padding: 0;
    outline: none;
    min-height: 120px;
  }

  .selected-categories {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 16px;
  }

  .category-tag {
    background-color: var(--light-gray-color);
    color: var(--text-color);
    padding: 6px 12px;
    border-radius: 16px;
    font-size: 14px;
    display: flex;
    align-items: center;
  }

  .category-tag button {
    background: none;
    border: none;
    color: var(--text-color);
    margin-left: 6px;
    cursor: pointer;
    font-size: 16px;
    line-height: 1;
    padding: 0;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .schedule-container {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 16px;
    padding: 8px 12px;
    background-color: var(--light-gray-muted-color);
    border-radius: var(--rounded-border-radius);
  }

  .schedule-container svg {
    width: 20px;
    height: 20px;
    fill: currentColor;
  }

  .schedule-container input {
    flex-grow: 1;
    background: transparent;
    border: none;
    color: var(--text-color);
    font-family: var(--font-family);
  }

  .remove-schedule {
    background: none;
    border: none;
    color: var(--text-color);
    cursor: pointer;
    font-size: 18px;
    line-height: 1;
    padding: 0;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .modal-footer {
    padding-top: 16px;
    border-top: 1px solid var(--light-gray-color);
  }

  .media-options {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
  }

  .media-button {
    background: none;
    border: none;
    color: var(--text-color);
    width: 34px;
    height: 34px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background-color var(--fast-transition-speed);
    padding: 0;
  }

  .media-button:hover:not(:disabled) {
    background-color: var(--light-gray-muted-color);
  }

  .media-button:disabled {
    color: var(--gray-color);
    cursor: not-allowed;
  }

  .media-button svg {
    width: 20px;
    height: 20px;
    fill: currentColor;
  }

  .target-selector {
    display: flex;
    border-radius: var(--rounded-border-radius);
    overflow: hidden;
    border: 1px solid var(--light-gray-color);
    margin-left: 8px;
  }

  .target-button {
    background: none;
    border: none;
    color: var(--text-color);
    padding: 6px 12px;
    cursor: pointer;
    font-size: 14px;
  }

  .target-button.active {
    background-color: var(--light-gray-color);
    color: var(--secondary-color);
  }
</style>
