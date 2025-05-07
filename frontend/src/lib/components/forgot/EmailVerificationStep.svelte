<script lang="ts">
    import { toastStore } from "$lib/stores/toastStore";

  const { onVerified } = $props<{
    onVerified: (email: string) => void;
  }>();

  let email = $state("");
  let isLoading = $state(false);
  let errors = $state<Record<string, string>>({});
  let formError = $state<string | null>(null);
  
  function validate() {
    const newErrors: Record<string, string> = {};
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    
    if (!email || !emailRegex.test(email)) {
      newErrors.email = "Please enter a valid email address.";
    }
    
    errors = newErrors;
    return Object.keys(newErrors).length === 0;
  }

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    formError = null;
    
    if (!validate()) {
      return;
    }
    
    isLoading = true;
    
    try {
      // In a real app, this would call an API to verify the email exists and is not banned
      // For now, we'll simulate a request with a timeout
      await new Promise(resolve => setTimeout(resolve, 800));
      
      const emailExists = true; 
      const isBanned = false; // Simulated check
      
      if (!emailExists) {
        throw new Error("No account associated with this email address");
      }
      
      if (isBanned) {
        throw new Error("This account has been banned. Please contact support.");
      }
      
      
      // Notify parent component that email is verified
      onVerified(email);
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
  <h2>Reset Your Password</h2>
  <p class="subtitle">Enter your email address to start the password reset process</p>
  
  {#if formError}
    <p class="error-message form-error">{formError}</p>
  {/if}
  
  <div class="form-group">
    <label for="email">Email</label>
    <input
      type="email"
      id="email"
      bind:value={email}
      required
      aria-invalid={!!errors.email}
      aria-describedby={errors.email ? "email-error" : undefined}
      placeholder="Enter your email address"
    />
    {#if errors.email}
      <p class="error-message" id="email-error">{errors.email}</p>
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
    <a href="/">Back to Landing Page</a>
    <a href="/auth/login">Remember your password? Login</a>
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

  .links a {
    color: var(--secondary-color);
    text-decoration: underline;
    transition: opacity var(--fast-transition-speed);
  }

  .links a:hover {
    opacity: 0.8;
  }
</style>