<script lang="ts">
  import { toastStore } from "../../../../lib/stores/toastStore";
  import authService from "../../../../lib/api/services/auth-service";

  // Props using $props() rune
  const { email, onComplete } = $props<{
    email: string;
    onComplete: () => void;
  }>();

  // Local state using runes
  let password = $state("");
  let confirmPassword = $state("");
  let isLoading = $state(false);
  let errors = $state<Record<string, string>>({});
  let formError = $state<string | null>(null);

  // Password validation
  function validate() {
    const newErrors: Record<string, string> = {};
    
    // Password validation rules
    if (password.length < 8) {
      newErrors.password = "Password must be at least 8 characters long.";
    } else {
      let passwordChecks = 0;
      if (/[A-Z]/.test(password)) passwordChecks++;
      if (/[a-z]/.test(password)) passwordChecks++;
      if (/[0-9]/.test(password)) passwordChecks++;
      if (/[^A-Za-z0-9]/.test(password)) passwordChecks++;

      if (passwordChecks < 4) {
        newErrors.password = "Password must include uppercase, lowercase, number, and symbol.";
      }
    }
    
    // Confirm password matches
    if (password !== confirmPassword) {
      newErrors.confirmPassword = "Passwords do not match.";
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
      // In a real app, call API to reset password
      // For now, simulate with timeout
      await new Promise(resolve => setTimeout(resolve, 800));
      
      // Check if new password is different from old one
      // In a real implementation, authService would have a resetPassword method
      const isSameAsOld = false; // Simulated check
      
      if (isSameAsOld) {
        throw new Error("New password cannot be the same as your old password.");
      }
      
      // Password reset successful
      onComplete();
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

  function getPasswordStrength(password: string): { score: number; feedback: string } {
    if (!password) {
      return { score: 0, feedback: "No password entered" };
    }
    
    let score = 0;
    const feedback = [];
    
    if (password.length >= 8) {
      score += 1;
    } else {
      feedback.push("Password is too short");
    }
    
    if (/[A-Z]/.test(password)) score += 1;
    else feedback.push("Add uppercase letters");
    
    if (/[a-z]/.test(password)) score += 1;
    else feedback.push("Add lowercase letters");
    
    if (/[0-9]/.test(password)) score += 1;
    else feedback.push("Add numbers");
    
    if (/[^A-Za-z0-9]/.test(password)) score += 1;
    else feedback.push("Add symbols");
    
    return { 
      score, 
      feedback: feedback.length > 0 ? feedback.join(", ") : "Strong password" 
    };
  }

  $effect(() => {
    if (!password) return;
    const { score, feedback } = getPasswordStrength(password);
  });
</script>

<form onsubmit={handleSubmit} novalidate>
  <h2>Create New Password</h2>
  <p class="subtitle">
    Please create a strong password for your account.
  </p>
  
  {#if formError}
    <p class="error-message form-error">{formError}</p>
  {/if}
  
  <div class="form-group">
    <label for="password">New Password</label>
    <input
      type="password"
      id="password"
      bind:value={password}
      required
      aria-invalid={!!errors.password}
      aria-describedby={errors.password ? "password-error" : undefined}
      placeholder="Enter new password"
    />
    {#if errors.password}
      <p class="error-message" id="password-error">{errors.password}</p>
    {:else}
      <p class="password-requirements">
        Password must be at least 8 characters with uppercase, lowercase, number, and symbol.
      </p>
    {/if}
  </div>
  
  <div class="form-group">
    <label for="confirmPassword">Confirm New Password</label>
    <input
      type="password"
      id="confirmPassword"
      bind:value={confirmPassword}
      required
      aria-invalid={!!errors.confirmPassword}
      aria-describedby={errors.confirmPassword ? "confirmPassword-error" : undefined}
      placeholder="Confirm new password"
    />
    {#if errors.confirmPassword}
      <p class="error-message" id="confirmPassword-error">{errors.confirmPassword}</p>
    {/if}
  </div>
  
  <button type="submit" class="submit-btn" disabled={isLoading}>
    {#if isLoading}
      Resetting Password...
    {:else}
      Reset Password
    {/if}
  </button>
  
  <div class="links">
    <a href="/">Back to Landing Page</a>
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
  
  .password-requirements {
    font-size: 0.8rem;
    color: var(--gray-color);
    margin-top: 0.25rem;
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
    margin-top: 1rem;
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