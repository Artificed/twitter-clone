<script lang="ts">
  import { toastStore } from "../../../../lib/stores/toastStore";
  import authService from "../../../../lib/api/services/auth-service";

  // Props using $props() rune
  const { email, securityQuestion, onVerified } = $props<{
    email: string;
    securityQuestion: string;
    onVerified: (answer: string) => void;
  }>();

  // Local state using runes
  let securityAnswer = $state("");
  let isLoading = $state(false);
  let errors = $state<Record<string, string>>({});
  let formError = $state<string | null>(null);

  // Validate input fields
  function validate() {
    const newErrors: Record<string, string> = {};
    
    if (!securityAnswer) {
      newErrors.securityAnswer = "Security answer is required.";
    }
    
    errors = newErrors;
    return Object.keys(newErrors).length === 0;
  }

  // Handle form submission
  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    formError = null;
    
    if (!validate()) {
      return;
    }
    
    isLoading = true;
    
    try {
      // In a real app, call API to verify security answer
      // For now, simulate with timeout
      await new Promise(resolve => setTimeout(resolve, 800));
      
      // Check if security answer is correct
      // In a real implementation, authService would have a verifySecurityAnswer method
      const isAnswerCorrect = true; // Simulated check
      
      if (!isAnswerCorrect) {
        throw new Error("Incorrect security answer. Please try again.");
      }
      
      // Notify parent component that security answer is verified
      onVerified(securityAnswer);
    } catch (error: unknown) {
      if (error instanceof Error) {
        formError = error.message;
        toastStore.show("Error", error.message, "error");
      } else {
        formError = "An unexpected error occurred";
        toastStore.show("Error", "An unexpected error occurred", "error");
      }
    } finally {
      isLoading = false;
    }
  }
</script>

<form onsubmit={handleSubmit} novalidate>
  <h2>Verify Your Identity</h2>
  <p class="subtitle">
    Please answer your security question to reset your password for 
    <strong>{email}</strong>
  </p>
  
  {#if formError}
    <p class="error-message form-error">{formError}</p>
  {/if}
  
  <div class="form-group">
    <label for="securityQuestion">Security Question</label>
    <div class="security-question-display">{securityQuestion}</div>
  </div>
  
  <div class="form-group">
    <label for="securityAnswer">Your Answer</label>
    <input
      type="text"
      id="securityAnswer"
      bind:value={securityAnswer}
      required
      aria-invalid={!!errors.securityAnswer}
      aria-describedby={errors.securityAnswer ? "securityAnswer-error" : undefined}
      placeholder="Enter your answer"
    />
    {#if errors.securityAnswer}
      <p class="error-message" id="securityAnswer-error">{errors.securityAnswer}</p>
    {/if}
  </div>
  
  <button type="submit" class="submit-btn" disabled={isLoading}>
    {#if isLoading}
      Verifying...
    {:else}
      Continue
    {/if}
  </button>
  
  <div class="links">
    <a href="/auth/login">Cancel and return to Login</a>
  </div>
</form>

<style>
  h2 {
    text-align: center;
    margin-bottom: 0.5rem;
    color: var(--secondary-color);
    transition: color var(--transition-speed);
  }
  
  .subtitle {
    text-align: center;
    margin-bottom: 1.5rem;
    color: var(--gray-color);
    font-size: 0.9rem;
  }

  .form-group {
    margin-bottom: 1.25rem;
  }

  label {
    display: block;
    margin-bottom: 0.5rem;
    font-weight: 500;
    color: var(--secondary-color);
    transition: color var(--transition-speed);
  }

  .security-question-display {
    width: 100%;
    padding: 0.75rem 1rem;
    border: 1px solid var(--input-border-color);
    border-radius: var(--rounded-border-radius);
    background-color: var(--light-gray-muted-color);
    color: var(--text-color);
    font-size: 1rem;
    box-sizing: border-box;
    margin-bottom: 0.5rem;
  }

  input {
    width: 100%;
    padding: 0.75rem 1rem;
    border: 1px solid var(--input-border-color);
    border-radius: var(--rounded-border-radius);
    background-color: var(--bg-color);
    color: var(--text-color);
    font-size: 1rem;
    box-sizing: border-box;
    transition:
      border-color var(--fast-transition-speed),
      background-color var(--transition-speed),
      color var(--transition-speed);
  }

  input:focus {
    outline: none;
    border-color: var(--focus-border-color);
    box-shadow: 0 0 0 2px rgba(9, 9, 11, 0.1);
  }

  input[aria-invalid="true"] {
    border-color: var(--error-color);
  }
  
  input[aria-invalid="true"]:focus {
    box-shadow: 0 0 0 2px rgba(239, 68, 68, 0.2);
  }

  .submit-btn {
    width: 100%;
    padding: 0.875rem;
    background-color: var(--secondary-color);
    color: var(--primary-color);
    border: none;
    border-radius: var(--rounded-border-radius);
    font-size: 1.125rem;
    font-weight: bold;
    cursor: pointer;
    transition:
      opacity var(--fast-transition-speed),
      background-color var(--transition-speed),
      color var(--transition-speed);
  }

  .submit-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .submit-btn:not(:disabled):hover {
    opacity: 0.9;
  }

  .error-message {
    color: var(--error-color);
    font-size: 0.875rem;
    margin-top: 0.25rem;
  }
  
  .form-error {
    text-align: center;
    margin-bottom: 1rem;
    padding: 0.75rem;
    background-color: var(--toast-error-bg-color);
    border: 1px solid var(--toast-error-border-color);
    color: var(--toast-error-text-color);
    border-radius: var(--rounded-border-radius);
  }

  .links {
    margin-top: 1.5rem;
    text-align: center;
    font-size: 0.95rem;
    display: flex;
    justify-content: space-between;
  }
</style>