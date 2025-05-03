<script lang="ts">
  import { createEventDispatcher } from "svelte";

  const dispatch = createEventDispatcher<{
    close: void;
  }>();

  export let show: boolean = false;

  function close() {
    dispatch("close");
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Escape" && show) {
      close();
    }
  }
</script>

<svelte:window on:keydown={handleKeydown} />

{#if show}
  <div class="modal-backdrop" role="dialog" aria-modal="true" tabindex="0">
    <section class="modal-content">
      <slot />
    </section>
  </div>
{/if}

<style>
  .modal-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 9999;
  }

  .modal-content {
    background-color: var(--bg-color, white);
    color: var(--text-color, black);
    padding: 2rem;
    border-radius: var(--rounded-border-radius, 8px);
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.2);
    position: relative;
    min-width: 300px;
    max-width: 80%;
    max-height: 100%;
    overflow-y: auto;
    z-index: 10000;
  }
</style>
