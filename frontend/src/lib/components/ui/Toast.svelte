<script lang="ts">
  import { toastStore, type Toast } from "../../stores/toastStore";
  import { fly, fade } from "svelte/transition";

  let toasts: Toast[] = [];
  toastStore.subscribe((v) => (toasts = v));
</script>

<div class="toast-container">
  {#each toasts as toast (toast.id)}
    <div
      class="toast"
      class:success={toast.type === "success"}
      class:error={toast.type === "error"}
      class:info={toast.type === "info"}
      in:fly={{ y: 24, duration: 200 }}
      out:fade={{ duration: 200 }}
      role="status"
      aria-live="polite"
    >
      <div class="toast-title">{toast.title}</div>
      {#if toast.body}
        <div class="toast-body">{toast.body}</div>
      {/if}
    </div>
  {/each}
</div>

<style>
  .toast-container {
    position: fixed;
    right: 1.5rem;
    bottom: 1.5rem;
    z-index: 9999;
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .toast {
    min-width: 220px;
    max-width: 350px;
    padding: 1rem 1.2rem;
    border-radius: var(--rounded-border-radius);
    border: 1.5px solid var(--input-border-color); /* Default border */
    background-color: var(--bg-color); /* Default background */
    color: var(--text-color); /* Default text color */
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
    font-size: 1rem;
    transition:
      background-color var(--transition-speed),
      color var(--transition-speed),
      border-color var(--transition-speed);
    word-break: break-word;
  }

  .toast.success {
    background-color: var(--toast-success-bg-color);
    border-color: var(--toast-success-border-color);
    color: var(--toast-success-text-color);
  }

  .toast.error {
    background-color: var(--toast-error-bg-color);
    border-color: var(--toast-error-border-color);
    color: var(--toast-error-text-color);
  }

  .toast.info {
    background-color: var(--toast-info-bg-color);
    border-color: var(--toast-info-border-color);
    color: var(--toast-info-text-color);
  }

  .toast-title {
    font-weight: 600;
    margin-bottom: 0.25em;
  }

  .toast-body {
    font-size: 0.85rem;
    font-weight: 400;
    opacity: 0.95;
  }
</style>
