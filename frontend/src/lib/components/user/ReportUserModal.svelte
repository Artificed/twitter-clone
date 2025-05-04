<script lang="ts">
  import Modal from '$lib/components/ui/Modal.svelte'; 

  type CloseFn = (e?: MouseEvent | CustomEvent<void>) => void;
  type SubmitFn = (reason: string) => Promise<void> | void;

  let { 
    username = "user", 
    close = (() => {}) as CloseFn, 
    submit = (async (_reason: string) => {}) as SubmitFn 
  } = $props<{ 
    username?: string;
    close: CloseFn;
    submit: SubmitFn;
  }>();

  let reason = $state('');
  let isSubmitting = $state(false);

  async function handleSubmit() {
    if (!reason.trim() || isSubmitting) return;
    isSubmitting = true;
    try {
      await submit(reason.trim());
    } catch (error) {
      console.error("Error submitting report:", error);
    } finally {
      isSubmitting = false;
    }
  }

</script>

<Modal show={true} on:close={close}>
  <div class="report-modal-content">
    <button class="modal-close-button" onclick={close}>&times;</button>
    <h2>Report @{username}</h2>
    <p>Please provide a reason for reporting this user:</p>
    <textarea
      bind:value={reason}
      placeholder="Enter reason here..."
      rows="4"
      disabled={isSubmitting}
    ></textarea>
    <div class="modal-actions">
      <button class="cancel-button" onclick={close} disabled={isSubmitting}>Cancel</button>
      <button class="submit-button" onclick={handleSubmit} disabled={!reason.trim() || isSubmitting}>
        {isSubmitting ? 'Submitting...' : 'Submit Report'}
      </button>
    </div>
  </div>
</Modal>

<style>
  .report-modal-content {
    width: 100%; 
    position: relative; 
  }

  .modal-close-button {
    position: absolute;
    top: -10px;
    right: -10px; 
    background: none;
    border: none;
    font-size: 1.8rem;
    color: var(--dark-gray-color);
    cursor: pointer;
    line-height: 1;
    padding: 0;
    z-index: 10; 
  }
  .modal-close-button:hover {
    color: var(--text-color);
  }

  h2 {
    margin-top: 0;
    margin-bottom: 16px;
    font-size: 1.4rem;
    font-weight: bold;
    color: var(--text-color);
  }

  p {
    margin-bottom: 12px;
    font-size: 1rem;
    color: var(--dark-gray-color);
  }

  textarea {
    width: 100%;
    padding: 10px;
    border: 1px solid var(--gray-color);
    border-radius: 4px;
    font-size: 1rem;
    margin-bottom: 16px;
    background-color: var(--input-bg-color, var(--bg-color));
    color: var(--text-color);
    resize: vertical;
    min-height: 80px;
    box-sizing: border-box; /* Include padding and border in the element's total width and height */
  }
  textarea:focus {
    outline: none;
    border-color: var(--primary-accent-color);
    box-shadow: 0 0 0 2px var(--primary-accent-focus-color, rgba(29, 161, 242, 0.2));
  }
  textarea:disabled {
      background-color: var(--disabled-bg-color, #eee);
      cursor: not-allowed;
  }

  .modal-actions {
    display: flex;
    justify-content: flex-end;
    gap: 12px;
    margin-top: 16px;
  }

  .modal-actions button {
    padding: 10px 20px;
    border-radius: 999px;
    font-weight: bold;
    cursor: pointer;
    transition: background-color 0.2s ease, opacity 0.2s ease;
    font-size: 1rem;
  }
  .modal-actions button:disabled {
      opacity: 0.6;
      cursor: not-allowed;
  }

  .cancel-button {
    background-color: transparent;
    color: var(--text-color);
    border: 1px solid var(--dark-gray-color);
  }
  .cancel-button:not(:disabled):hover {
    background-color: var(--hover-overlay-color);
  }

  .submit-button {
    background-color: var(--primary-accent-color);
    color: white;
    border: none;
  }
  .submit-button:not(:disabled):hover {
    opacity: 0.9;
  }
</style>
