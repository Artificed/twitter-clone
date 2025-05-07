<script lang="ts">
    import { toastStore } from "$lib/stores/toastStore";
    import userService from "$lib/api/services/user-service";

  const { email, onComplete } = $props<{
    email: string;
    onComplete: () => void;
  }>();

  let password = $state("");
  let confirmPassword = $state("");
  let isLoading = $state(false);

  function validate() {
    if (password.length < 8) {
      toastStore.show("Error", "Password must be at least 8 characters long.", "error");
      return false;
    }
    
    let passwordChecks = 0;
    if (/[A-Z]/.test(password)) passwordChecks++;
    if (/[a-z]/.test(password)) passwordChecks++;
    if (/[0-9]/.test(password)) passwordChecks++;
    if (/[^A-Za-z0-9]/.test(password)) passwordChecks++;

    if (passwordChecks < 4) {
      toastStore.show("Error", "Password must include uppercase, lowercase, number, and symbol.", "error");
      return false;
    }
    
    if (password !== confirmPassword) {
      toastStore.show("Error", "Passwords do not match.", "error");
      return false;
    }
    
    return true;
  }

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    
    if (!validate()) {
      return;
    }
    
    isLoading = true;
    
    try {
      const response = await userService.updatePassword({ email, new_password: password });
      
      if (response.statusCode === 200 && response.payload.success) {
        onComplete();
      } else if (response.statusCode === 400) {
        throw new Error("Password must not be the same as your old one!");
      } else {
        throw new Error("Failed to reset password.");
      }
    } catch (error: unknown) {
      if (error instanceof Error) {
        toastStore.show("Error", error.message, "error");
      } else {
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
  
  <div class="form-group">
    <label for="password">New Password</label>
    <input
      type="password"
      id="password"
      bind:value={password}
      required
      placeholder="Enter new password"
    />
    <p class="password-requirements">
      Password must be at least 8 characters with uppercase, lowercase, number, and symbol.
    </p>
  </div>
  
  <div class="form-group">
    <label for="confirmPassword">Confirm New Password</label>
    <input
      type="password"
      id="confirmPassword"
      bind:value={confirmPassword}
      required
      placeholder="Confirm new password"
    />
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