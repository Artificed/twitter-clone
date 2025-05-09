<script lang="ts">
  import { onMount } from "svelte";
  import communityService from "$lib/api/services/community-service";
  import type { Category } from "$lib/api/dtos/community/response/community.d";
  import { toastStore } from "$lib/stores/toastStore";
  import FileDropzone from "./components/FileDropzone.svelte";
  import CategorySelector from "./components/CategorySelector.svelte";
  import LoadingSpinner from "$lib/components/ui/LoadingSpinner.svelte";
    import { navigate } from "svelte-routing";

  let name = $state("");
  let description = $state("");
  let rules = $state("");
  let selectedCategories = $state<Category[]>([]);
  let logoFile = $state<File | null>(null);
  let bannerFile = $state<File | null>(null);
  
  let isSubmitting = $state(false);
  let isLoading = $state(true);
  let allCategories = $state<Category[]>([]);
  let logoPreview = $state<string | null>(null);
  let bannerPreview = $state<string | null>(null);
  let formErrors = $state({
    name: "",
    description: "",
    rules: "",
    categories: "",
    logo: "",
    banner: ""
  });

  onMount(async () => {
    const accessToken = await localStorage.getItem("access_token");
    if (!accessToken) {
      navigate("/login");
      return;
    }

    try {
      isLoading = true;
      const response = await communityService.getCommunityCategory();
      
      if (response.statusCode === 200 && response.payload) {
        allCategories = response.payload.categories;
      } else {
        toastStore.show(
          "Error",
          `Failed to load categories: ${response.error || "Unknown error"}`,
          "error"
        );
      }
    } catch (error) {
      console.error("Error fetching categories:", error);
      toastStore.show(
        "Error",
        "Failed to load categories. Please try again later.",
        "error"
      );
    } finally {
      isLoading = false;
    }
  });

  function handleLogoChange(file: File | null) {
    logoFile = file;
    if (file) {
      logoPreview = URL.createObjectURL(file);
    } else {
      logoPreview = null;
    }
  }

  function handleBannerChange(file: File | null) {
    bannerFile = file;
    if (file) {
      bannerPreview = URL.createObjectURL(file);
    } else {
      bannerPreview = null;
    }
  }

  function handleCategoryChange(categories: Category[]) {
    selectedCategories = categories;
    validateField("categories");
  }

  function validateField(field: string): boolean {
    switch (field) {
      case "name":
        if (!name.trim()) {
          formErrors.name = "Community name is required";
          return false;
        } else if (name.length > 50) {
          formErrors.name = "Community name must be less than 50 characters";
          return false;
        }
        formErrors.name = "";
        return true;

      case "description":
        if (!description.trim()) {
          formErrors.description = "Description is required";
          return false;
        } else if (description.length > 500) {
          formErrors.description = "Description must be less than 500 characters";
          return false;
        }
        formErrors.description = "";
        return true;

      case "rules":
        if (!rules.trim()) {
          formErrors.rules = "Rules are required";
          return false;
        }
        formErrors.rules = "";
        return true;

      case "categories":
        if (selectedCategories.length === 0) {
          formErrors.categories = "At least one category is required";
          return false;
        }
        formErrors.categories = "";
        return true;

      case "logo":
        if (!logoFile) {
          formErrors.logo = "Community icon is required";
          return false;
        }
        formErrors.logo = "";
        return true;

      case "banner":
        if (!bannerFile) {
          formErrors.banner = "Community banner is required";
          return false;
        }
        formErrors.banner = "";
        return true;

      default:
        return true;
    }
  }

  function validateForm(): boolean {
    const nameValid = validateField("name");
    const descriptionValid = validateField("description");
    const rulesValid = validateField("rules");
    const categoriesValid = validateField("categories");
    const logoValid = validateField("logo");
    const bannerValid = validateField("banner");

    return nameValid && descriptionValid && rulesValid && categoriesValid && logoValid && bannerValid;
  }

  async function handleSubmit() {
    // 1. Client-side validation
    if (!validateForm()) {
      toastStore.show(
        "Error",
        "Please fill in all required fields correctly",
        "error"
      );
      return; // << If form is invalid, execution stops here. No API call, no redirect.
    }

    try {
      isSubmitting = true;
      // ... (data preparation) ...

      const categoryIds = selectedCategories.map(category => category.id);
      
      const payload = {
        name,
        description,
        rules,
        category_ids: categoryIds,
        logo_file: logoFile,
        banner_file: bannerFile
      };

      const response = await communityService.createCommunityProposal(payload);
      
      // 2. Check API response status
      if (response.statusCode === 201 && response.payload) {
        // SUCCESS!
        toastStore.show(
          "Success",
          "Your community proposal has been submitted for review",
          "success"
        );
        // ... (form reset) ...
      } else {
        // API returned an error status (not 201)
        toastStore.show(
          "Error",
          `Failed to submit proposal: ${response.error || "Unknown error"}`,
          "error"
        );
        // NO REDIRECT in this 'else' block
      }
    } catch (error) {
      // Network error or other exception during API call
      console.error("Error submitting community proposal:", error);
      toastStore.show(
        "Error",
        "Failed to submit proposal. Please try again later.",
        "error"
      );
      // NO REDIRECT in this 'catch' block
    } finally {
      isSubmitting = false;
    }
  }
