<script lang="ts">
    import { onMount } from "svelte";
    import { JwtUtil } from "$lib/utils/jwt";
    import { toastStore } from "$lib/stores/toastStore";
    import authService from "$lib/api/services/auth-service";
    import userService from "$lib/api/services/user-service";
    import type { UserProfileResponse } from "$lib/api/dtos/user/response/profile";
  
    // Form state
    let nationalIdNumber = $state("");
    let verificationReason = $state("");
    let faceImage: File | null = $state(null);
    let faceImagePreview = $state("");
    let isSubmitting = $state(false);
    let formErrors = $state({
      nationalIdNumber: "",
      verificationReason: "",
      faceImage: ""
    });
  
    // User state
    let user: UserProfileResponse | null = $state(null);
    let isLoading = $state(true);
    let isAuthenticated = $state(false);
    let isPremiumUser = $state(false);
    let verificationRequestPending = $state(false);
  
    onMount(async () => {
      const accessToken = localStorage.getItem("access_token");
      
      if (!accessToken) {
        isAuthenticated = false;
        isLoading = false;
        toastStore.show("Access Denied", "You must be logged in to access premium features.", "error");
        // Optionally redirect to login page
        // window.location.href = "/login";
        return;
      }
  
      try {
        const isTokenValid = await authService.checkAuthStatus();
        
        if (!isTokenValid) {
          isAuthenticated = false;
          isLoading = false;
          toastStore.show("Session Invalid", "Your session has expired. Please log in again.", "error");
          return;
        }
  
        isAuthenticated = true;
        
        // Get user profile to check if already premium
        const profileResponse = await authService.getCurrentUserProfile();
        
        if (profileResponse.statusCode >= 200 && profileResponse.statusCode < 300 && profileResponse.payload) {
          user = profileResponse.payload;
          
          // Check if user has a pending verification request
          const verificationStatus = null;
          if (verificationStatus.statusCode === 200 && verificationStatus.payload) {
            verificationRequestPending = verificationStatus.payload.status === "pending";
          }
        } else {
          toastStore.show("Error", "Failed to load user profile.", "error");
        }
      } catch (error) {
        toastStore.show("Error", "An unexpected error occurred.", "error");
        console.error("Premium page error:", error);
      } finally {
        isLoading = false;
      }
    });
  
    function handleFileChange(event: Event) {
      const input = event.target as HTMLInputElement;
      
      if (input.files && input.files.length > 0) {
        const file = input.files[0];
        
        // Validate file is an image and not too large (5MB max)
        if (!file.type.match('image.*')) {
          formErrors.faceImage = "Please upload an image file (JPEG, PNG, etc.)";
          faceImage = null;
          faceImagePreview = "";
          return;
        }
        
        if (file.size > 5 * 1024 * 1024) {
          formErrors.faceImage = "Image must be less than 5MB";
          faceImage = null;
          faceImagePreview = "";
          return;
        }
        
        // Clear previous error
        formErrors.faceImage = "";
        
        // Set file for upload
        faceImage = file;
        
        // Create preview
        const reader = new FileReader();
        reader.onload = (e) => {
          faceImagePreview = e.target?.result as string || "";
        };
        reader.readAsDataURL(file);
      }
    }
  
    function validateForm() {
      let isValid = true;
      
      // Validate National ID
      if (!nationalIdNumber.trim()) {
        formErrors.nationalIdNumber = "National ID number is required";
        isValid = false;
      } else if (nationalIdNumber.length < 5) {
        formErrors.nationalIdNumber = "Please enter a valid ID number";
        isValid = false;
      } else {
        formErrors.nationalIdNumber = "";
      }
      
      // Validate reason
      if (!verificationReason.trim()) {
        formErrors.verificationReason = "Please provide a reason for verification";
        isValid = false;
      } else if (verificationReason.length < 20) {
        formErrors.verificationReason = "Please provide a more detailed explanation (at least 20 characters)";
        isValid = false;
      } else {
        formErrors.verificationReason = "";
      }
      
      // Validate image
      if (!faceImage) {
        formErrors.faceImage = "Please upload a photo of your face";
        isValid = false;
      } else {
        formErrors.faceImage = "";
      }
      
      return isValid;
    }
  
    async function handleSubmit(e: Event) {
        e.preventDefault()

      if (!validateForm()) {
        toastStore.show("Error", "Please fix the errors in the form", "error");
        return;
      }
      
      isSubmitting = true;
      
      try {
        // Create form data for file upload
        const formData = new FormData();
        formData.append("national_id", nationalIdNumber);
        formData.append("reason", verificationReason);
        if (faceImage) {
          formData.append("face_image", faceImage);
        }
        
        // const response = await userService.requestVerification(formData);
        const response = null;
        
        if (response.statusCode >= 200 && response.statusCode < 300) {
          toastStore.show(
            "Request Submitted", 
            "Your verification request has been submitted for review.", 
            "success"
          );
          verificationRequestPending = true;
          
          nationalIdNumber = "";
          verificationReason = "";
          faceImage = null;
          faceImagePreview = "";
        } else {
          toastStore.show(
            "Error", 
            `Failed to submit request: ${response.error || "Unknown error"}`, 
            "error"
          );
        }
      } catch (error) {
        if (error instanceof Error) {
          toastStore.show("Error", `Failed to submit request: ${error.message}`, "error");
        } else {
          toastStore.show("Error", "An unexpected error occurred", "error");
        }
      } finally {
        isSubmitting = false;
      }
    }
  </script>
  
  <div class="premium-page">
    {#if isLoading}
      <div class="loading-container">
        <p class="loading-message">Loading...</p>
      </div>
    {:else if !isAuthenticated}
      <div class="access-denied">
        <h1>Premium Verification</h1>
        <p>You need to be logged in to access premium features.</p>
        <div class="button-container">
          <a href="/login" class="login-button">Log In</a>
          <a href="/register" class="register-button">Register</a>
        </div>
      </div>
    {:else if isPremiumUser}
      <div class="premium-status">
        <div class="premium-header">
          <h1>Premium Status</h1>
          <div class="checkmark-icon">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#1DA1F2" width="48" height="48">
              <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 15l-5-5 1.41-1.41L10 14.17l7.59-7.59L19 8l-9 9z"/>
            </svg>
          </div>
        </div>
        <div class="premium-content">
          <p>Congratulations! Your account has been verified with premium status.</p>
          <p>You now have a blue checkmark displayed next to your name across the platform, providing increased recognition and credibility.</p>
        </div>
      </div>
    {:else if verificationRequestPending}
      <div class="pending-status">
        <h1>Verification Pending</h1>
        <div class="pending-icon">
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#F59E0B" width="48" height="48">
            <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm1 15h-2v-2h2v2zm0-4h-2V7h2v6z"/>
          </svg>
        </div>
        <p>Your verification request is currently being reviewed by our team.</p>
        <p>This process typically takes 1-3 business days. You'll receive a notification once your request has been processed.</p>
      </div>
    {:else}
      <div class="premium-form-container">
        <h1>Premium Verification</h1>
        
        <div class="premium-benefits">
          <div class="benefit-icon">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="#1DA1F2" width="36" height="36">
              <path d="M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41L9 16.17z"/>
            </svg>
          </div>
          <div class="benefit-content">
            <h2>Get Verified</h2>
            <p>Premium members receive a blue checkmark next to their name, providing increased recognition and credibility on our platform.</p>
          </div>
        </div>
        
        <form onsubmit={(e) => handleSubmit(e)} class="premium-form">
          <div class="form-group">
            <label for="nationalId">National ID Number <span class="required">*</span></label>
            <input 
              type="text" 
              id="nationalId" 
              bind:value={nationalIdNumber}
              placeholder="Enter your National ID Number" 
              class:error={formErrors.nationalIdNumber}
              disabled={isSubmitting}
            />
            {#if formErrors.nationalIdNumber}
              <p class="error-message">{formErrors.nationalIdNumber}</p>
            {/if}
            <p class="security-note">Your ID is encrypted and stored securely.</p>
          </div>
          
          <div class="form-group">
            <label for="reason">Reason for Verification <span class="required">*</span></label>
            <textarea 
              id="reason" 
              bind:value={verificationReason}
              placeholder="Why do you want to be verified? (minimum 20 characters)" 
              rows="4"
              class:error={formErrors.verificationReason}
              disabled={isSubmitting}
            ></textarea>
            {#if formErrors.verificationReason}
              <p class="error-message">{formErrors.verificationReason}</p>
            {/if}
          </div>
          
          <div class="form-group">
            <label for="faceImage">Photo of Your Face <span class="required">*</span></label>
            <div class="file-upload-container">
              <input 
                type="file" 
                id="faceImage" 
                onchange={handleFileChange}
                class="file-input" 
                disabled={isSubmitting}
              />
              <label for="faceImage" class="file-upload-button">
                {faceImage ? 'Change Photo' : 'Upload Photo'}
              </label>
              <span class="file-name">{faceImage ? faceImage.name : 'No file chosen'}</span>
            </div>
            {#if formErrors.faceImage}
              <p class="error-message">{formErrors.faceImage}</p>
            {/if}
            
            {#if faceImagePreview}
              <div class="image-preview">
                <img src={faceImagePreview} alt="Face preview" />
              </div>
            {/if}
          </div>
          
          <div class="form-footer">
            <p class="disclaimer">By submitting this form, you agree to our verification process and allow us to review the provided information.</p>
            <button type="submit" class="submit-button" disabled={isSubmitting}>
              {isSubmitting ? 'Submitting...' : 'Submit Verification Request'}
            </button>
          </div>
        </form>
      </div>
    {/if}
  </div>
  
  <style>
    .premium-page {
      color: var(--text-color);
      max-width: 800px;
      margin: 0 auto;
      padding: 2rem 1rem;
    }
    
    h1 {
      font-size: 2rem;
      font-weight: 800;
      margin-bottom: 1.5rem;
      color: var(--text-color);
    }
    
    h2 {
      font-size: 1.25rem;
      font-weight: 700;
      margin-bottom: 0.5rem;
    }
    
    /* Loading state */
    .loading-container {
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 5rem 0;
    }
    
    .loading-message {
      font-size: 1.1rem;
      color: var(--gray-color);
    }
    
    /* Access denied */
    .access-denied {
      text-align: center;
      padding: 3rem 1rem;
      background-color: var(--light-gray-muted-color);
      border-radius: var(--rounded-border-radius);
    }
    
    .button-container {
      display: flex;
      gap: 1rem;
      justify-content: center;
      margin-top: 2rem;
    }
    
    .login-button,
    .register-button {
      padding: 0.75rem 1.5rem;
      border-radius: 9999px;
      font-weight: 600;
      text-decoration: none;
      transition: background-color 0.2s;
    }
    
    .login-button {
      background-color: var(--dark-gray-color);
      color: var(--primary-color);
    }
    
    .register-button {
      background-color: transparent;
      border: 1px solid var(--dark-gray-color);
      color: var(--text-color);
    }
    
    /* Premium status */
    .premium-status,
    .pending-status {
      background-color: var(--light-gray-muted-color);
      border-radius: var(--rounded-border-radius);
      padding: 2rem;
      text-align: center;
    }
    
    .premium-header {
      display: flex;
      flex-direction: column;
      align-items: center;
      margin-bottom: 1.5rem;
    }
    
    .checkmark-icon,
    .pending-icon {
      margin: 1rem 0;
    }
    
    .premium-content p,
    .pending-status p {
      margin-bottom: 1rem;
      line-height: 1.6;
      font-size: 1.1rem;
    }
    
    /* Form styling */
    .premium-benefits {
      display: flex;
      background-color: var(--light-gray-muted-color);
      padding: 1.5rem;
      border-radius: var(--rounded-border-radius);
      margin-bottom: 2rem;
      align-items: center;
    }
    
    .benefit-icon {
      margin-right: 1rem;
      flex-shrink: 0;
    }
    
    .benefit-content p {
      line-height: 1.5;
      margin-top: 0.5rem;
    }
    
    .premium-form {
      display: flex;
      flex-direction: column;
      gap: 1.5rem;
    }
    
    .form-group {
      display: flex;
      flex-direction: column;
    }
    
    label {
      font-weight: 600;
      margin-bottom: 0.5rem;
    }
    
    .required {
      color: var(--error-color);
    }
    
    input[type="text"],
    textarea {
      padding: 0.75rem;
      border: 1px solid var(--input-border-color);
      border-radius: var(--rounded-border-radius);
      background-color: var(--bg-color);
      color: var(--text-color);
      font-size: 1rem;
    }
    
    input[type="text"]:focus,
    textarea:focus {
      outline: none;
      border-color: var(--focus-border-color);
      box-shadow: 0 0 0 2px rgba(var(--secondary-color-rgb), 0.1);
    }
    
    input.error,
    textarea.error {
      border-color: var(--error-color);
    }
    
    .error-message {
      color: var(--error-color);
      font-size: 0.9rem;
      margin-top: 0.5rem;
    }
    
    .security-note {
      font-size: 0.8rem;
      color: var(--gray-color);
      margin-top: 0.5rem;
    }
    
    /* File upload styling */
    .file-upload-container {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.5rem;
      margin-bottom: 0.5rem;
    }
    
    .file-input {
      width: 0.1px;
      height: 0.1px;
      opacity: 0;
      overflow: hidden;
      position: absolute;
      z-index: -1;
    }
    
    .file-upload-button {
      padding: 0.6rem 1.2rem;
      background-color: var(--dark-gray-color);
      color: var(--primary-color);
      border-radius: var(--rounded-border-radius);
      cursor: pointer;
      font-weight: 600;
      font-size: 0.9rem;
      display: inline-block;
    }
    
    .file-name {
      font-size: 0.9rem;
      color: var(--gray-color);
    }
    
    /* Image preview */
    .image-preview {
      margin-top: 1rem;
      max-width: 200px;
      border-radius: var(--rounded-border-radius);
      overflow: hidden;
    }
    
    .image-preview img {
      width: 100%;
      height: auto;
      display: block;
    }
    
    /* Form footer */
    .form-footer {
      margin-top: 1rem;
      display: flex;
      flex-direction: column;
      gap: 1rem;
    }
    
    .disclaimer {
      font-size: 0.9rem;
      color: var(--gray-color);
      line-height: 1.5;
    }
    
    .submit-button {
      padding: 0.75rem 1.5rem;
      background-color: var(--dark-gray-color);
      color: var(--primary-color);
      border: none;
      border-radius: 9999px;
      font-weight: 600;
      cursor: pointer;
      transition: background-color 0.2s;
      align-self: flex-end;
    }
    
    .submit-button:hover {
      opacity: 0.9;
    }
    
    .submit-button:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
    
    @media (max-width: 600px) {
      .premium-benefits {
        flex-direction: column;
        text-align: center;
      }
      
      .benefit-icon {
        margin-right: 0;
        margin-bottom: 1rem;
      }
      
      .submit-button {
        align-self: center;
        width: 100%;
      }
    }
  </style>