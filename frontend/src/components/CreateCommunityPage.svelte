<script lang="ts">
  import { currentPage } from "../store/currentPage";
  import { userSession } from "../store/userSession";
  import { uploadFile } from "../libs/upload";
  import { onMount } from "svelte";
  import { push } from "svelte-spa-router";

  let name = "";
  let description = "";
  let logoFile: File | null = null;
  let bannerFile: File | null = null;
  let rules = "";
  let selectedCategory = "";
  let categoryOptions: { id: string; name: string }[] = [];

  let errorMessage = "";
  let successMessage = "";
  let isLoading = false;

  let creator_id = 0;

  onMount(async () => {
    if (!$userSession.isLoggedIn || !$userSession.id) {
      push("/");
    } else {
      creator_id = $userSession.id;
    }

    // Fetch categories
    try {
      const res = await fetch("http://localhost:8080/api/categories");
      const data = await res.json();
      categoryOptions = data;
    } catch (err) {
      console.error("❌ Failed to fetch categories:", err);
      errorMessage = "Failed to load categories. Please refresh the page.";
    }
  });

  async function handleSubmit() {
    errorMessage = "";
    successMessage = "";
    isLoading = true;

    if (!name.trim() || !description.trim() || !selectedCategory) {
      errorMessage = "Name, description, and category are required.";
      isLoading = false;
      return;
    }

    if (name.length < 3) {
      errorMessage = "Community name must be at least 3 characters long.";
      isLoading = false;
      return;
    }

    if (description.length < 10) {
      errorMessage = "Description must be at least 10 characters long.";
      isLoading = false;
      return;
    }

    try {
      let logo_url = "";
      let banner_url = "";

      if (logoFile) {
        const logo = await uploadFile(logoFile, "community/logos");
        if (!logo) {
          errorMessage = "Failed to upload logo.";
          isLoading = false;
          return;
        }
        logo_url = logo;
      }

      if (bannerFile) {
        const banner = await uploadFile(bannerFile, "community/banners");
        if (!banner) {
          errorMessage = "Failed to upload banner.";
          isLoading = false;
          return;
        }
        banner_url = banner;
      }

      const res = await fetch("http://localhost:8080/api/community", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          name,
          description,
          logo_url,
          banner_url,
          rules,
          categories: [selectedCategory],
          creator_id,
        }),
      });

      if (!res.ok) {
        const errText = await res.text();
        errorMessage = errText || "Failed to create community.";
        isLoading = false;
        return;
      }

      successMessage =
        "Community created successfully! Waiting for approval...";
      setTimeout(() => {
        currentPage.set("communities");
      }, 2000);
    } catch (error) {
      errorMessage = "An unexpected error occurred. Please try again.";
      isLoading = false;
    }
  }

  function goBack() {
    currentPage.set("communities");
  }

  function handleLogoChange(e) {
    const file = e.target.files?.[0];
    if (file) {
      if (file.size > 5 * 1024 * 1024) {
        // 5MB limit
        errorMessage = "Logo file size must be less than 5MB.";
        return;
      }
      logoFile = file;
      errorMessage = "";
    }
  }

  function handleBannerChange(e) {
    const file = e.target.files?.[0];
    if (file) {
      if (file.size > 10 * 1024 * 1024) {
        // 10MB limit
        errorMessage = "Banner file size must be less than 10MB.";
        return;
      }
      bannerFile = file;
      errorMessage = "";
    }
  }
</script>

