<script lang="ts">
  import { toastStore } from "../../stores/toastStore";

  let newThreadContent = $state("");

  function createNewThread() {
    if (!newThreadContent.trim()) {
      toastStore.show("Error", "Thread content cannot be empty", "error");
      return;
    }

    toastStore.show("Success", "Thread created successfully!", "success");
    newThreadContent = "";
  }
</script>

<div class="create-thread">
  <div class="thread-form">
    <div class="user-avatar">
      <img src="https://picsum.photos/400" alt="profile" />
    </div>
    <div class="thread-input-container">
      <textarea
        placeholder="What's happening?"
        bind:value={newThreadContent}
        rows="3"
      ></textarea>
      <div class="thread-form-actions">
        <div class="thread-form-tools">
          <!-- TODO: Implement tool buttons functionality -->
          <button type="button" class="tool-button">
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="20"
              height="20"
              viewBox="0 0 24 24"
            >
              <path
                fill="currentColor"
                d="M19.5 12c0-1.2-.5-2.3-1.3-3.1-.8-.8-1.9-1.3-3-1.4-1.2 0-2.3.5-3.1 1.3l-1.1 1.1-1.1-1.1C9 7.9 7.9 7.4 6.7 7.4c-1.1.1-2.2.6-3 1.4-.8.8-1.3 1.9-1.3 3.1 0 1.2.5 2.3 1.3 3.1L9.3 20.4l1.4-1.4-5.7-5.7c-.5-.5-.8-1.1-.8-1.8s.3-1.4.8-1.8c.4-.4 1-.7 1.7-.7.7 0 1.3.3 1.8.7l2.5 2.5 2.5-2.5c.5-.5 1.1-.7 1.8-.7s1.3.2 1.8.7c.5.5.8 1.1.8 1.8s-.3 1.4-.8 1.8l-5.7 5.7 1.4 1.4 5.7-5.7c.8-.9 1.2-2 1.2-3.2z"
              />
            </svg>
          </button>
          <button type="button" class="tool-button">
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="20"
              height="20"
              viewBox="0 0 24 24"
            >
              <path
                fill="currentColor"
                d="M4.75 21.5h14.5c.97 0 1.75-.78 1.75-1.75V4.25c0-.97-.78-1.75-1.75-1.75H4.75C3.78 2.5 3 3.28 3 4.25v15.5c0 .97.78 1.75 1.75 1.75zm9-2.5H10.5v-4.58l-1.43 1.42-1.41-1.41 4.01-4.01 4.01 4.01-1.41 1.41-1.42-1.42V19z"
              />
            </svg>
          </button>
        </div>
        <button class="post-button" type="button" onclick={createNewThread}
          >Post</button
        >
      </div>
    </div>
  </div>
</div>

<style>
  .create-thread {
    padding: 16px;
    border-bottom: 1px solid var(--gray-color);
  }

  .thread-form {
    display: flex;
    gap: 12px;
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .thread-input-container {
    flex-grow: 1;
  }

  textarea {
    width: 100%;
    background: transparent;
    border: none;
    color: var(--secondary-color);
    font-size: 18px;
    resize: none;
    padding: 8px 0;
  }

  textarea:focus {
    outline: none;
  }

  .thread-form-actions {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 8px;
  }

  .thread-form-tools {
    display: flex;
    gap: 8px;
  }

  .tool-button {
    background: transparent;
    border: none;
    color: var(--secondary-color);
    cursor: pointer;
    padding: 8px;
    border-radius: 50%;
  }

  .post-button {
    background-color: var(--secondary-color);
    color: var(--primary-color);
    border-radius: 9999px;
    border: none;
    padding: 8px 16px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
  }
</style>
