<script lang="ts">
  import { onMount } from "svelte";
  import authService from "../../../lib/api/services/auth-service";
  import userService from "../../../lib/api/services/user-service";
  import { toastStore } from "../../../lib/stores/toastStore";
    import EmailVerificationStep from "$lib/components/forgot/EmailVerificationStep.svelte";
    import SecurityQuestionStep from "$lib/components/forgot/SecurityQuestionStep.svelte";
    import ResetPasswordStep from "$lib/components/forgot/ResetPasswordStep.svelte";

  // Current step in the forgot password flow
  let currentStep = $state(1);
  
  // Global state shared between steps
  let email = $state("");
  let userId = $state(""); // Added to store the actual User ID (UUID)
  let securityQuestion = $state("");
  let securityAnswer = $state("");
  let isLoading = $state(false);
  
  // Check if user is already authenticated
  onMount(async () => {
    const status = await authService.checkAuthStatus();
    if (status.isAuthenticated) {
      authService.redirectAuthenticated();
    }
  });

  async function handleEmailVerified(verifiedEmail: string, returnedUserId?: string) {
    email = verifiedEmail;
    if (!returnedUserId) {
      toastStore.show("Error", "User ID was not returned from email verification.", "error");
      isLoading = false;
      return;
    }
    userId = returnedUserId; // Store the UUID
    
    try {
      isLoading = true;
      const response = await userService.getSecurityQuestionByUserId({ user_id: userId }); 

      if (response.statusCode === 200 && response.payload.security_question) {
        securityQuestion = response.payload.security_question.question;
        currentStep = 2;
      } else {
        throw new Error(response.error || "Failed to retrieve security question.");
      }
    } catch (error: unknown) {
      toastStore.show("Error", "Failed to retrieve security question", "error");
    } finally {
      isLoading = false;
    }
  }

  function handleSecurityAnswerVerified(answer: string) {
    securityAnswer = answer;
    currentStep = 3;
  }

  function handlePasswordReset() {
    toastStore.show(
      "Success",
      "Your password has been reset successfully. You can now log in with your new password.",
      "success"
    );
    window.location.href = "/auth/login";
  }
</script>

<div class="page forgot-password-page">
  <div class="forgot-password-container">
    {#if isLoading && currentStep === 1} 
      <div class="loading-container">
        <p>Loading...</p> 
      </div>
    {:else if currentStep === 1}
      <EmailVerificationStep
        onVerified={handleEmailVerified}
      />
    {:else if currentStep === 2}
      <SecurityQuestionStep
        {email}
        {securityQuestion}
        onVerified={handleSecurityAnswerVerified}
      />
    {:else if currentStep === 3}
      <ResetPasswordStep
        {email}
        onComplete={handlePasswordReset}
      />
    {/if}
  </div>
</div>

<style>
  .forgot-password-page {
    color: var(--text-color);
    font-family: sans-serif;
  }

  .forgot-password-container {
    background-color: var(--primary-color);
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

  .loading-container {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: 200px; /* Adjust as needed */
  }
</style>