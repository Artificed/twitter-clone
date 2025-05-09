<script lang="ts">
  import { get, writable } from "svelte/store";
  import type { SecurityQuestionData } from "../../../lib/api/dtos/auth/request/register";
  import authService from "../../../lib/api/services/auth-service";
  import Recaptcha from "../../../lib/components/features/Recaptcha.svelte";
  import { toastStore } from "../../../lib/stores/toastStore";
  import { onMount } from "svelte";

  onMount(async () => {
    const status = await authService.checkAuthStatus();
    if (status.isAuthenticated) {
      authService.redirectAuthenticated();
    }
  });

  let currentStep = $state(1);

  let name = $state("");
  let username = $state("");
  let email = $state("");
  let password = $state("");
  let confirmPassword = $state("");
  let gender = $state("");
  let profilePicture = $state<File | null>(null);
  let banner = $state<File | null>(null);
  let dob = $state("");
  let securityQuestions = $state<SecurityQuestionData[]>([
    { question: "", answer: "" },
  ]);
  let subscribeNewsletter = $state(false);
  let profilePicturePreview = $state<string | null>(null);
  let bannerPreview = $state<string | null>(null);

  let verificationCode = $state("");
  const recaptchaToken = writable("");

  let errors = $state<Record<string, string>>({});
  let securityQuestionsErrors = $state<
    Array<{ question?: string; answer?: string }>
  >([]);
  let formError = $state<string | null>(null);
  let isLoading = $state(false);
  let resendCooldown = $state(0);
  let resendTimerInterval: ReturnType<typeof setInterval> | null = null;

  const availableSecurityQuestions = [
    "What was the name of your first pet?",
    "What city were you born in?",
    "What is your favorite video game?",
    "What was the name of your first school?",
    "What was your childhood nickname?",
  ];

  function validateStep1() {
    const newErrors: Record<string, string> = {};
    const newSecurityQuestionsErrors: Array<{
      question?: string;
      answer?: string;
    }> = securityQuestions.map(() => ({}));

    const nameRegex = /^[a-zA-Z\s]+$/;
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

    if (name.length <= 4) {
      newErrors.name = "Name must be more than 4 characters.";
    } else if (!nameRegex.test(name)) {
      newErrors.name = "Name cannot contain symbols or numbers.";
    }

    if (username.length < 3) {
      newErrors.username = "Username must be at least 3 characters long.";
    }

    if (!emailRegex.test(email)) {
      newErrors.email =
        "Please enter a valid email address (e.g., name@domain.com).";
    }

    if (password.length < 8) {
      newErrors.password = "Password must be at least 8 characters long.";
    } else {
      let passwordChecks = 0;
      if (/[A-Z]/.test(password)) passwordChecks++;
      if (/[a-z]/.test(password)) passwordChecks++;
      if (/[0-9]/.test(password)) passwordChecks++;
      if (/[^A-Za-z0-9]/.test(password)) passwordChecks++;

      if (passwordChecks < 4) {
        newErrors.password =
          "Password must include uppercase, lowercase, number, and symbol.";
      }
    }

    if (password !== confirmPassword) {
      newErrors.confirmPassword = "Passwords do not match.";
    }

    if (!gender) {
      newErrors.gender = "Please select a gender.";
    }

    if (!dob) {
      newErrors.dob = "Date of Birth is required.";
    } else {
      const today = new Date();
      const birthDate = new Date(dob);
      let age = today.getFullYear() - birthDate.getFullYear();
      const monthDiff = today.getMonth() - birthDate.getMonth();
      if (
        monthDiff < 0 ||
        (monthDiff === 0 && today.getDate() < birthDate.getDate())
      ) {
        age--;
      }
      if (age < 13) {
        newErrors.dob = "You must be at least 13 years old to register.";
      }
    }

    if (securityQuestions.length === 0) {
      newErrors.securityQuestions =
        "At least one security question is required.";
    } else {
      securityQuestions.forEach((sq, index) => {
        if (!sq.question) {
          newSecurityQuestionsErrors[index].question =
            "Please select a security question.";
        }
        if (!sq.answer) {
          newSecurityQuestionsErrors[index].answer =
            "Please provide an answer.";
        }
      });
    }

    errors = newErrors;
    securityQuestionsErrors = newSecurityQuestionsErrors;

    return (
      Object.keys(newErrors).length === 0 &&
      !securityQuestionsErrors.some((err) => Object.keys(err).length > 0)
    );
  }

  function addSecurityQuestion() {
    securityQuestions = [...securityQuestions, { question: "", answer: "" }];
    securityQuestionsErrors = [...securityQuestionsErrors, {}];
  }

  function removeSecurityQuestion(index: number) {
    if (securityQuestions.length > 1) {
      securityQuestions = securityQuestions.filter((_, i) => i !== index);
      securityQuestionsErrors = securityQuestionsErrors.filter(
        (_, i) => i !== index,
      );
    }
  }

  function validateStep2() {
    const newErrors: Record<string, string> = {};
    if (
      !verificationCode ||
      verificationCode.length !== 6 ||
      !/^\d+$/.test(verificationCode)
    ) {
      newErrors.verificationCode =
        "Please enter a valid 6-digit verification code.";
    }
    errors = newErrors;
    return Object.keys(newErrors).length === 0;
  }

  async function handleStep1Submit(event: SubmitEvent) {
    event.preventDefault();
    formError = null;
    if (!validateStep1()) {
      toastStore.show(
        "Validation Error",
        "Please fix the errors in the form.",
        "error",
      );
      return;
    }
    if (!$recaptchaToken) {
      toastStore.show(
        "reCAPTCHA Required",
        "Please complete the reCAPTCHA.",
        "error",
      );
      return;
    }
    isLoading = true;
    try {
      const otpResp = await authService.getOtp(email, get(recaptchaToken));
      if (!otpResp.payload?.success) {
        throw new Error("Failed to send verification code. Please try again.");
      }
      startResendCooldown();
      currentStep = 2;
      errors = {};
    } catch (error: unknown) {
      if (error instanceof Error) {
        toastStore.show(
          "Error",
          error.message || "An unexpected error occurred. Please try again.",
          "error",
        );
      }
    } finally {
      isLoading = false;
    }
  }

  async function handleStep2Submit(event: SubmitEvent) {
    event.preventDefault();
    formError = null;
    if (!validateStep2()) {
      toastStore.show(
        "Validation Error",
        "Please enter a valid 6-digit verification code.",
        "error",
      );
      return;
    }

    if (!profilePicture) {
      toastStore.show(
        "Profile Picture Required",
        "Profile picture is required.",
        "error",
      );
      return;
    }

    if (!banner) {
      toastStore.show(
        "Banner Image Required",
        "Banner image is required.",
        "error",
      );
      return;
    }

    isLoading = true;
    try {
      const formData = new FormData();
      formData.append("name", name);
      formData.append("username", username);
      formData.append("email", email);
      formData.append("password", password);
      formData.append("confirm_password", confirmPassword);
      formData.append("gender", gender);
      formData.append("date_of_birth", dob);
      formData.append(
        "subscribed_to_newsletter",
        subscribeNewsletter.toString(),
      );
      formData.append("verification_code", verificationCode);
      formData.append(
        "security_question_data",
        JSON.stringify(securityQuestions),
      );
      formData.append("profile_image", profilePicture);
      formData.append("banner_image", banner);

      const response = await authService.register(formData);

      if (!response.payload) {
        throw new Error("Registration failed. Please try again.");
      }

      toastStore.show(
        "Registration Successful",
        "Redirecting to login...",
        "success",
      );
      window.location.href = "/login";
    } catch (error: unknown) {
      if (error instanceof Error) {
        if (error.message) {
          toastStore.show("Registration Error", error.message, "error");
        } else {
          toastStore.show(
            "Registration Error",
            error.message ||
              "Registration failed. Please check your information and try again.",
            "error",
          );
        }
      }
    } finally {
      isLoading = false;
    }
  }

  async function handleResendCode() {
    if (resendCooldown > 0) return;
    isLoading = true;
    formError = null;
    errors = {};

    try {
      await new Promise((resolve) => setTimeout(resolve, 1000));
      toastStore.show(
        "Verification Code Sent",
        "A new verification code has been sent to your email.",
        "success",
      );
      startResendCooldown();
    } catch (err: unknown) {
      if (err instanceof Error) {
        toastStore.show("Resend Code Error", err.message, "error");
      }
    } finally {
      isLoading = false;
    }
  }

  function handleGoogleSignIn() {
    try {
      authService.initiateGoogleAuth();
    } catch (error: unknown) {
      if (error instanceof Error) {
        toastStore.show("Google Sign-In Error", error.message, "error");
      }
      document.body.style.cursor = "default";
    }
  }

  function handleFileChange(event: Event, type: "profile" | "banner") {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files[0]) {
      const file = input.files[0];
      const reader = new FileReader();
      reader.onload = (e) => {
        if (type === "profile") {
          profilePicture = file;
          profilePicturePreview = e.target?.result as string;
        } else {
          banner = file;
          bannerPreview = e.target?.result as string;
        }
      };
      reader.readAsDataURL(file);
    } else {
      if (type === "profile") {
        profilePicture = null;
        profilePicturePreview = null;
      } else {
        banner = null;
        bannerPreview = null;
      }
    }
  }

  function startResendCooldown() {
    resendCooldown = 300;
    if (resendTimerInterval) clearInterval(resendTimerInterval);
    resendTimerInterval = setInterval(() => {
      resendCooldown--;
      if (resendCooldown <= 0) {
        clearInterval(resendTimerInterval!);
        resendTimerInterval = null;
      }
    }, 1000);
  }

  $effect(() => {
    return () => {
      if (resendTimerInterval) {
        clearInterval(resendTimerInterval);
      }
    };
  });

  function getAvailableQuestionsForIndex(currentIndex: number): string[] {
    const selectedQuestions = securityQuestions.map((sq) => sq.question);
    const currentQuestion = securityQuestions[currentIndex]?.question || "";

    return availableSecurityQuestions.filter(
      (question) =>
        question === currentQuestion || !selectedQuestions.includes(question),
    );
  }
