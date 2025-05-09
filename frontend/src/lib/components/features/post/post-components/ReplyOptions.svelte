<script lang="ts">
  import { createEventDispatcher } from "svelte";

  const { selectedOption = "everyone" } = $props();

  let showDropdown = $state(false);

  const dispatch = createEventDispatcher();

  function toggleDropdown() {
    showDropdown = !showDropdown;
  }

  function selectOption(option: string) {
    dispatch("optionChange", { option });
    showDropdown = false;
  }

  function handleClickOutside(event: MouseEvent) {
    const target = event.target as HTMLElement;
    if (!target.closest(".reply-options")) {
      showDropdown = false;
    }
  }

  function getOptionLabel(option: string): string {
    switch (option) {
      case "everyone":
        return "Everyone can reply";
      case "following":
        return "Accounts you follow";
      case "verified":
        return "Verified accounts";
      default:
        return "Everyone can reply";
    }
  }
</script>

<svelte:window on:click={handleClickOutside} />

<div class="reply-options">
  <button class="reply-button" type="button" onclick={toggleDropdown}>
    <span>{getOptionLabel(selectedOption)}</span>
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <g>
        <path
          d="M3.543 8.96l1.414-1.42L12 14.59l7.043-7.05 1.414 1.42L12 17.41 3.543 8.96z"
        ></path>
      </g>
    </svg>
  </button>

  {#if showDropdown}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="dropdown-content">
      <div class="reply-option" onclick={() => selectOption("everyone")}>
        {#if selectedOption === "everyone"}
          <svg viewBox="0 0 24 24" aria-hidden="true" class="reply-check">
            <g>
              <path
                d="M9 20c-.264 0-.52-.104-.707-.293l-4.785-4.785c-.39-.39-.39-1.023 0-1.414s1.023-.39 1.414 0l3.946 3.945L18.075 4.41c.32-.45.94-.558 1.395-.24.45.318.56.942.24 1.394L9.817 19.577c-.17.24-.438.395-.732.42-.028.002-.057.003-.085.003z"
              ></path>
            </g>
          </svg>
        {/if}
        Everyone
      </div>
      <div class="reply-option" onclick={() => selectOption("following")}>
        {#if selectedOption === "following"}
          <svg viewBox="0 0 24 24" aria-hidden="true" class="reply-check">
            <g>
              <path
                d="M9 20c-.264 0-.52-.104-.707-.293l-4.785-4.785c-.39-.39-.39-1.023 0-1.414s1.023-.39 1.414 0l3.946 3.945L18.075 4.41c.32-.45.94-.558 1.395-.24.45.318.56.942.24 1.394L9.817 19.577c-.17.24-.438.395-.732.42-.028.002-.057.003-.085.003z"
              ></path>
            </g>
          </svg>
        {/if}
        Accounts you follow
      </div>
      <div class="reply-option" onclick={() => selectOption("verified")}>
        {#if selectedOption === "verified"}
          <svg viewBox="0 0 24 24" aria-hidden="true" class="reply-check">
            <g>
              <path
                d="M9 20c-.264 0-.52-.104-.707-.293l-4.785-4.785c-.39-.39-.39-1.023 0-1.414s1.023-.39 1.414 0l3.946 3.945L18.075 4.41c.32-.45.94-.558 1.395-.24.45.318.56.942.24 1.394L9.817 19.577c-.17.24-.438.395-.732.42-.028.002-.057.003-.085.003z"
              ></path>
            </g>
          </svg>
        {/if}
        Verified accounts
      </div>
    </div>
  {/if}
</div>

<style>
  .reply-options {
    margin-left: auto;
    position: relative;
  }

  .reply-button {
    background: none;
    border: 1px solid var(--light-gray-color);
    color: var(--text-color);
    padding: 6px 12px;
    border-radius: var(--rounded-border-radius);
    display: flex;
    align-items: center;
    gap: 4px;
    cursor: pointer;
    font-size: 14px;
  }

  .reply-button svg {
    width: 16px;
    height: 16px;
    fill: currentColor;
  }

  .dropdown-content {
    position: absolute;
    bottom: 100%;
    right: 0;
    margin-bottom: 10px;
    background-color: var(--bg-color);
    min-width: 200px;
    box-shadow: 0px 8px 16px 0px rgba(0, 0, 0, 0.2);
    border-radius: var(--rounded-border-radius);
    z-index: 10;
    border: 1px solid var(--light-gray-color);
  }

  .reply-option {
    padding: 12px 16px;
    cursor: pointer;
    position: relative;
    padding-left: 40px;
  }

  .reply-option:hover {
    background-color: var(--light-gray-muted-color);
  }

  .reply-check {
    position: absolute;
    left: 12px;
    top: 50%;
    transform: translateY(-50%);
    width: 18px;
    height: 18px;
    fill: var(--text-color);
  }
</style>

