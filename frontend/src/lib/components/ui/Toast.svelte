<script lang="ts">
  import { toastStore, type Toast } from "../../stores/toastStore";
  import { fly, fade } from "svelte/transition";

  let toasts: Toast[] = [];
  toastStore.subscribe((v) => (toasts = v));

  function getBg(type: string) {
    if (type === "success") return "var(--toast-success-bg-color)";
    if (type === "error") return "var(--toast-error-bg-color)";
    if (type === "info") return "var(--toast-info-bg-color)";
    return "var(--bg-color)";
  }
  function getBorder(type: string) {
    if (type === "success") return "var(--toast-success-border-color)";
    if (type === "error") return "var(--toast-error-border-color)";
    if (type === "info") return "var(--toast-info-border-color)";
    return "var(--input-border-color)";
  }
  function getColor(type: string) {
    if (type === "success") return "var(--toast-success-text-color)";
    if (type === "error") return "var(--toast-error-text-color)";
    if (type === "info") return "var(--toast-info-text-color)";
    return "var(--text-color)";
  }
</script>

<div class="toast-container">
  {#each toasts as toast (toast.id)}
    <div
      class="toast"
      style="background:{getBg(toast.type)};border-color:{getBorder(
        toast.type,
      )};color:{getColor(toast.type)};"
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
    border: 1.5px solid;
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
    font-size: 1rem;
    transition:
      background-color var(--transition-speed),
      color var(--transition-speed),
      border-color var(--transition-speed);
    word-break: break-word;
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

