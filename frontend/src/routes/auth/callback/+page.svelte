<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import authService from "../../../lib/api/services/auth-service";
  import type { GoogleAuthResponse } from "../../../lib/api/dtos/auth/response/google-auth";

  let isLoading = true;
  let error: string | null = null;
  const userInfo: GoogleAuthResponse["user_info"] | null = null;
  let debugInfo: string | null = null;

  // Function to extract parameters from URL
  function getQueryParams() {
    try {
      const params = new URLSearchParams(window.location.search);
      const result = {
        code: params.get("code"),
        accessToken: params.get("access_token"),
        refreshToken: params.get("refresh_token"),
      };

      console.log("URL Parameters:", result);
      return result;
    } catch (err) {
      console.error("Error parsing URL parameters:", err);
      return { code: null, accessToken: null, refreshToken: null };
    }
  }

  // Save tokens to local storage
  function saveTokens(accessToken: string, refreshToken: string) {
    try {
      localStorage.setItem("access_token", accessToken);
      localStorage.setItem("refresh_token", refreshToken);
      console.log("Tokens saved to localStorage");
      return true;
    } catch (err) {
      console.error("Failed to save tokens:", err);
      return false;
    }
  }

  // The main handler for processing tokens
  async function handleAuthCallback() {
    try {
      isLoading = true;
      error = null;
      debugInfo = null;

      console.log("Auth callback handler started");

      // Get tokens from query parameters (direct redirect from backend)
      const { code, accessToken, refreshToken } = getQueryParams();

      // Debug information for troubleshooting
      debugInfo = `URL contains: ${accessToken ? "access_token ✓" : "access_token ✗"}, 
                  ${refreshToken ? "refresh_token ✓" : "refresh_token ✗"}, 
                  ${code ? "code ✓" : "code ✗"}`;

      // If backend already provided tokens (optimized flow)
      if (accessToken && refreshToken) {
        console.log("Received tokens directly from backend");
        if (saveTokens(accessToken, refreshToken)) {
          // Use svelte-routing navigate for client-side navigation
          setTimeout(() => {
            console.log("Redirecting to home page...");
            navigate("/", { replace: true });
          }, 500);
        } else {
          error =
            "Failed to save authentication tokens. Please try logging in directly.";
        }
      } else {
        // No tokens in URL
        error = "No authentication tokens found. Please try logging in again.";
        debugInfo = "URL parameters missing required authentication data.";
      }
    } catch (err: any) {
      console.error("Authentication error:", err);
      error =
        err.message || "An unexpected error occurred during authentication.";
      debugInfo = JSON.stringify(err);
    } finally {
      isLoading = false;
    }
  }

  onMount(() => {
    console.log("Auth callback component mounted");
    handleAuthCallback();
  });
</script>

<svelte:head>
  <title>Authentication Callback</title>
</svelte:head>

<div class="auth-callback-container">
  {#if isLoading}
    <div class="loading-spinner">
      <div class="spinner"></div>
      <p>Authenticating with Google...</p>
    </div>
  {:else if error}
    <div class="error-container">
      <div class="error-icon">!</div>
      <h2>Authentication Error</h2>
      <p>{error}</p>
      {#if debugInfo}
        <div class="debug-info">
          <p><strong>Debug Info:</strong></p>
          <pre>{debugInfo}</pre>
        </div>
      {/if}
      <a href="/auth/login" class="retry-button">Return to Login</a>
    </div>
  {:else}
    <div class="success-container">
      <div class="success-icon">✓</div>
      <h2>Authentication Successful</h2>
      <p>You are being redirected...</p>
    </div>
  {/if}
</div>

<style>
  .auth-callback-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 70vh;
    padding: 2rem;
    text-align: center;
    color: var(--text-color);
  }

  .loading-spinner,
  .error-container,
  .success-container {
    background-color: var(--bg-color);
    border-radius: var(--rounded-border-radius);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    padding: 2rem;
    width: 100%;
    max-width: 400px;
    margin: 0 auto;
    border: 1px solid var(--input-border-color);
  }

  .spinner {
    border: 4px solid rgba(0, 0, 0, 0.1);
    width: 36px;
    height: 36px;
    border-radius: 50%;
    border-left-color: var(--secondary-color);
    animation: spin 1s linear infinite;
    margin: 0 auto 1rem auto;
  }

  @keyframes spin {
    0% {
      transform: rotate(0deg);
    }
    100% {
      transform: rotate(360deg);
    }
  }

  .error-icon,
  .success-icon {
    width: 60px;
    height: 60px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    margin: 0 auto 1rem auto;
    font-size: 1.5rem;
    font-weight: bold;
  }

  .error-icon {
    background-color: var(--toast-error-bg-color);
    color: var(--toast-error-text-color);
    border: 2px solid var(--toast-error-border-color);
  }

  .success-icon {
    background-color: #e6f7e9;
    color: #2e7d32;
    border: 2px solid #a5d6a7;
  }

  h2 {
    margin: 1rem 0;
    color: var(--secondary-color);
  }

  p {
    margin-bottom: 1rem;
    color: var(--text-color);
  }

  .retry-button {
    display: inline-block;
    padding: 0.7rem 1.5rem;
    background-color: var(--secondary-color);
    color: var(--primary-color);
    border: none;
    border-radius: var(--rounded-border-radius);
    font-weight: 500;
    text-decoration: none;
    transition: opacity 0.2s ease;
  }

  .retry-button:hover {
    opacity: 0.9;
  }

  .debug-info {
    margin-top: 1rem;
    padding: 1rem;
    background-color: rgba(0, 0, 0, 0.05);
    border-radius: var(--rounded-border-radius);
    text-align: left;
    font-size: 0.8rem;
    max-height: 150px;
    overflow-y: auto;
  }

  .debug-info pre {
    white-space: pre-wrap;
    word-break: break-all;
    margin: 0;
  }
</style>