<div class="create-container">
  <div class="header">
    <button class="back-btn" on:click={goBack} title="Back to Communities">
      ← Back
    </button>
    <h2>Create New Community</h2>
  </div>

  {#if errorMessage}
    <div class="message error-message">
      <span class="message-icon">⚠️</span>
      <p>{errorMessage}</p>
    </div>
  {/if}

  {#if successMessage}
    <div class="message success-message">
      <span class="message-icon">✅</span>
      <p>{successMessage}</p>
    </div>
  {/if}

  <form class="create-form" on:submit|preventDefault={handleSubmit}>
    <div class="form-group">
      <label for="name">
        Community Name <span class="required">*</span>
      </label>
      <input
        id="name"
        type="text"
        bind:value={name}
        placeholder="Enter community name..."
        maxlength="50"
        required
      />
      <small class="form-hint">
        {name.length}/50 characters
      </small>
    </div>

    <div class="form-group">
      <label for="description">
        Description <span class="required">*</span>
      </label>
      <textarea
        id="description"
        bind:value={description}
        placeholder="Describe what your community is about..."
        rows="4"
        maxlength="500"
        required
      ></textarea>
      <small class="form-hint">
        {description.length}/500 characters
      </small>
    </div>

    <div class="form-group">
      <label for="category">
        Category <span class="required">*</span>
      </label>
      <select id="category" bind:value={selectedCategory} required>
        <option value="">Select a category...</option>
        {#each categoryOptions as c}
          <option value={c.name}>{c.name}</option>
        {/each}
      </select>
    </div>

    <div class="form-group">
      <label for="rules">Community Rules</label>
      <textarea
        id="rules"
        bind:value={rules}
        placeholder="Set community guidelines and rules..."
        rows="3"
        maxlength="1000"
      ></textarea>
      <small class="form-hint">
        {rules.length}/1000 characters (optional)
      </small>
    </div>

    <div class="form-row">
      <div class="form-group">
        <label for="logo">Community Logo</label>
        <div class="file-input-wrapper">
          <input
            id="logo"
            type="file"
            accept="image/*"
            on:change={handleLogoChange}
          />
          <div class="file-input-display">
            {#if logoFile}
              <span class="file-name">📷 {logoFile.name}</span>
            {:else}
              <span class="file-placeholder">Choose logo image...</span>
            {/if}
          </div>
        </div>
        <small class="form-hint">Max 5MB, recommended 200x200px</small>
      </div>

      <div class="form-group">
        <label for="banner">Community Banner</label>
        <div class="file-input-wrapper">
          <input
            id="banner"
            type="file"
            accept="image/*"
            on:change={handleBannerChange}
          />
          <div class="file-input-display">
            {#if bannerFile}
              <span class="file-name">🖼️ {bannerFile.name}</span>
            {:else}
              <span class="file-placeholder">Choose banner image...</span>
            {/if}
          </div>
        </div>
        <small class="form-hint">Max 10MB, recommended 1200x400px</small>
      </div>
    </div>

    <div class="form-actions">
      <button
        type="button"
        class="cancel-btn"
        on:click={goBack}
        disabled={isLoading}
      >
        Cancel
      </button>
      <button type="submit" class="submit-btn" disabled={isLoading}>
        {#if isLoading}
          <span class="loading-spinner"></span>
          Creating...
        {:else}
          Create Community
        {/if}
      </button>
    </div>
  </form>
</div>

<style>
  .create-container {
    padding: 2rem;
    max-width: 700px;
    margin: 0 auto;
    background: var(--bg-primary);
    color: var(--text-primary);
    min-height: 100vh;
  }

  .header {
    display: flex;
    align-items: center;
    gap: 1rem;
    margin-bottom: 2rem;
  }

  .back-btn {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    color: var(--text-primary);
    padding: 0.5rem 1rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 500;
    transition: all 0.2s;
  }

  .back-btn:hover {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
  }

  .header h2 {
    margin: 0;
    font-size: 1.75rem;
    color: var(--text-primary);
    font-weight: 700;
  }

  .message {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem;
    border-radius: 0.5rem;
    margin-bottom: 1.5rem;
  }

  .error-message {
    background: rgba(231, 76, 60, 0.1);
    border: 1px solid var(--danger-color);
    color: var(--danger-color);
  }

  .success-message {
    background: rgba(39, 174, 96, 0.1);
    border: 1px solid var(--success-color);
    color: var(--success-color);
  }

  .message-icon {
    font-size: 1.25rem;
  }

  .message p {
    margin: 0;
    font-weight: 500;
  }

  .create-form {
    background: var(--bg-secondary);
    padding: 2rem;
    border-radius: 1rem;
    border: 1px solid var(--border-color);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }

  .form-group {
    margin-bottom: 1.5rem;
  }

  .form-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1rem;
  }

  .form-group label {
    display: block;
    margin-bottom: 0.5rem;
    font-weight: 600;
    color: var(--text-primary);
  }

  .required {
    color: var(--danger-color);
  }

  .form-group input,
  .form-group textarea,
  .form-group select {
    width: 100%;
    padding: 0.75rem;
    background: var(--bg-tertiary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    font-size: 1rem;
    transition:
      border-color 0.2s,
      background-color 0.2s;
  }

  .form-group input:focus,
  .form-group textarea:focus,
  .form-group select:focus {
    outline: none;
    border-color: var(--accent-color);
    background: var(--bg-primary);
  }

  .form-group input::placeholder,
  .form-group textarea::placeholder {
    color: var(--text-secondary);
  }

  .form-group textarea {
    resize: vertical;
    min-height: 80px;
  }

  .form-hint {
    display: block;
    margin-top: 0.25rem;
    color: var(--text-secondary);
    font-size: 0.875rem;
  }

  .file-input-wrapper {
    position: relative;
  }

  .file-input-wrapper input[type="file"] {
    position: absolute;
    opacity: 0;
    width: 100%;
    height: 100%;
    cursor: pointer;
  }

  .file-input-display {
    padding: 0.75rem;
    background: var(--bg-tertiary);
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    cursor: pointer;
    transition: all 0.2s;
  }

  .file-input-wrapper:hover .file-input-display {
    border-color: var(--accent-color);
    background: var(--bg-primary);
  }

  .file-name {
    color: var(--text-primary);
    font-weight: 500;
  }

  .file-placeholder {
    color: var(--text-secondary);
  }

  .form-actions {
    display: flex;
    gap: 1rem;
    justify-content: flex-end;
    margin-top: 2rem;
    padding-top: 1.5rem;
    border-top: 1px solid var(--border-color);
  }

  .cancel-btn {
    background: var(--bg-tertiary);
    border: 1px solid var(--border-color);
    color: var(--text-primary);
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
  }

  .cancel-btn:hover:not(:disabled) {
    background: var(--bg-primary);
    border-color: var(--text-secondary);
  }

  .submit-btn {
    background: var(--accent-color);
    border: none;
    color: white;
    padding: 0.75rem 2rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 1rem;
    transition: background 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .submit-btn:hover:not(:disabled) {
    background: var(--accent-hover);
  }

  .submit-btn:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }

  .loading-spinner {
    width: 16px;
    height: 16px;
    border: 2px solid rgba(255, 255, 255, 0.3);
    border-top: 2px solid white;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    0% {
      transform: rotate(0deg);
    }
    100% {
      transform: rotate(360deg);
    }
  }

  @media (max-width: 768px) {
    .create-container {
      padding: 1rem;
    }

    .header {
      flex-direction: column;
      align-items: flex-start;
      gap: 0.5rem;
    }

    .header h2 {
      font-size: 1.5rem;
    }

    .create-form {
      padding: 1.5rem;
    }

    .form-row {
      grid-template-columns: 1fr;
    }

    .form-actions {
      flex-direction: column-reverse;
    }

    .form-actions button {
      width: 100%;
      justify-content: center;
    }
  }
</style>
