<script lang="ts">
  import { get, writable } from "svelte/store";
  import Recaptcha from "../../../lib/components/features/Recaptcha.svelte";
  import authService from "../../../lib/api/services/auth-service";
  import type { LoginRequest } from "../../../lib/api/dtos/auth/request/login";

  let email = "";
  let password = "";
  let isLoading = false;
  let formError: string | null = null;
  let errors: Record<string, string> = {};
  const recaptchaToken = writable("");

  function validate() {
    const newErrors: Record<string, string> = {};
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    if (!email || !emailRegex.test(email)) {
      newErrors.email = "Please enter a valid email address.";
    }
    if (!password) {
      newErrors.password = "Password is required.";
    }
    errors = newErrors;
    return Object.keys(newErrors).length === 0;
  }

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    formError = null;
    if (!validate()) return;
    if (!get(recaptchaToken)) {
      formError = "Please complete the reCAPTCHA.";
      return;
    }
    isLoading = true;
    try {
      const request: LoginRequest = {
        email,
        password,
        recaptcha_token: get(recaptchaToken),
      };
      const resp = await authService.login(request);
      console.log(resp);

      if (resp.error != null) {
        throw new Error("Did not receive access/refresh tokens!");
      }

      localStorage.setItem("access_token", resp.payload.access_token);
      localStorage.setItem("refresh_token", resp.payload.refresh_token);

      window.location.href = "/home";
      alert(`Login successful! (stub) Token: ${resp?.payload?.access_token}`);
    } catch (err: unknown) {
      console.error("Authentication error:", err);
      if (err instanceof Error) {
        formError =
          err.message || "An unexpected error occurred during authentication.";
      } else {
        formError = "An unexpected error occurred during authentication.";
      }
    } finally {
      isLoading = false;
    }
  }

  function handleGoogleSignIn() {
    authService.initiateGoogleAuth();
  }
</script>

<div class="page register-page">
  <div class="register-container">
    <form on:submit={handleSubmit} novalidate>
      <h2>Login to Your Account</h2>

      <button
        type="button"
        class="google-signin-btn"
        on:click={handleGoogleSignIn}
        disabled={isLoading}
      >
        <svg
          width="18"
          height="18"
          xmlns="http://www.w3.org/2000/svg"
          viewBox="0 0 48 48"
        >
          <path
            fill="#EA4335"
            d="M24 9.5c3.54 0 6.71 1.22 9.21 3.6l6.85-6.85C35.9 2.38 30.47 0 24 0 14.62 0 6.51 5.38 2.56 13.22l7.98 6.19C12.43 13.72 17.74 9.5 24 9.5z"
          />
          <path
            fill="#4285F4"
            d="M46.98 24.55c0-1.57-.15-3.09-.38-4.55H24v9.02h12.94c-.58 2.96-2.26 5.48-4.78 7.18l7.73 6c4.51-4.18 7.09-10.36 7.09-17.65z"
          />
          <path
            fill="#FBBC05"
            d="M10.53 28.59c-.48-1.45-.76-2.99-.76-4.59s.27-3.14.76-4.59l-7.98-6.19C.92 16.46 0 20.12 0 24c0 3.88.92 7.54 2.56 10.78l7.97-6.19z"
          />
          <path
            fill="#34A853"
            d="M24 48c6.48 0 11.93-2.13 15.89-5.81l-7.73-6c-2.15 1.45-4.92 2.3-8.16 2.3-6.26 0-11.57-4.22-13.47-9.91l-7.98 6.19C6.51 42.62 14.62 48 24 48z"
          />
          <path fill="none" d="M0 0h48v48H0z" />
        </svg>
        <span class="sign-in-google">Sign in with Google</span>
      </button>
      <p class="or-divider"><span>OR</span></p>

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
        />
        {#if errors.email}
          <p class="error-message" id="email-error">{errors.email}</p>
        {/if}
      </div>

      <div class="form-group">
        <label for="password">Password</label>
        <input
          type="password"
          id="password"
          bind:value={password}
          required
          aria-invalid={!!errors.password}
          aria-describedby={errors.password ? "password-error" : undefined}
        />
        {#if errors.password}
          <p class="error-message" id="password-error">{errors.password}</p>
        {/if}
      </div>

      <div class="form-group recaptcha-placeholder">
        <Recaptcha
          siteKey="6LdbNScrAAAAAMV4uuM58GegvmuElzgCY4wSyZqB"
          theme="light"
          size="normal"
          tabindex={0}
          on:verify={(e) => recaptchaToken.set(e.detail.token)}
        />
      </div>

      <button type="submit" class="submit-btn" disabled={isLoading}>
        {#if isLoading}
          Logging in...
        {:else}
          Login
        {/if}
      </button>

      <div class="links">
        <a href="/">Back to Landing Page</a>
        <a href="/auth/forgot">Forgotten Account?</a>
      </div>
    </form>
  </div>
</div>

<style>
  .register-page {
    color: var(--text-color);
    font-family: sans-serif;
  }

  .register-container {
    background-color: var(--bg-color);
    border-radius: var(--rounded-border-radius);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    width: 100%;
    max-width: 500px;
    padding: 2rem;
    border: 1px solid var(--input-border-color);
    transition:
      background-color var(--transition-speed),
      border-color var(--transition-speed);
  }

  h2 {
    text-align: center;
    margin-bottom: 1.5rem;
    color: var(--secondary-color);
    transition: color var(--transition-speed);
  }

  .sign-in-google {
    margin-left: 8px;
  }

  .google-signin-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    padding: 0.75rem;
    margin-bottom: 1rem;
    background-color: #ffffff;
    color: rgba(0, 0, 0, 0.87);
    border: 1px solid #dadce0;
    border-radius: var(--rounded-border-radius);
    cursor: pointer;
    font-size: 1rem;
    font-weight: 500;
    transition:
      background-color 0.2s,
      box-shadow 0.2s;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
  }

  .google-signin-btn:hover {
    background-color: #f8f9fa;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.12);
  }

  .google-signin-btn:active {
    background-color: #f1f3f4;
  }

  .or-divider {
    text-align: center;
    margin: 1.5rem 0;
    color: var(--gray-color);
    position: relative;
    overflow: hidden;
  }

  .or-divider span {
    background-color: var(--bg-color);
    padding: 0 10px;
    position: relative;
    z-index: 1;
    transition: background-color var(--transition-speed);
  }

  .or-divider::before,
  .or-divider::after {
    content: "";
    position: absolute;
    top: 50%;
    width: 50%;
    height: 1px;
    background-color: var(--input-border-color);
    transition: background-color var(--transition-speed);
  }

  .or-divider::before {
    left: 0;
    margin-left: -10px;
  }

  .or-divider::after {
    right: 0;
    margin-right: -10px;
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

  .recaptcha-placeholder {
    min-height: 78px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: var(--rounded-border-radius);
    color: var(--gray-color);
    border: 1px solid var(--input-border-color);
    margin: 1.5rem 0;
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
