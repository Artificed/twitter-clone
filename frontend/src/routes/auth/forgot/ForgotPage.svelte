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

  // Move to the security question step after email verification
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
      // Use the actual userId (UUID) to fetch the security question
      const response = await userService.getSecurityQuestionByUserId({ user_id: userId }); 

      if (response.statusCode === 200 && response.payload.security_question) {
        securityQuestion = response.payload.security_question.question;
        currentStep = 2;
      } else {
        throw new Error(response.error || "Failed to retrieve security question.");
      }
    } catch (error: unknown) {
      if (error instanceof Error) {
        toastStore.show("Error", error.message, "error");
      } else {
        toastStore.show("Error", "Failed to retrieve security question", "error");
      }
    } finally {
      isLoading = false;
    }
  }

  // Move to reset password step after security question verification
  function handleSecurityAnswerVerified(answer: string) {
    securityAnswer = answer;
    currentStep = 3;
  }

  // Handle password reset completion
  function handlePasswordReset() {
    toastStore.show(
      "Success",
      "Your password has been reset successfully. You can now log in with your new password.",
      "success"
    );
    // Redirect to login page after successful reset
    window.location.href = "/auth/login";
  }
</script>

<div class="page forgot-password-page">
  <div class="forgot-password-container">
    {#if isLoading && currentStep === 1} <!-- Show global loading for step 1 email verification and question fetch -->
      <div class="loading-container">
        <p>Loading...</p> <!-- Replace with a proper spinner if available -->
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