</script>

<div class="create-community-container">
  <div class="page-header">
    <h1>Create a Community</h1>
    <p class="subtitle">
      Create a new community for users to join and engage in discussions about shared interests.
      Your proposal will be reviewed before being approved.
    </p>
  </div>

  {#if isLoading}
    <div class="loading-container">
      <LoadingSpinner size={48} />
      <p>Loading categories...</p>
    </div>
  {:else}
    <form class="community-form" onsubmit={handleSubmit}>
      <div class="form-section">
        <h2>Basic Information</h2>
        
        <div class="form-field">
          <label for="community-name">Community Name<span class="required">*</span></label>
          <input
            type="text"
            id="community-name"
            bind:value={name}
            placeholder="Enter community name"
            onblur={() => validateField("name")}
            class:error={formErrors.name}
          />
          {#if formErrors.name}
            <p class="error-message">{formErrors.name}</p>
          {/if}
          <p class="character-count">{name.length}/50</p>
        </div>
        
        <div class="form-field">
          <label for="community-description">Description<span class="required">*</span></label>
          <textarea
            id="community-description"
            bind:value={description}
            placeholder="What is your community about?"
            onblur={() => validateField("description")}
            class:error={formErrors.description}
            rows="4"
          ></textarea>
          {#if formErrors.description}
            <p class="error-message">{formErrors.description}</p>
          {/if}
          <p class="character-count">{description.length}/500</p>
        </div>
        
        <div class="form-field">
          <label for="category-selector-input">Categories<span class="required">*</span></label>
          <CategorySelector 
            categories={allCategories} 
            selectedCategories={selectedCategories}
            onSelectionChange={handleCategoryChange}
            id="category-selector-input"
          />
          {#if formErrors.categories}
            <p class="error-message">{formErrors.categories}</p>
          {/if}
        </div>
      </div>
      
      <div class="form-section">
        <h2>Media</h2>
        
        <div class="form-field">
          <label for="logo-dropzone">Community Icon<span class="required">*</span></label>
          <div class="media-upload">
            <FileDropzone 
              onChange={handleLogoChange}
              acceptedFileTypes="image/*"
              maxSizeMB={10}
              previewUrl={logoPreview}
              fieldName="logo"
              id="logo-dropzone"
            />
            {#if formErrors.logo}
              <p class="error-message">{formErrors.logo}</p>
            {/if}
            <p class="help-text">Recommended size: 400 x 400 pixels (square). Max size: 2MB</p>
          </div>
        </div>
        
        <div class="form-field">
          <label for="banner-dropzone">Community Banner<span class="required">*</span></label>
          <div class="media-upload">
            <FileDropzone 
              onChange={handleBannerChange}
              acceptedFileTypes="image/*"
              maxSizeMB={5}
              previewUrl={bannerPreview}
              fieldName="banner"
              isWide={true}
              id="banner-dropzone"
            />
            {#if formErrors.banner}
              <p class="error-message">{formErrors.banner}</p>
            {/if}
            <p class="help-text">Recommended size: 1500 x 500 pixels. Max size: 5MB</p>
          </div>
        </div>
      </div>
      
      <div class="form-section">
        <h2>Community Rules</h2>
        
        <div class="form-field">
          <label for="community-rules">Rules<span class="required">*</span></label>
          <textarea
            id="community-rules"
            bind:value={rules}
            placeholder="Set the rules and guidelines for your community"
            onblur={() => validateField("rules")}
            class:error={formErrors.rules}
            rows="6"
          ></textarea>
          {#if formErrors.rules}
            <p class="error-message">{formErrors.rules}</p>
          {/if}
          <p class="help-text">Establish clear guidelines for your community members</p>
        </div>
      </div>
      
      <div class="submission-notice">
        <p>
          Your community proposal will be submitted for review. Approval may take up to 48 hours.
          You will be notified once a decision has been made.
        </p>
      </div>
      
      <div class="form-actions">
        <a href="/communities" class="cancel-button">Cancel</a>
        <button onclick={handleSubmit} class="submit-button" disabled={isSubmitting}>
          {#if isSubmitting}
            <LoadingSpinner size={20} />
            <span>Submitting...</span>
          {:else}
            Submit Proposal
          {/if}
        </button>
      </div>
    </form>
  {/if}
</div>

<style>
  .create-community-container {
    max-width: 800px;
    margin: 0 auto;
    padding: 2rem 1rem;
    color: var(--text-color);
  }

  .page-header {
    margin-bottom: 2rem;
    text-align: center;
  }

  h1 {
    font-size: 2rem;
    margin-bottom: 0.5rem;
  }

  .subtitle {
    color: var(--secondary-text-color);
    font-size: 1rem;
  }

  .community-form {
    display: flex;
    flex-direction: column;
    gap: 2rem;
  }

  .form-section {
    background-color: var(--light-gray-color);
    border-radius: var(--rounded-border-radius);
    padding: 1.5rem;
  }

  .form-section h2 {
    font-size: 1.25rem;
    margin-bottom: 1.5rem;
    border-bottom: 1px solid var(--gray-color);
    padding-bottom: 0.5rem;
  }

  .form-field {
    margin-bottom: 1.5rem;
  }

  label {
    display: block;
    margin-bottom: 0.5rem;
    font-weight: 600;
  }

  .required {
    color: var(--error-color);
    margin-left: 0.25rem;
  }

  input[type="text"],
  textarea {
    width: 100%;
    padding: 0.75rem;
    border: 1px solid var(--input-border-color);
    border-radius: var(--rounded-border-radius);
    background-color: var(--bg-color);
    color: var(--text-color);
    font-size: 1rem;
    transition: border-color var(--transition-speed);
  }

  input[type="text"]:focus,
  textarea:focus {
    outline: none;
    border-color: var(--focus-border-color);
  }

  input.error,
  textarea.error {
    border-color: var(--error-color);
  }

  .error-message {
    color: var(--error-color);
    font-size: 0.85rem;
    margin-top: 0.5rem;
  }

  .character-count {
    text-align: right;
    font-size: 0.85rem;
    color: var(--secondary-text-color);
    margin-top: 0.25rem;
  }

  .help-text {
    font-size: 0.85rem;
    color: var(--secondary-text-color);
    margin-top: 0.5rem;
  }

  .media-upload {
    margin-top: 0.5rem;
  }

  .submission-notice {
    background-color: rgba(var(--primary-color-rgb), 0.1);
    border-radius: var(--rounded-border-radius);
    padding: 1rem;
    border-left: 4px solid var(--dark-gray-color);
  }

  .submission-notice p {
    font-size: 0.9rem;
    line-height: 1.5;
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 1rem;
    margin-top: 1rem;
  }

  .cancel-button {
    padding: 0.75rem 1.5rem;
    background-color: transparent;
    border: 1px solid var(--gray-color);
    border-radius: var(--rounded-border-radius);
    color: var(--text-color);
    font-weight: 600;
    cursor: pointer;
    text-decoration: none;
    text-align: center;
    transition: background-color var(--transition-speed);
  }

  .cancel-button:hover {
    background-color: var(--light-gray-muted-color);
  }

  .submit-button {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.75rem 1.5rem;
    background-color: var(--dark-gray-color);
    border: none;
    border-radius: var(--rounded-border-radius);
    color: var(--primary-color);
    font-weight: 600;
    cursor: pointer;
    transition: opacity var(--transition-speed);
  }

  .submit-button:hover {
    opacity: 0.9;
  }

  .submit-button:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }

  .loading-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 300px;
    gap: 1rem;
  }

  @media (max-width: var(--breakpoint-md)) {
    .create-community-container {
      padding: 1rem;
    }

    .form-section {
      padding: 1rem;
    }

    .form-actions {
      flex-direction: column;
    }

    .cancel-button,
    .submit-button {
      width: 100%;
    }
  }
</style>