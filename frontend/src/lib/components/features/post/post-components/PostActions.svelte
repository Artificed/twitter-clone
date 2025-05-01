<script lang="ts">
  import { createEventDispatcher } from "svelte";

  const {
    remainingChars = 280,
    circlePercent = 0,
    disabled = false,
  } = $props();

  const dispatch = createEventDispatcher();

  function submitPost() {
    dispatch("submitPost");
  }
</script>

<div class="post-actions">
  <div
    class="char-counter"
    class:warning={remainingChars < 20}
    class:error={remainingChars < 0}
  >
    <svg viewBox="0 0 100 100">
      <circle
        cx="50"
        cy="50"
        r="45"
        fill="none"
        stroke-width="10"
        class="bg-circle"
      />
      <circle
        cx="50"
        cy="50"
        r="45"
        fill="none"
        stroke-width="10"
        stroke-dasharray="282.7"
        stroke-dashoffset={282.7 - (282.7 * circlePercent) / 100}
        class="progress-circle"
        class:warning={remainingChars < 20}
        class:error={remainingChars < 0}
      />
      {#if remainingChars <= 20}
        <text x="50" y="55" text-anchor="middle">
          {remainingChars}
        </text>
      {/if}
    </svg>
  </div>

  <button
    class="post-submit-button"
    {disabled}
    type="button"
    onclick={submitPost}
  >
    Post
  </button>
</div>

<style>
  .post-actions {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    margin-top: 16px;
  }

  .char-counter {
    width: 30px;
    height: 30px;
    margin-right: 12px;
  }

  .char-counter svg {
    width: 100%;
    height: 100%;
  }

  .bg-circle {
    stroke: var(--light-gray-muted-color);
  }

  .progress-circle {
    stroke: var(--primary-color);
    transform: rotate(-90deg);
    transform-origin: center;
    transition: stroke-dashoffset 0.3s ease;
  }

  .progress-circle.warning {
    stroke: orange;
  }

  .progress-circle.error {
    stroke: var(--error-color);
  }

  .char-counter text {
    font-size: 14px;
    fill: var(--text-color);
    font-family: var(--font-family);
  }

  .char-counter.warning text {
    fill: orange;
  }

  .char-counter.error text {
    fill: var(--error-color);
  }

  .post-submit-button {
    background-color: var(--primary-color);
    color: var(--secondary-color);
    border: none;
    border-radius: 9999px;
    padding: 8px 16px;
    font-weight: bold;
    cursor: pointer;
  }

  .post-submit-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
</style>

