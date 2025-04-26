<script lang="ts">
  import { onMount } from "svelte";

  let name: string = "";
  let username: string = "";
  let email: string = "";
  let password: string = "";
  let confirmPassword: string = "";
  let gender: string = "";
  let dob: string = "";
  let securityQuestion: string = "";
  let securityAnswer: string = "";
  let newsletter: boolean = false;
  let profilePic: File | undefined;
  let banner: File | undefined;
  let profilePicName: string = "";
  let bannerName: string = "";
  let profilePicPreview: string = "";
  let bannerPreview: string = "";

  function handleFileChange(event: Event, type: "profilePic" | "banner"): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (type === "profilePic") {
      profilePic = file;
      profilePicName = file ? file.name : "";
      if (file) {
        profilePicPreview && URL.revokeObjectURL(profilePicPreview);
        profilePicPreview = URL.createObjectURL(file);
      } else {
        if (profilePicPreview) URL.revokeObjectURL(profilePicPreview);
        profilePicPreview = "";
      }
    } else if (type === "banner") {
      banner = file;
      bannerName = file ? file.name : "";
      if (file) {
        bannerPreview && URL.revokeObjectURL(bannerPreview);
        bannerPreview = URL.createObjectURL(file);
      } else {
        if (bannerPreview) URL.revokeObjectURL(bannerPreview);
        bannerPreview = "";
      }
    }
  }

  let errors: Record<string, string> = {};
  let submitting: boolean = false;

  const securityQuestions: string[] = [
    "What was the name of your first pet?",
    "What city were you born in?",
    "What is your favorite video game?",
    "What was the name of your first school?",
    "What was your childhood nickname?",
  ];

  function validateName(value: string): boolean {
    return /^[A-Za-z ]{5,}$/.test(value);
  }

  function validateEmail(value: string): boolean {
    return /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.com$/.test(value);
  }

  function validatePassword(value: string): boolean[] {
    return [
      value.length >= 8,
      /[A-Z]/.test(value),
      /[a-z]/.test(value),
      /[0-9]/.test(value),
      /[^A-Za-z0-9]/.test(value),
    ];
  }

  function getAge(dateString: string): number {
    if (!dateString) return 0;
    try {
      const birthDate = new Date(dateString);
      if (
        isNaN(birthDate.getTime()) ||
        birthDate.toISOString().slice(0, 10) !== dateString
      ) {
        return 0;
      }
      const today = new Date();
      if (birthDate > today) {
        return -1;
      }

      let age = today.getFullYear() - birthDate.getFullYear();
      const m = today.getMonth() - birthDate.getMonth();
      if (m < 0 || (m === 0 && today.getDate() < birthDate.getDate())) {
        age--;
      }
      return age;
    } catch (e) {
      console.error("Error parsing date:", e);
      return 0;
    }
  }

  async function checkUsernameUnique(value: string): Promise<boolean> {
    console.warn("Checking username uniqueness (mock):", value);
    await new Promise((resolve) => setTimeout(resolve, 500));
    return value.toLowerCase() !== "testuser";
  }

  async function checkEmailUnique(value: string): Promise<boolean> {
    console.warn("Checking email uniqueness (mock):", value);
    await new Promise((resolve) => setTimeout(resolve, 500));
    return value.toLowerCase() !== "test@example.com";
  }

  async function handleSubmit(event: Event): Promise<void> {
    event.preventDefault();
    errors = {};
    submitting = true;

    const newErrors: Record<string, string> = {};

    if (!name.trim()) {
      newErrors.name = "Name is required.";
    } else if (!validateName(name)) {
      newErrors.name =
        "Name must be at least 5 letters, letters and spaces only.";
    }

    if (!username.trim()) {
      newErrors.username = "Username is required.";
    } else {
      try {
        const isUnique = await checkUsernameUnique(username);
        if (!isUnique) {
          newErrors.username = "Username already taken.";
        }
      } catch (error) {
        console.error("Error checking username uniqueness:", error);
        newErrors.username =
          "Could not verify username uniqueness. Please try again.";
      }
    }

    if (!email.trim()) {
      newErrors.email = "Email is required.";
    } else if (!validateEmail(email)) {
      newErrors.email = "Invalid email format (must end in .com).";
    } else {
      try {
        const isUnique = await checkEmailUnique(email);
        if (!isUnique) {
          newErrors.email = "Email already registered.";
        }
      } catch (error) {
        console.error("Error checking email uniqueness:", error);
        newErrors.email =
          "Could not verify email uniqueness. Please try again.";
      }
    }

    const pwChecks = validatePassword(password);
    if (!password) {
      newErrors.password = "Password is required.";
    } else if (!pwChecks[0]) {
      newErrors.password = "Password must be at least 8 characters.";
    } else if (!pwChecks[1]) {
      newErrors.password = "Password must include an uppercase letter.";
    } else if (!pwChecks[2]) {
      newErrors.password = "Password must include a lowercase letter.";
    } else if (!pwChecks[3]) {
      newErrors.password = "Password must include a number.";
    } else if (!pwChecks[4]) {
      newErrors.password = "Password must include a symbol.";
    }

    if (!confirmPassword) {
      newErrors.confirmPassword = "Please confirm your password.";
    } else if (password !== confirmPassword) {
      newErrors.confirmPassword = "Passwords do not match.";
    }

    if (!gender) {
      newErrors.gender = "Please select a gender.";
    } else if (!["male", "female"].includes(gender)) {
      newErrors.gender = "Invalid gender selection.";
    }

    if (!dob) {
      newErrors.dob = "Date of Birth is required.";
    } else {
      const age = getAge(dob);
      if (age === -1) {
        newErrors.dob = "Date of Birth cannot be in the future.";
      } else if (age === 0 && dob) {
        newErrors.dob = "Invalid Date of Birth format or value.";
      } else if (age < 13) {
        newErrors.dob = "You must be at least 13 years old.";
      } else if (age > 120) {
        newErrors.dob = "Please enter a valid Date of Birth.";
      }
    }

    if (!securityQuestion) {
      newErrors.securityQuestion = "Please select a security question.";
    }
    if (!securityAnswer.trim()) {
      newErrors.securityAnswer = "Please provide an answer.";
    }

    if (!securityQuestion && !securityAnswer.trim()) {
      newErrors.securityQuestion = "Select a question and provide an answer.";
      delete newErrors.securityAnswer;
    } else if (securityQuestion && !securityAnswer.trim()) {
      newErrors.securityAnswer = "Please provide an answer.";
    } else if (!securityQuestion && securityAnswer.trim()) {
      newErrors.securityQuestion = "Please select a security question.";
    }

    errors = newErrors;

    if (Object.keys(newErrors).length === 0) {
      console.warn("Form is valid. Submitting data (mock)...");

      try {
        await new Promise((resolve) => setTimeout(resolve, 1500));
        alert("Form valid! Proceed to next step. (Mock submission successful)");
        console.warn("Mock submission complete.");
      } catch (submitError) {
        console.error("Submission Error:", submitError);
        errors = {
          ...errors,
          form: "An error occurred during submission. Please try again.",
        };
      }
    } else {
      console.warn("Form has errors:", errors);

      const firstErrorKey = Object.keys(newErrors)[0];
      const firstInvalidElement = document.querySelector(
        `[name="${firstErrorKey}"]`,
      ) as HTMLElement | null;
      firstInvalidElement?.focus();
    }

    submitting = false;
  }

  onMount(() => {
    // Clean up previews on destroy
    return () => {
      if (profilePicPreview) URL.revokeObjectURL(profilePicPreview);
      if (bannerPreview) URL.revokeObjectURL(bannerPreview);
    };
  });
