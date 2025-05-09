<script lang="ts">
  import type { GetUserProfileResponse } from "$lib/api/dtos/user/response/profile";
  import userService from "$lib/api/services/user-service";
  import type { UpdateUserRequest } from "$lib/api/dtos/user/request/update";
  import { toastStore } from "$lib/stores/toastStore";

  function formatDate(date: Date | null | undefined): string {
    if (!date) return "";
    const d = date instanceof Date ? date : new Date(date);
    const year = d.getFullYear();
    const month = (d.getMonth() + 1).toString().padStart(2, '0');
    const day = d.getDate().toString().padStart(2, '0');
    return `${year}-${month}-${day}`;
  }

  const { userProfile, close }: { userProfile: GetUserProfileResponse, close: () => void } = $props();

  let name = $state(userProfile.name);
  let username = $state(userProfile.username);
  let email = $state(userProfile.email ?? ""); 
  let password = $state("");
  let confirmPassword = $state("");
  let gender = $state(userProfile.gender ?? ""); 
  let profilePicture = $state<File | null>(null);
  let banner = $state<File | null>(null);
  let dob = $state(formatDate(new Date(userProfile.date_of_birth)));

  let profilePicturePreview = $state<string | null>(userProfile.profile_image_url);
  let bannerPreview = $state<string | null>(userProfile.banner_image_url);

  let errors = $state<Record<string, string>>({});
  let formError = $state<string | null>(null);
  let isLoading = $state(false);

  function validateForm() {
    const newErrors: Record<string, string> = {};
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
      newErrors.email = "Please enter a valid email address.";
    }

    if (password) {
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
      if (password !== confirmPassword) {
        newErrors.confirmPassword = "New passwords do not match.";
      }
    } else if (confirmPassword) {
        newErrors.confirmPassword = "Please enter the new password first.";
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
      if (monthDiff < 0 || (monthDiff === 0 && today.getDate() < birthDate.getDate())) {
        age--;
      }
      if (age < 13) {
        newErrors.dob = "You must be at least 13 years old.";
      }
    }

    errors = newErrors;
    return Object.keys(newErrors).length === 0;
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
       if (type === 'profile' && !profilePicture) {
           profilePicturePreview = userProfile.profile_image_url;
       }
       if (type === 'banner' && !banner) {
           bannerPreview = userProfile.banner_image_url;
       }
    }
  }

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    formError = null;
    if (!validateForm()) {
      toastStore.show("Validation Error", "Please fix the errors in the form.", "error");
      return;
    }

    isLoading = true;
    try {
      const updateData: UpdateUserRequest = {
        name: name !== userProfile.name ? name : undefined,
        username: username !== userProfile.username ? username : undefined,
        email: email !== userProfile.email ? email : undefined,
        password: password ? password : undefined, 
        gender: gender !== userProfile.gender ? (gender as "male" | "female") : "male",
        date_of_birth: dob !== formatDate(new Date(userProfile.date_of_birth)) ? dob : undefined,
        profile_image: profilePicture, 
        banner_image: banner, 
      };

      Object.keys(updateData).forEach(key => {
        if (updateData[key as keyof UpdateUserRequest] === undefined) {
          delete updateData[key as keyof UpdateUserRequest];
        }
      });

      if (Object.keys(updateData).length === 0 && !profilePicture && !banner) {
          toastStore.show("No Changes", "No changes were detected to update.", "info");
          isLoading = false;
          return;
      }

      const response = await userService.updateUser(updateData);

      if (response.statusCode >= 200 && response.statusCode < 300 && response.payload) {
        toastStore.show("Success", "Profile updated successfully!", "success");
      } else {
        formError = response.error || "Failed to update profile.";
        toastStore.show("Error", formError, "error");
      }
    } catch (e: unknown) {
      formError = e instanceof Error ? e.message : "An unexpected error occurred.";
      toastStore.show("Update Error", formError, "error");
    } finally {
      isLoading = false;
    }
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      close();
    }
  }
</script>

