<script lang="ts">
  import { toastStore } from "../../stores/toastStore";
  import type { UserProfileResponse } from "$lib/api/dtos/user/response/profile.d";
  import authService from "$lib/api/services/auth-service";
  import MediaUploader from "$lib/components/features/post/post-components/MediaUploader.svelte";
  import PollCreator from "$lib/components/features/post/post-components/PollCreator.svelte";
  import CategorySelector from "$lib/components/features/post/post-components/CategorySelector.svelte";
  import ReplyOptions from "$lib/components/features/post/post-components/ReplyOptions.svelte";
  import PostActions from "$lib/components/features/post/post-components/PostActions.svelte";
  import type { CategoryDTO } from "$lib/api/dtos/content/response/get-categories.d";
  import contentService from "$lib/api/services/content-service";
  import type { CreateThreadFormData } from "$lib/api/dtos/content/request/create-thread";

  const props = $props<{ parentThreadId?: string }>();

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
  const communities = $state([
    { id: "1", name: "Tech Enthusiasts" },
    { id: "2", name: "Sports Fans" },
    { id: "3", name: "Food Lovers" },
  ]);
  let showPoll = $state(false);
  let pollOptions = $state(["", ""]);
  let pollDuration = $state("1d");

  const MAX_CHARS = 280;
  let remainingChars = $derived(MAX_CHARS - postContent.length);
  let circlePercent = $derived((postContent.length / MAX_CHARS) * 100);

  let availableCategories = $state<CategoryDTO[]>([]);

  $effect(() => {
    loadUserProfile();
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

  function handleCategoryToggle(categoryId: string) {
    const categoryIndex = selectedCategories.findIndex(
      (c) => c.id === categoryId,
    );

    if (categoryIndex > -1) {
      selectedCategories = selectedCategories.filter((c) => c.id !== categoryId);
    } else {
      const categoryToAdd = availableCategories.find((c) => c.id === categoryId);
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

    isSubmitting = true;

    const formData: CreateThreadFormData = {
      content: postContent,
      reply_permission: replyOption as "Everyone" | "Following" | "Verified",
      medias: selectedFiles,
    };

    if (props.parentThreadId) {
      formData.parent_thread_id = props.parentThreadId;
    }

    if (isScheduled && scheduledDateTime) {
      try {
        formData.scheduled_post_time = new Date(scheduledDateTime).toISOString();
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

    // Community logic can be added back if needed
    // if (postTarget === 'community' && selectedCommunity) {
    //   formData.community_id = selectedCommunity;
    // }

    if (selectedCategories.length > 0) {
      formData.category_ids = JSON.stringify(selectedCategories.map((c) => c.id));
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
        toastStore.show(
          "Success!",
          `Thread created successfully (ID: ${response.payload.thread_id})`,
          "success",
        );
        resetForm();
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

  // No handleClose needed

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

<div class="create-thread">
  <div class="thread-form">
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
      <!-- Optional: Add post line if desired -->
      <!-- <div class="post-line"></div> -->
    </div>

    <div class="post-content">
      <textarea
        placeholder="What's happening?"
        bind:value={postContent}
        maxlength={MAX_CHARS}
        rows="3"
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

      <div class="thread-form-actions">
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
            disabled={isScheduled} 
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

          <!-- Community target selector removed for simplicity, can be added back -->
          <!-- <div class="target-selector"> ... </div> -->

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
              !showPoll)}
          on:submitPost={submitPost}
        />
      </div>
    </div>
  </div>
</div>

<style>
  .create-thread {
    padding: 16px;
    border-bottom: 1px solid var(--light-gray-color); 
    color: var(--text-color); /* Ensure text color is set */
  }

  .thread-form {
    display: flex;
    gap: 12px;
  }

  .user-info {
    margin-right: 12px; /* Adjust spacing if needed */
    display: flex;
    flex-direction: column;
    align-items: center;
    flex-shrink: 0; /* Prevent avatar from shrinking */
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

  .post-content {
    flex-grow: 1;
    overflow-y: hidden; 
  }

  textarea {
    width: 100%;
    border: none;
    resize: none;
    font-family: var(--font-family);
    font-size: 18px; 
    background-color: transparent;
    color: var(--text-color);
    padding: 8px 0; 
    outline: none;
    min-height: 80px; 
  }

  .thread-form-actions {
    padding-top: 16px;
    border-top: 1px solid var(--light-gray-color);
    margin-top: 16px; 
    display: flex; 
    justify-content: space-between;
    align-items: flex-end;
  }

  .media-options {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 4px; 
  }

  .media-button {
    background: none;
    border: none;
    color: var(--primary-color); 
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
    color: var(--light-gray-color);
    cursor: not-allowed;
  }

  .media-button svg {
    width: 20px;
    height: 20px;
    fill: currentColor; /* Changed from "black" to inherit color */
  }

  /* Styles for selected categories and schedule container */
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

  /* Remove old tool button styles if not needed */
  /* .tool-button { ... } */

  /* Ensure PostActions component aligns correctly */
  /* No specific style needed if PostActions handles its own layout */

  /* Remove old post button style */
  /* .post-button { ... } */
</style>