</script>

<div class="page register-page">
  <div class="register-container">
    {#if currentStep === 1}
      <form onsubmit={handleStep1Submit} novalidate>
        <h2>Create Account (Step 1 of 2)</h2>

        <button
          type="button"
          class="google-signin-btn"
          onclick={handleGoogleSignIn}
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
          <span class="sign-up-google">Sign up with Google</span>
        </button>
        <p class="or-divider"><span>OR</span></p>

        {#if formError}
          <p class="error-message form-error">{formError}</p>
        {/if}

        <div class="form-row">
          <div class="form-group">
            <label for="name">Full Name</label>
            <input type="text" id="name" bind:value={name} required />
            {#if errors.name}
              <p class="error-message" id="name-error">{errors.name}</p>
            {/if}
          </div>

          <div class="form-group">
            <label for="username">Username</label>
            <input type="text" id="username" bind:value={username} required />
            {#if errors.username}
              <p class="error-message" id="username-error">{errors.username}</p>
            {/if}
          </div>
        </div>

        <div class="form-group">
          <label for="email">Email</label>
          <input type="email" id="email" bind:value={email} required />
          {#if errors.email}
            <p class="error-message" id="email-error">{errors.email}</p>
          {/if}
        </div>

        <div class="form-row">
          <div class="form-group">
            <label for="password">Password</label>
            <input
              type="password"
              id="password"
              bind:value={password}
              required
            />
            {#if errors.password}
              <p class="error-message" id="password-error">{errors.password}</p>
            {/if}
          </div>

          <div class="form-group">
            <label for="confirmPassword">Confirm Password</label>
            <input
              type="password"
              id="confirmPassword"
              bind:value={confirmPassword}
              required
            />
            {#if errors.confirmPassword}
              <p class="error-message" id="confirmPassword-error">
                {errors.confirmPassword}
              </p>
            {/if}
          </div>
        </div>

        <div class="form-row">
          <fieldset class="form-group">
            <legend>Gender</legend>
            <div class="radio-group">
              <label>
                <input
                  type="radio"
                  name="gender"
                  value="male"
                  bind:group={gender}
                  required
                /> Male
              </label>
              <label>
                <input
                  type="radio"
                  name="gender"
                  value="female"
                  bind:group={gender}
                  required
                /> Female
              </label>
            </div>
            {#if errors.gender}
              <p class="error-message">{errors.gender}</p>
            {/if}
          </fieldset>

          <div class="form-group">
            <label for="dob">Date of Birth</label>
            <input type="date" id="dob" bind:value={dob} required />
            {#if errors.dob}
              <p class="error-message" id="dob-error">{errors.dob}</p>
            {/if}
          </div>
        </div>

        <div class="form-row">
          <div class="form-group file-input-group">
            <label for="profilePicture">Profile Picture (Required)</label>
            <input
              type="file"
              id="profilePicture"
              accept="image/*"
              onchange={(e) => handleFileChange(e, "profile")}
              required
            />
            {#if profilePicturePreview}
              <img
                src={profilePicturePreview}
                alt="Profile Preview"
                class="image-preview"
              />
            {/if}
            {#if errors.profilePicture}
              <p class="error-message" id="profilePicture-error">
                {errors.profilePicture}
              </p>
            {/if}
          </div>

          <div class="form-group file-input-group">
            <label for="banner">Banner Image (Required)</label>
            <input
              type="file"
              id="banner"
              accept="image/*"
              onchange={(e) => handleFileChange(e, "banner")}
              required
            />
            {#if bannerPreview}
              <img
                src={bannerPreview}
                alt="Banner Preview"
                class="image-preview banner-preview"
              />
            {/if}
            {#if errors.banner}
              <p class="error-message" id="banner-error">{errors.banner}</p>
            {/if}
          </div>
        </div>

        <div class="security-questions-container">
          <div class="security-questions-header">
            <h3>Security Questions</h3>
            <span class="security-questions-hint"
              >Add at least one security question to help recover your account</span
            >
          </div>

          {#if errors.securityQuestions}
            <p class="error-message">{errors.securityQuestions}</p>
          {/if}

          {#each securityQuestions as sq, index (sq)}
            <div class="security-question-row">
              <div class="form-row">
                <div class="form-group">
                  <label for={`securityQuestion-${index}`}
                    >Question {index + 1}</label
                  >
                  <select
                    id={`securityQuestion-${index}`}
                    bind:value={sq.question}
                    required
                  >
                    <option value="" disabled>Select a question...</option>
                    {#each getAvailableQuestionsForIndex(index) as question, index (question)}
                      <option id={index.toString()} value={question}
                        >{question}</option
                      >
                    {/each}
                  </select>
                  {#if securityQuestionsErrors[index]?.question}
                    <p
                      class="error-message"
                      id={`securityQuestion-error-${index}`}
                    >
                      {securityQuestionsErrors[index].question}
                    </p>
                  {/if}
                </div>

                <div class="form-group">
                  <label for={`securityAnswer-${index}`}
                    >Answer {index + 1}</label
                  >
                  <input
                    type="text"
                    id={`securityAnswer-${index}`}
                    bind:value={sq.answer}
                    required
                  />
                  {#if securityQuestionsErrors[index]?.answer}
                    <p
                      class="error-message"
                      id={`securityAnswer-error-${index}`}
                    >
                      {securityQuestionsErrors[index].answer}
                    </p>
                  {/if}
                </div>
              </div>

              {#if securityQuestions.length > 1}
                <button
                  type="button"
                  class="remove-btn"
                  onclick={() => removeSecurityQuestion(index)}
                >
                  <span class="btn-icon">-</span>
                </button>
              {/if}
            </div>
          {/each}

          <button type="button" class="add-btn" onclick={addSecurityQuestion}>
            <span class="btn-icon">+</span>
            Add another security question
          </button>
        </div>

        <div class="form-group checkbox-group">
          <label>
            <input type="checkbox" bind:checked={subscribeNewsletter} />
            Subscribe to newsletter
          </label>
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
            Registering...
          {:else}
            Continue to Verification
          {/if}
        </button>

        <div class="links">
          <a href="/">Back to Landing Page</a>
          <span>Already have an account? <a href="/auth/login">Login</a></span>
        </div>
      </form>
    {:else if currentStep === 2}
      <form onsubmit={handleStep2Submit} novalidate>
        <h2>Verify Your Email (Step 2 of 2)</h2>
        <p>
          We've sent a verification code to <strong>{email}</strong>. Please
          enter it below. The code is valid for 5 minutes.
        </p>

        {#if formError}
          <p class="error-message form-error">{formError}</p>
        {/if}

        <div class="form-group">
          <label for="verificationCode">Verification Code</label>
          <input
            type="text"
            id="verificationCode"
            bind:value={verificationCode}
            required
            maxlength="6"
            inputmode="numeric"
            pattern="[0-9]*"
            autocomplete="one-time-code"
          />
          {#if errors.verificationCode}
            <p class="error-message" id="verificationCode-error">
              {errors.verificationCode}
            </p>
          {/if}
        </div>

        <button type="submit" class="submit-btn" disabled={isLoading}>
          {#if isLoading}
            Verifying...
          {:else}
            Verify Account
          {/if}
        </button>

        <div class="links">
          <button
            type="button"
            class="link-button"
            onclick={handleResendCode}
            disabled={resendCooldown > 0 || isLoading}
          >
            {#if resendCooldown > 0}
              Resend Code ({Math.floor(resendCooldown / 60)}:{String(
                resendCooldown % 60,
              ).padStart(2, "0")})
            {:else}
              Resend Code
            {/if}
          </button>
          <button
            type="button"
            class="link-button"
            onclick={() => {
              currentStep = 1;
              formError = null;
            }}
          >
            Back to Registration Details
          </button>
        </div>
      </form>
    {/if}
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
    max-width: 1000px;
    padding: 1.5rem 2rem;
    border: 1px solid var(--input-border-color);
    transition:
      background-color var(--transition-speed),
      border-color var(--transition-speed);
  }

  h2 {
    text-align: center;
    margin-bottom: 1rem;
    color: var(--secondary-color);
    transition: color var(--transition-speed);
  }

  .sign-up-google {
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
    margin: 1rem 0;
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
    margin-bottom: 0.85rem;
  }

  label {
    display: block;
    margin-bottom: 0.3rem;
    font-weight: 500;
    color: var(--secondary-color);
    transition: color var(--transition-speed);
    font-size: 0.9rem;
  }

  input[type="text"],
  input[type="email"],
  input[type="password"],
  input[type="date"],
  select {
    width: 100%;
    padding: 0.5rem 0.75rem;
    border: 1px solid var(--input-border-color);
    border-radius: var(--rounded-border-radius);
    background-color: var(--bg-color);
    color: var(--text-color);
    font-size: 0.9rem;
    box-sizing: border-box;
    transition:
      border-color var(--fast-transition-speed),
      background-color var(--transition-speed),
      color var(--transition-speed);
  }

  input:focus,
  select:focus {
    outline: none;
    border-color: var(--focus-border-color);
    box-shadow: 0 0 0 2px rgba(9, 9, 11, 0.1);
  }

  fieldset {
    border: none;
    padding: 0;
    margin: 0;
  }
  legend {
    padding: 0;
    margin-bottom: 0.5rem;
    font-weight: 500;
    color: var(--secondary-color);
    transition: color var(--transition-speed);
    width: 100%;
  }

  .radio-group label,
  .checkbox-group label {
    display: inline-flex;
    align-items: center;
    margin-right: 1rem;
    font-weight: normal;
    color: var(--text-color);
    cursor: pointer;
  }

  .radio-group input[type="radio"],
  .checkbox-group input[type="checkbox"] {
    margin-right: 0.5rem;
    accent-color: var(--secondary-color);
    width: 1em;
    height: 1em;
  }

  .file-input-group input[type="file"] {
    padding: 0.5rem;
    border: 1px dashed var(--input-border-color);
    background-color: var(--light-gray-muted-color);
  }
  .file-input-group input[type="file"]::file-selector-button {
    padding: 0.5rem 1rem;
    border: none;
    background-color: var(--secondary-color);
    color: var(--primary-color);
    border-radius: calc(var(--rounded-border-radius) / 2);
    cursor: pointer;
    margin-right: 1rem;
    transition: background-color var(--fast-transition-speed);
  }
  .file-input-group input[type="file"]::file-selector-button:hover {
    opacity: 0.9;
  }

  .image-preview {
    display: block;
    max-height: 100px;
    margin-top: 0.5rem;
    object-fit: cover;
    border-radius: var(--rounded-border-radius);
    border: 1px solid var(--input-border-color);
  }
  .banner-preview {
    max-width: 100%;
    max-height: 100px;
    border-radius: var(
      --rounded-border-radius
    );
  }

  .recaptcha-placeholder {
    min-height: 78px; 
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: var(--rounded-border-radius);
    color: var(--gray-color);
    margin-top: 1rem;
  }

  .submit-btn {
    width: 100%;
    padding: 0.7rem;
    background-color: var(--secondary-color);
    color: var(--primary-color);
    border: none;
    border-radius: var(--rounded-border-radius);
    font-size: 1rem;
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
    margin-top: 1rem;
    text-align: center;
    font-size: 0.9rem;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .links a,
  .links .link-button {
    color: var(--secondary-color);
    text-decoration: underline;
    background: none;
    border: none;
    padding: 0;
    font: inherit;
    cursor: pointer;
    transition: color var(--fast-transition-speed);
  }
  .links a:hover,
  .links .link-button:hover:not(:disabled) {
    opacity: 0.8;
  }
  .links .link-button:disabled {
    color: var(--gray-color);
    text-decoration: none;
    cursor: not-allowed;
  }
  .links span {
    color: var(--text-color);
  }

  #verificationCode {
    text-align: center;
    font-size: 1.5rem;
    letter-spacing: 0.5em;
  }

  .form-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1rem;
    margin-bottom: 0.85rem;
    align-items: start;
  }

  .form-row .form-group {
    min-width: 0;
  }

  form > .form-group {
    width: 100%;
  }

  .security-questions-container {
    margin-top: 1.5rem;
    border: 1px solid var(--input-border-color);
    border-radius: var(--rounded-border-radius);
    padding: 1rem;
    background-color: rgba(0, 0, 0, 0.02);
  }

  .security-questions-header {
    margin-bottom: 1rem;
  }

  .security-questions-header h3 {
    margin: 0 0 0.25rem 0;
    font-size: 1.1rem;
    color: var(--secondary-color);
  }

  .security-questions-hint {
    font-size: 0.85rem;
    color: var(--gray-color);
  }

  .security-question-row {
    position: relative;
    padding: 1rem;
    border: 1px solid var(--light-gray-color);
    border-radius: var(--rounded-border-radius);
    margin-bottom: 1rem;
    background-color: rgba(255, 255, 255, 0.5);
  }

  .add-btn,
  .remove-btn {
    border: none;
    cursor: pointer;
    display: flex;
    align-items: center;
    transition: opacity 0.2s;
    font-size: 0.9rem;
  }

  .add-btn {
    background-color: transparent;
    color: var(--secondary-color);
    padding: 0.5rem;
    margin-top: 0.5rem;
  }

  .remove-btn {
    position: absolute;
    top: 0.5rem;
    right: 0.5rem;
    background-color: var(--toast-error-bg-color);
    color: var(--toast-error-text-color);
    width: 24px;
    height: 24px;
    border-radius: 50%;
    justify-content: center;
  }

  .btn-icon {
    font-weight: bold;
    margin-right: 0.25rem;
  }

  .remove-btn .btn-icon {
    margin-right: 0;
  }

  .add-btn:hover,
  .remove-btn:hover {
    opacity: 0.8;
  }
@media (max-width: 768px) {
  .register-container {
    padding: 1.5rem 1rem;
    margin: 1rem;
    max-width: calc(100% - 2rem);
  }

  h2 {
    font-size: 1.5rem;
  }

  .form-row {
    grid-template-columns: 1fr;
    gap: 0; 
    margin-bottom: 0;
  }
  
  .form-row .form-group {
    margin-bottom: 0.85rem; 
  }
  .form-row .form-group:last-child {
    margin-bottom: 0;
  }
  .form-row {
    margin-bottom: 0.85rem;
  }

  .image-preview.banner-preview {
    max-height: 150px;
  }

  .security-questions-container {
    padding: 0.75rem;
  }

  .security-question-row {
    padding: 0.75rem;
  }
  
  .security-question-row .form-row {
     gap: 0.85rem;
  }

  .remove-btn {
    transform: scale(0.9); 
  }

  .links {
    font-size: 0.85rem;
  }

  #verificationCode {
    font-size: 1.2rem;
    letter-spacing: 0.3em;
  }

  .google-signin-btn {
    padding: 0.65rem;
    font-size: 0.9rem;
  }
  .google-signin-btn svg {
    width: 16px;
    height: 16px;
  }
}

@media (max-width: 480px) {
  .register-container {
    padding: 1rem 0.75rem;
    margin: 0.5rem;
    max-width: calc(100% - 1rem);
  }

  h2 {
    font-size: 1.3rem;
  }

  label,
  legend {
    font-size: 0.85rem;
  }

  input[type="text"],
  input[type="email"],
  input[type="password"],
  input[type="date"],
  select {
    font-size: 0.85rem;
    padding: 0.4rem 0.6rem;
  }
  
  .radio-group label,
  .checkbox-group label {
    font-size: 0.9rem;
  }

  .submit-btn {
    padding: 0.6rem;
    font-size: 0.9rem;
  }

  .error-message {
    font-size: 0.8rem;
  }

  .links {
    font-size: 0.8rem;
  }
  .links span {
    word-break: break-word; 
  }


  .security-questions-header h3 {
    font-size: 1rem;
  }
  .security-questions-hint {
    font-size: 0.8rem;
    word-break: break-word; 
  }

  .add-btn {
    font-size: 0.85rem;
    padding: 0.4rem;
  }
  
  .file-input-group input[type="file"]::file-selector-button {
    padding: 0.4rem 0.8rem;
    font-size: 0.85rem;
    margin-right: 0.5rem; 
  }
  .file-input-group input[type="file"] {
    font-size: 0.8rem;
  }

  .recaptcha-placeholder {
     margin-top: 0.5rem; 
     margin-bottom: 0.5rem; 
  }
}

@media (max-width: 360px) {
  .register-container {
    padding: 0.75rem 0.5rem;
    margin: 0.25rem;
    max-width: calc(100% - 0.5rem);
  }
  h2 {
    font-size: 1.2rem;
    margin-bottom: 0.75rem;
  }
  .submit-btn {
    font-size: 0.85rem;
    padding: 0.5rem;
  }
  .links {
    font-size: 0.75rem;
    gap: 0.25rem;
  }
  .file-input-group input[type="file"]::file-selector-button {
    padding: 0.3rem 0.6rem;
    font-size: 0.8rem;
  }
  .file-input-group input[type="file"] {
    font-size: 0.75rem; 
  }
  .or-divider {
    margin: 0.75rem 0;
  }
  .google-signin-btn {
    padding: 0.5rem;
    font-size: 0.85rem;
    margin-bottom: 0.75rem;
  }
  .google-signin-btn svg {
    width: 14px;
    height: 14px;
  }
}
</style>