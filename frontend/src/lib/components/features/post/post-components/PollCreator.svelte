<script lang="ts">
  import { createEventDispatcher } from "svelte";

  let { options = ["", ""], duration = "1d" } = $props();

  const dispatch = createEventDispatcher();

  function addOption() {
    if (options.length < 4) {
      options = [...options, ""];
      dispatchUpdate();
    }
  }

  function removeOption(index: number) {
    if (options.length > 2) {
      options = options.filter((_, i) => i !== index);
      dispatchUpdate();
    }
  }

  function handleOptionChange(index: number, value: string) {
    options[index] = value;
    dispatchUpdate();
  }

  function handleDurationChange(value: string) {
    duration = value;
    dispatchUpdate();
  }

  function dispatchUpdate() {
    dispatch("pollUpdate", { options, duration });
  }

  function removePoll() {
    dispatch("removePoll");
  }
</script>

<div class="poll-container">
  <div class="poll-header">
    <h4>Poll</h4>
    <button
      class="remove-poll"
      aria-label="remove-poll"
      type="button"
      onclick={removePoll}
    >
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <g>
          <path
            d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"
          ></path>
        </g>
      </svg>
    </button>
  </div>

  <div class="poll-options">
    {#each options as option, index (option)}
      <div class="poll-option">
        <input
          type="text"
          placeholder={`Option ${index + 1}`}
          value={option}
          oninput={(e) =>
            handleOptionChange(index, (e.target as HTMLInputElement).value)}
          maxlength="25"
        />
        {#if index > 1}
          <button
            class="remove-option"
            aria-label="remove-option"
            type="button"
            onclick={() => removeOption(index)}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g>
                <path
                  d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"
                ></path>
              </g>
            </svg>
          </button>
        {/if}
      </div>
    {/each}

    {#if options.length < 4}
      <button class="add-option" type="button" onclick={addOption}>
        + Add option
      </button>
    {/if}
  </div>

  <div class="poll-duration">
    <span>Poll length</span>
    <select
      value={duration}
      onchange={(e) =>
        handleDurationChange((e.target as HTMLSelectElement).value)}
    >
      <option value="1d">1 day</option>
      <option value="3d">3 days</option>
      <option value="7d">7 days</option>
      <option value="1m">1 month</option>
    </select>
  </div>
</div>

<style>
  .poll-container {
    margin-top: 16px;
    border: 1px solid var(--light-gray-color);
    border-radius: 16px;
    padding: 16px;
  }

  .poll-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
  }

  .poll-header h4 {
    margin: 0;
  }

  .remove-poll {
    background: none;
    border: none;
    color: var(--text-color);
    width: 32px;
    height: 32px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }

  .remove-poll svg {
    width: 16px;
    height: 16px;
    fill: currentColor;
  }

  .poll-options {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .poll-option {
    display: flex;
    align-items: center;
  }

  .poll-option input {
    flex-grow: 1;
    padding: 8px 12px;
    border: 1px solid var(--light-gray-color);
    border-radius: var(--rounded-border-radius);
    background-color: var(--bg-color);
    color: var(--text-color);
  }

  .remove-option {
    background: none;
    border: none;
    color: var(--text-color);
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }

  .remove-option svg {
    width: 16px;
    height: 16px;
    fill: currentColor;
  }

  .add-option {
    background: none;
    border: none;
    color: var(--text-color);
    padding: 8px 0;
    cursor: pointer;
    font-weight: bold;
    align-self: flex-start;
  }

  .poll-duration {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 16px;
    padding-top: 16px;
    border-top: 1px solid var(--light-gray-color);
  }

  .poll-duration select {
    background-color: var(--bg-color);
    color: var(--text-color);
    border: 1px solid var(--light-gray-color);
    padding: 8px 12px;
    border-radius: var(--rounded-border-radius);
  }
</style>