</script>

<div class="register-page-outer">
  <div class="register-page-inner">
    <form class="register-form" on:submit={handleSubmit} novalidate>
      <h2 class="form-title">Register</h2>

      <div class="form-group">
        <label for="name-input">Name</label>
        <input
          id="name-input"
          name="name"
          type="text"
          bind:value={name}
          required
        />
        {#if errors.name}
          <span id="name-error" class="error-message">{errors.name}</span>
        {/if}
      </div>

      <div class="form-group">
        <label for="username-input">Username</label>
        <input
          id="username-input"
          name="username"
          type="text"
          bind:value={username}
          required
        />
        {#if errors.username}
          <span id="username-error" class="error-message">{errors.username}</span>
        {/if}
      </div>

      <div class="form-group full-width">
        <label for="email-input">Email</label>
        <input
          id="email-input"
          name="email"
          type="email"
          bind:value={email}
          required
        />
        {#if errors.email}
          <span id="email-error" class="error-message">{errors.email}</span>
        {/if}
      </div>

      <div class="form-group">
        <label for="password-input">Password</label>
        <input
          id="password-input"
          name="password"
          type="password"
          bind:value={password}
          required
        />
        {#if errors.password}
          <span id="password-error" class="error-message">{errors.password}</span>
        {/if}
      </div>

      <div class="form-group">
        <label for="confirmPassword-input">Confirm Password</label>
        <input
          id="confirmPassword-input"
          name="confirmPassword"
          type="password"
          bind:value={confirmPassword}
          required
        />
        {#if errors.confirmPassword}
          <span id="confirmPassword-error" class="error-message"
            >{errors.confirmPassword}</span
          >
        {/if}
      </div>

      <div class="form-group">
        <label for="gender-select">Gender</label>
        <select
          id="gender-select"
          name="gender"
          bind:value={gender}
          required
        >
          <option value="" disabled>Select gender</option>
          <option value="male">Male</option>
          <option value="female">Female</option>
        </select>
        {#if errors.gender}
          <span id="gender-error" class="error-message">{errors.gender}</span>
        {/if}
      </div>

      <div class="form-group">
        <label for="dob-input">Date of Birth</label>
        <input
          id="dob-input"
          name="dob"
          type="date"
          bind:value={dob}
          required
          max={new Date().toISOString().split("T")[0]}
          placeholder="dd/mm/yyyy"
        />
        {#if errors.dob}
          <span id="dob-error" class="error-message">{errors.dob}</span>
        {/if}
      </div>

      <div class="form-group">
        <label for="securityQuestion-select">Security Question</label>
        <select
          id="securityQuestion-select"
          name="securityQuestion"
          bind:value={securityQuestion}
          required
        >
          <option value="" disabled>Select a question</option>
          {#each securityQuestions as q (q)}
            <option value={q}>{q}</option>
          {/each}
        </select>
        {#if errors.securityQuestion}
          <span id="security-question-error" class="error-message"
            >{errors.securityQuestion}</span
          >
        {/if}
      </div>

      <div class="form-group">
        <label for="securityAnswer-input">Security Answer</label>
        <input
          id="securityAnswer-input"
          name="securityAnswer"
          type="text"
          placeholder="Your answer"
          bind:value={securityAnswer}
          required
        />
        {#if errors.securityAnswer}
          <span id="security-answer-error" class="error-message"
            >{errors.securityAnswer}</span
          >
        {/if}
      </div>

      <div class="form-group file-input-group full-width">
        <label for="profilePic-input">Profile Picture (Optional)</label>
        <div class="custom-file-field">
          <label class="custom-file-label">
            <input
              id="profilePic-input"
              name="profilePic"
              type="file"
              accept="image/*"
              on:change={(e) => handleFileChange(e, "profilePic")}
              tabindex="-1"
            />
            <span class="custom-file-btn">Choose File</span>
          </label>
          <span class="custom-file-name">{profilePicName || "No file chosen"}</span>
        </div>
        {#if profilePicPreview}
          <div class="image-preview">
            <img src={profilePicPreview} alt="Profile Picture Preview" />
          </div>
        {/if}
      </div>

      <div class="form-group file-input-group full-width">
        <label for="banner-input">Banner (Optional)</label>
        <div class="custom-file-field">
          <label class="custom-file-label">
            <input
              id="banner-input"
              name="banner"
              type="file"
              accept="image/*"
              on:change={(e) => handleFileChange(e, "banner")}
              tabindex="-1"
            />
            <span class="custom-file-btn">Choose File</span>
          </label>
          <span class="custom-file-name">{bannerName || "No file chosen"}</span>
        </div>
        {#if bannerPreview}
          <div class="image-preview">
            <img src={bannerPreview} alt="Banner Preview" />
          </div>
        {/if}
      </div>

      <div class="form-group checkbox-group full-width">
        <label>
          <input type="checkbox" bind:checked={newsletter} />
          Subscribe to newsletter
        </label>
      </div>

      {#if errors.form}
        <div role="alert" class="form-error-general full-width">
          {errors.form}
        </div>
      {/if}

      <div class="form-actions full-width">
        <button type="submit" disabled={submitting}>
          {#if submitting}Registering...{:else}Register{/if}
        </button>
        {#if !submitting}
          <a href="/" class="back-link">Back to Landing Page</a>
        {/if}
      </div>
    </form>
  </div>
</div>

<style>
  .register-page-outer {
    min-height: 100vh;
    width: 100vw;
    background: var(--primary-color);
    display: flex;
    justify-content: center;
    align-items: flex-start;
    overflow: auto;
  }

  .register-page-inner {
    width: 100%;
    max-width: 800px;
    margin: 2.5rem 0;
    display: flex;
    justify-content: center;
    align-items: flex-start;
    /* Add a min-height to help with vertical centering on tall screens */
    min-height: 80vh;
  }

  .register-form {
    width: 100%;
    max-width: 700px;
    padding: 1.75rem 2rem;
    border-radius: var(--rounded-border-radius);
    background: var(--primary-color);
    color: var(--text-color);
    box-shadow: 0 4px 12px var(--light-gray-muted-color);
    border: 1px solid var(--input-border-color);

    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1rem 1.5rem;
    transition:
      background-color var(--transition-speed),
      border-color var(--transition-speed);

    /* Make the form scrollable if content overflows */
    overflow-y: auto;
    max-height: 90vh;
  }

  .form-title,
  .full-width,
  .form-error-general,
  .form-actions {
    grid-column: 1 / -1;
  }

  .form-title {
    text-align: center;
    margin-bottom: 0.75rem;
    font-size: 1.5rem;
    font-weight: 600;
    color: var(--text-color);
  }

  .form-group {
    display: flex;
    flex-direction: column;
  }

  .register-form label {
    font-weight: 500;
    margin-bottom: 0.25rem;
    color: var(--text-color);
    display: block;
    font-size: 0.875rem;
  }

  .register-form input[type="text"],
  .register-form input[type="email"],
  .register-form input[type="password"],
  .register-form input[type="date"],
  .register-form select {
    border: 1px solid var(--input-border-color);
    border-radius: var(--rounded-border-radius);
    padding: 0.5rem 0.75rem;
    font-size: 0.95rem;
    background: var(--primary-color);
    color: var(--text-color);
    transition:
      border-color var(--fast-transition-speed),
      box-shadow var(--fast-transition-speed),
      background-color var(--transition-speed),
      color var(--transition-speed);
    width: 100%;
    line-height: 1.4;
    height: 2.5rem;
  }

  .register-form input::placeholder,
  .register-form select:invalid {
    color: var(--placeholder-color);
    opacity: 1;
  }

  .register-form input[type="date"] {
    position: relative;
  }
  .register-form input[type="date"]:invalid::-webkit-datetime-edit {
    color: var(--placeholder-color);
  }
  .register-form input[type="date"]::-webkit-calendar-picker-indicator {
    cursor: pointer;
    opacity: 0.6;
    transition: opacity var(--fast-transition-speed);
    padding-right: 0.25rem;
  }
  .register-form input[type="date"]::-webkit-calendar-picker-indicator:hover {
    opacity: 1;
  }

  .register-form input:focus,
  .register-form select:focus {
    outline: none;
    border-color: var(--focus-border-color);
    box-shadow: 0 0 0 2px var(--focus-border-color);
  }

  .register-form input[aria-invalid="true"],
  .register-form select[aria-invalid="true"] {
    border-color: var(--error-color);
  }
  .register-form input[aria-invalid="true"]:focus,
  .register-form select[aria-invalid="true"]:focus {
    border-color: var(--error-color);
    box-shadow: 0 0 0 2px var(--error-color);
  }

  .error-message {
    color: var(--error-color);
    font-size: 0.8em;
    display: block;
    min-height: 1.1em;
    margin-top: 0.2rem;
  }

  .form-error-general {
    color: var(--error-text-color);
    background-color: var(--error-bg-color);
    border: 1px solid var(--error-border-color);
    padding: 0.75rem 1.25rem;
    border-radius: var(--rounded-border-radius);
    margin-top: 0.5rem;
    font-size: 0.9em;
    text-align: center;
  }

  .file-input-group label {
    margin-bottom: 0.25rem;
  }

  .custom-file-field {
    display: flex;
    align-items: center;
    height: 2.5rem;
    width: 100%;
    background: var(--primary-color);
    border: 1px solid var(--input-border-color);
    border-radius: var(--rounded-border-radius);
    overflow: hidden;
    padding: 0;
  }
  .custom-file-label {
    position: relative;
    display: flex;
    align-items: center;
    height: 100%;
    margin: 0;
  }
  .custom-file-label input[type="file"] {
    position: absolute;
    left: 0;
    top: 0;
    opacity: 0;
    width: 100%;
    height: 100%;
    cursor: pointer;
    z-index: 2;
  }
  .custom-file-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
    padding: 0 1rem;
    background: var(--bg-color);
    color: var(--text-color);
    font-weight: 500;
    font-size: 0.95rem;
    border-right: 1px solid var(--input-border-color);
    cursor: pointer;
    z-index: 1;
    white-space: nowrap;
  }
  .custom-file-name {
    flex: 1;
    padding-left: 1rem;
    font-size: 0.95rem;
    color: var(--text-color);
    display: flex;
    align-items: center;
    height: 100%;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .checkbox-group {
    margin-top: 0;
    grid-column: 1 / -1;
    padding-top: 0.5rem;
  }
  .checkbox-group label {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-weight: normal;
    margin-bottom: 0;
    cursor: pointer;
    font-size: 0.95rem;
  }
  .checkbox-group input[type="checkbox"] {
    width: 1em;
    height: 1em;
    margin-top: 0;
    flex-shrink: 0;
    accent-color: var(--secondary-color);
    cursor: pointer;
    border: 1px solid var(--input-border-color);
    border-radius: 0.15rem;
  }

  .form-actions {
    margin-top: 1rem;
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 0.75rem;
  }

  .register-form button[type="submit"] {
    background: var(--secondary-color);
    color: var(--primary-color);
    border: none;
    border-radius: var(--rounded-border-radius);
    padding: 0.6rem 1.5rem;
    font-size: 1rem;
    font-weight: 600;
    cursor: pointer;
    transition:
      background-color var(--fast-transition-speed),
      opacity var(--fast-transition-speed);
    text-align: center;
    width: 100%;
    height: 2.75rem;
  }
  .register-form button[type="submit"]:hover:not(:disabled) {
    background-color: color-mix(
      in srgb,
      var(--secondary-color) 85%,
      var(--black-color)
    );
  }

  .register-form button:disabled {
    opacity: 0.65;
    cursor: not-allowed;
  }

  .form-actions .back-link {
    color: var(--text-muted-color);
    text-decoration: none;
    font-size: 0.9rem;
    transition: color var(--fast-transition-speed);
    text-align: center;
  }
  .form-actions .back-link:hover {
    text-decoration: underline;
    color: var(--text-color);
  }

  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }

  @media (max-width: 900px) {
    .register-page-inner {
      max-width: 100vw;
      margin: 1.5rem 0;
    }
    .register-form {
      max-width: 98vw;
      padding: 1.25rem 0.5rem;
    }
  }

  @media (max-width: 640px) {
    .register-form {
      grid-template-columns: 1fr;
      max-width: 98vw;
      padding: 1.1rem 0.25rem;
      gap: 0.75rem 0;
      max-height: 95vh;
    }
    .register-page-inner {
      margin: 0.5rem 0;
      min-height: unset;
    }
    .image-preview img {
      max-width: 90vw;
      max-height: 120px;
    }
  }

  .image-preview {
    margin-top: 0.5rem;
    display: flex;
    align-items: center;
    justify-content: flex-start;
    max-width: 100%;
    overflow-x: auto;
  }
  .image-preview img {
    max-width: 120px;
    max-height: 80px;
    border-radius: 0.5rem;
    border: 1px solid var(--input-border-color);
    object-fit: cover;
    background: var(--bg-color);
    display: block;
  }

  /* Prevent file input group from stretching too much */
  .file-input-group {
    min-width: 0;
    word-break: break-word;
  }
</style>