<svelte:window on:keydown={handleKeydown}/>
<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="modal-overlay" onclick={close}>
  <div class="modal-content edit-profile-modal" onclick={(e) => {e.stopPropagation()}}>
    <button class="modal-close-button" onclick={close}>&times;</button>
    <h2>Edit Profile</h2>

    <form onsubmit={handleSubmit} novalidate>
      {#if formError}
        <p class="error-message form-error">{formError}</p>
      {/if}

      <div class="form-row">
        <div class="form-group">
          <label for="edit-name">Full Name</label>
          <input type="text" id="edit-name" bind:value={name} required />
          {#if errors.name}
            <p class="error-message">{errors.name}</p>
          {/if}
        </div>
        <div class="form-group">
          <label for="edit-username">Username</label>
          <input type="text" id="edit-username" bind:value={username} required />
          {#if errors.username}
            <p class="error-message">{errors.username}</p>
          {/if}
        </div>
      </div>

      <div class="form-group">
        <label for="edit-email">Email</label>
        <input type="email" id="edit-email" bind:value={email} required />
        {#if errors.email}
          <p class="error-message">{errors.email}</p>
        {/if}
      </div>

      <div class="form-row">
        <div class="form-group">
          <label for="edit-password">New Password (Optional)</label>
          <input type="password" id="edit-password" bind:value={password} />
          {#if errors.password}
            <p class="error-message">{errors.password}</p>
          {/if}
        </div>
        <div class="form-group">
          <label for="edit-confirmPassword">Confirm New Password</label>
          <input type="password" id="edit-confirmPassword" bind:value={confirmPassword} />
          {#if errors.confirmPassword}
            <p class="error-message">{errors.confirmPassword}</p>
          {/if}
        </div>
      </div>

      <div class="form-row">
        <fieldset class="form-group">
          <legend>Gender</legend>
          <div class="radio-group">
            <label>
              <input type="radio" name="edit-gender" value="male" bind:group={gender} required /> Male
            </label>
            <label>
              <input type="radio" name="edit-gender" value="female" bind:group={gender} required /> Female
            </label>
          </div>
          {#if errors.gender}
            <p class="error-message">{errors.gender}</p>
          {/if}
        </fieldset>
        <div class="form-group">
          <label for="edit-dob">Date of Birth</label>
          <input type="date" id="edit-dob" bind:value={dob} required />
          {#if errors.dob}
            <p class="error-message">{errors.dob}</p>
          {/if}
        </div>
      </div>

      <div class="form-row">
        <div class="form-group file-input-group">
          <label for="edit-profilePicture">Profile Picture</label>
          <input type="file" id="edit-profilePicture" accept="image/*" onchange={(e) => handleFileChange(e, 'profile')} />
          {#if profilePicturePreview}
            <img src={profilePicturePreview} alt="Profile Preview" class="image-preview" />
          {/if}
          {#if errors.profilePicture}
            <p class="error-message">{errors.profilePicture}</p>
          {/if}
        </div>
        <div class="form-group file-input-group">
          <label for="edit-banner">Banner Image</label>
          <input type="file" id="edit-banner" accept="image/*" onchange={(e) => handleFileChange(e, 'banner')} />
          {#if bannerPreview}
            <img src={bannerPreview} alt="Banner Preview" class="image-preview banner-preview" />
          {/if}
          {#if errors.banner}
            <p class="error-message">{errors.banner}</p>
          {/if}
        </div>
      </div>

      <button type="submit" class="submit-btn" disabled={isLoading}>
        {#if isLoading} Saving... {:else} Save Changes {/if}
      </button>
    </form>
  </div>
</div>

<style>
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background-color: rgba(0, 0, 0, 0.7);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 999;
  }

  .modal-content {
    background-color: var(--bg-color, white);
    color: var(--text-color, black);
    padding: 20px 30px;
    border-radius: var(--rounded-border-radius);
    position: relative;
    max-width: 700px;
    width: 90%;
    max-height: 90vh;
    overflow-y: auto;
    box-shadow: 0 5px 15px rgba(0,0,0,0.3);
    border: 1px solid var(--input-border-color);
    z-index: 1000;
  }

  .modal-close-button {
    position: absolute;
    top: 10px;
    right: 15px;
    background: none;
    border: none;
    font-size: 1.8rem;
    color: var(--dark-gray-color);
    cursor: pointer;
    line-height: 1;
    padding: 0 5px;
  }
  .modal-close-button:hover {
    color: var(--text-color);
  }

  h2 {
    text-align: center;
    margin-bottom: 1.5rem;
    color: var(--secondary-color);
    font-weight: 600;
  }

  .form-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1rem;
    margin-bottom: 1rem;
    align-items: start;
  }

  .form-group {
    margin-bottom: 0.5rem;
  }

  label {
    display: block;
    margin-bottom: 0.5rem;
    font-weight: 500;
    color: var(--text-color);
    font-size: 0.875rem;
    opacity: 0.9;
  }

  input[type="text"],
  input[type="email"],
  input[type="password"],
  input[type="date"] {
    display: flex;
    height: 2.5rem;
    width: 100%;
    border-radius: var(--rounded-border-radius);
    border: 1px solid var(--input-border-color);
    background-color: var(--bg-color);
    padding: 0.5rem 0.75rem;
    font-size: 0.875rem;
    color: var(--text-color);
    box-sizing: border-box;
    transition: border-color var(--fast-transition-speed), box-shadow var(--fast-transition-speed);
  }

  input::placeholder {
    color: var(--gray-color);
    opacity: 0.7;
  }

  input:focus {
    outline: none;
    border-color: var(--secondary-color);
    box-shadow: 0 0 0 2px rgba(var(--secondary-color-rgb), 0.4);
  }

  input:disabled {
      cursor: not-allowed;
      opacity: 0.5;
  }

  fieldset {
    border: none; padding: 0; margin: 0;
  }
  legend {
    padding: 0; margin-bottom: 0.5rem; font-weight: 500; color: var(--text-color); opacity: 0.9; width: 100%; font-size: 0.875rem;
  }

  .radio-group {
    display: flex;
    gap: 1rem;
    margin-top: 0.2rem;
    align-items: center;
    height: 2.5rem;
  }
  .radio-group label {
    display: inline-flex; align-items: center; font-weight: normal; color: var(--text-color); cursor: pointer; margin-bottom: 0; font-size: 0.875rem;
  }
  .radio-group input[type="radio"] {
    appearance: none;
    -webkit-appearance: none;
    background-color: var(--bg-color);
    border: 1px solid var(--input-border-color);
    border-radius: 50%;
    width: 1rem;
    height: 1rem;
    margin-right: 0.5rem;
    position: relative;
    cursor: pointer;
    transition: border-color var(--fast-transition-speed), box-shadow var(--fast-transition-speed);
  }
   .radio-group input[type="radio"]:focus {
       outline: none;
       border-color: var(--secondary-color);
       box-shadow: 0 0 0 2px rgba(var(--secondary-color-rgb), 0.4);
   }
  .radio-group input[type="radio"]:checked {
      border-color: var(--secondary-color);
  }
  .radio-group input[type="radio"]:checked::before {
      content: '';
      display: block;
      width: 0.5rem;
      height: 0.5rem;
      border-radius: 50%;
      background-color: var(--secondary-color);
      position: absolute;
      top: 50%;
      left: 50%;
      transform: translate(-50%, -50%);
  }

  .file-input-group input[type="file"] {
    display: flex;
    align-items: center;
    height: 2.5rem;
    width: 100%;
    border-radius: var(--rounded-border-radius);
    border: 1px solid var(--input-border-color);
    background-color: var(--bg-color);
    font-size: 0.875rem;
    color: var(--text-color);
    box-sizing: border-box;
    padding: 0;
    transition: border-color var(--fast-transition-speed), box-shadow var(--fast-transition-speed);
  }
  .file-input-group input[type="file"]:focus-within {
      outline: none;
      border-color: var(--secondary-color);
      box-shadow: 0 0 0 2px rgba(var(--secondary-color-rgb), 0.4);
  }

  .file-input-group input[type="file"]::file-selector-button {
    height: 2.5rem;
    line-height: 2.5rem;
    padding: 0 1rem;
    margin-right: 0.75rem;
    border: none;
    border-right: 1px solid var(--input-border-color);
    background-color: var(--light-gray-color);
    color: var(--text-color);
    border-radius: var(--rounded-border-radius) 0 0 var(--rounded-border-radius);
    cursor: pointer;
    font-size: 0.875rem;
    font-weight: 500;
    transition: background-color var(--fast-transition-speed);
  }
  .file-input-group input[type="file"]::file-selector-button:hover {
    background-color: var(--gray-color);
    opacity: 0.8;
  }

  .image-preview {
    display: block;
    max-height: 60px;
    margin-top: 0.75rem;
    object-fit: cover;
    border-radius: calc(var(--rounded-border-radius) / 2);
    border: 1px solid var(--input-border-color);
  }
  .banner-preview {
    max-width: 100%; max-height: 60px;
  }

  .submit-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    white-space: nowrap;
    border-radius: var(--rounded-border-radius);
    font-size: 0.875rem;
    font-weight: 500;
    width: 100%;
    height: 2.5rem;
    padding: 0.5rem 1rem;
    background-color: var(--secondary-color);
    color: var(--primary-color);
    border: none;
    cursor: pointer;
    transition: opacity var(--fast-transition-speed);
    margin-top: 1.5rem;
  }
  .submit-btn:focus {
      outline: none;
      box-shadow: 0 0 0 2px rgba(var(--secondary-color-rgb), 0.4);
  }
  .submit-btn:disabled {
    opacity: 0.5; cursor: not-allowed;
  }
  .submit-btn:not(:disabled):hover {
    opacity: 0.9;
  }

  .error-message {
    color: var(--error-color); font-size: 0.8rem; margin-top: 0.25rem;
  }
  .form-error {
    font-size: 0.875rem;
  }

  form > .form-group {
      grid-column: span 2;
  }

  @media (max-width: 768px) {
    .modal-overlay {
      margin-left: 2rem;
    }
    .form-row {
      grid-template-columns: 1fr;
      gap: 0.5rem;
    }
    .modal-content {
        padding: 15px 20px;
    }
    h2 {
        margin-bottom: 1rem;
    }
    .submit-btn {
        margin-top: 1rem;
    }
  }
</style>