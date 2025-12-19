<script lang="ts">
  import { uploadFile } from "../libs/upload";
  import { userSession } from "../store/userSession";
  import { onMount } from "svelte";

  let nationalId = "";
  let reason = "";
  let photo: File | null = null;
  let isSubmitting = false;
  let successMessage = "";
  let errorMessage = "";

  // Preview state for uploaded photo
  let photoPreview: string | null = null;

  async function submitRequest() {
    console.log("SubmitRequest invoked");

    if (!photo) {
      errorMessage = "Please upload a photo.";
      console.error("No photo provided.");
      return;
    }

    if (!nationalId.trim()) {
      errorMessage = "Please enter your National ID number.";
      return;
    }

    if (!reason.trim()) {
      errorMessage = "Please provide a reason for your request.";
      return;
    }

    // Ambil user ID dari penyimpanan setelah login
    const storedUser = localStorage.getItem("user");
    let userId: number;
    if (storedUser) {
      try {
        userId = JSON.parse(storedUser).id;
      } catch {
        errorMessage = "User data malformed. Please login again.";
        console.error("Failed to parse user from localStorage");
        return;
      }
    } else {
      errorMessage = "User not logged in.";
      console.error("No user in localStorage");
      return;
    }

    isSubmitting = true;
    errorMessage = "";
    successMessage = "";

    try {
      console.log("Starting photo upload...");
      const photoUrl = await uploadFile(photo, "premium-photos");
      console.log("Photo upload completed, URL:", photoUrl);

      if (!photoUrl) {
        console.error("Failed to upload photo - no URL returned.");
        throw new Error("Failed to upload photo");
      }

      console.log("Sending premium request via fetch...");
      const res = await fetch("http://localhost:8080/premium-request", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          user_id: userId,
          national_id: nationalId,
          reason,
          photo_url: photoUrl,
        }),
      });

      console.log("Fetch response status:", res.status);
      const data = await res.json();
      console.log("Response JSON:", data);

      if (!res.ok) {
        console.error("Fetch error:", data.error || "Submission failed");
        throw new Error(data.error || "Submission failed");
      }

      successMessage =
        "Your premium request has been submitted successfully! We'll review it within 24-48 hours.";
      console.log("Premium request submitted successfully.");

      // Reset form
      nationalId = "";
      reason = "";
      photo = null;
      photoPreview = null;
    } catch (err: any) {
      console.error("Error during premium request submission:", err);
      errorMessage = err.message || "An unexpected error occurred";
    } finally {
      isSubmitting = false;
      console.log("SubmitRequest complete. isSubmitting:", isSubmitting);
    }
  }

  function handlePhotoChange(event: Event) {
    const target = event.target as HTMLInputElement;
    const file = target.files?.[0];

    if (file) {
      photo = file;

      // Create preview
      const reader = new FileReader();
      reader.onload = (e) => {
        photoPreview = e.target?.result as string;
      };
      reader.readAsDataURL(file);
    } else {
      photo = null;
      photoPreview = null;
    }
  }

  function removePhoto() {
    photo = null;
    photoPreview = null;
    // Reset file input
    const fileInput = document.getElementById(
      "photo-input"
    ) as HTMLInputElement;
    if (fileInput) {
      fileInput.value = "";
    }
  }
</script>

<div class="premium-container">
  <div class="premium-content">
    <div class="premium-header">
      <div class="header-icon">💎</div>
      <h1 class="premium-title">Become a Premium Member</h1>
      <p class="premium-subtitle">
        Get a <strong class="highlight">blue checkmark</strong> and gain recognition
        across the platform.
      </p>
    </div>

    <div class="premium-benefits">
      <h3 class="benefits-title">Premium Benefits</h3>
      <div class="benefits-grid">
        <div class="benefit-item">
          <span class="benefit-icon">✓</span>
          <span class="benefit-text">Verified blue checkmark</span>
        </div>
        <div class="benefit-item">
          <span class="benefit-icon">✓</span>
          <span class="benefit-text">Enhanced profile visibility</span>
        </div>
        <div class="benefit-item">
          <span class="benefit-icon">✓</span>
          <span class="benefit-text">Priority support</span>
        </div>
        <div class="benefit-item">
          <span class="benefit-icon">✓</span>
          <span class="benefit-text">Exclusive features access</span>
        </div>
      </div>
    </div>

    <form class="premium-form" on:submit|preventDefault={submitRequest}>
      <div class="form-group">
        <label for="national-id" class="form-label">
          <span class="label-text">National ID Number</span>
          <span class="label-required">*</span>
        </label>
        <input
          id="national-id"
          type="text"
          class="form-input"
          placeholder="e.g., 327508XXXXXXXXXX"
          bind:value={nationalId}
          required
          disabled={isSubmitting}
        />
        <small class="form-hint"
          >Enter your official government-issued ID number</small
        >
      </div>

      <div class="form-group">
        <label for="reason" class="form-label">
          <span class="label-text">Reason for Request</span>
          <span class="label-required">*</span>
        </label>
        <textarea
          id="reason"
          class="form-textarea"
          rows="4"
          placeholder="Explain why you want to become a premium member..."
          bind:value={reason}
          required
          disabled={isSubmitting}
        ></textarea>
        <small class="form-hint"
          >Tell us about your contribution to the community</small
        >
      </div>

      <div class="form-group">
        <label for="photo-input" class="form-label">
          <span class="label-text">Upload Your Photo</span>
          <span class="label-required">*</span>
        </label>

        {#if photoPreview}
          <div class="photo-preview">
            <img src={photoPreview} alt="Photo preview" class="preview-image" />
            <button
              type="button"
              class="remove-photo-btn"
              on:click={removePhoto}
              disabled={isSubmitting}
              aria-label="Remove photo"
            >
              ×
            </button>
          </div>
        {:else}
          <div class="file-upload-area">
            <input
              id="photo-input"
              type="file"
              class="file-input"
              accept="image/*"
              on:change={handlePhotoChange}
              required
              disabled={isSubmitting}
            />
            <label for="photo-input" class="file-upload-label">
              <div class="upload-icon">📷</div>
              <div class="upload-text">
                <span class="upload-primary">Click to upload photo</span>
                <span class="upload-secondary">PNG, JPG, GIF up to 10MB</span>
              </div>
            </label>
          </div>
        {/if}

        <small class="form-hint"
          >Upload a clear photo of yourself for verification</small
        >
      </div>

      <button
        type="submit"
        class="submit-btn"
        disabled={isSubmitting ||
          !nationalId.trim() ||
          !reason.trim() ||
          !photo}
      >
        {#if isSubmitting}
          <span class="btn-spinner"></span>
          Submitting Request...
        {:else}
          <span class="btn-icon">💎</span>
          Submit Premium Request
        {/if}
      </button>
    </form>

    {#if errorMessage}
      <div class="message error-message" role="alert">
        <span class="message-icon">❌</span>
        <span class="message-text">{errorMessage}</span>
      </div>
    {/if}

    {#if successMessage}
      <div class="message success-message" role="alert">
        <span class="message-icon">✅</span>
        <span class="message-text">{successMessage}</span>
      </div>
    {/if}

    <div class="premium-footer">
      <p class="footer-note">
        <strong>Note:</strong> All premium requests are manually reviewed. Please
        ensure all information is accurate and complete.
      </p>
    </div>
  </div>
</div>

<style>
  .premium-container {
    width: 100%;
    max-width: 700px;
    margin: 0 auto;
    padding: 2rem 1rem;
    color: var(--text-primary);
    background: var(--bg-primary);
    min-height: 100vh;
  }

  .premium-content {
    background: var(--bg-secondary);
    border-radius: 1rem;
    border: 1px solid var(--border-color);
    overflow: hidden;
    box-shadow: 0 4px 24px rgba(0, 0, 0, 0.1);
  }

  .premium-header {
    text-align: center;
    padding: 2.5rem 2rem 1.5rem 2rem;
    background: linear-gradient(
      135deg,
      var(--accent-color) 0%,
      var(--accent-hover) 100%
    );
    color: white;
    position: relative;
  }

  .header-icon {
    font-size: 3rem;
    margin-bottom: 1rem;
    display: inline-block;
    animation: sparkle 2s ease-in-out infinite;
  }

  @keyframes sparkle {
    0%,
    100% {
      transform: scale(1);
    }
    50% {
      transform: scale(1.1);
    }
  }

  .premium-title {
    font-size: 2rem;
    font-weight: 700;
    margin: 0 0 0.75rem 0;
    color: white;
  }

  .premium-subtitle {
    font-size: 1.1rem;
    margin: 0;
    opacity: 0.95;
    line-height: 1.5;
  }

  .highlight {
    color: #ffd700;
    font-weight: 700;
  }

  .premium-benefits {
    padding: 2rem;
    border-bottom: 1px solid var(--border-color);
  }

  .benefits-title {
    font-size: 1.25rem;
    font-weight: 600;
    margin: 0 0 1.5rem 0;
    color: var(--text-primary);
  }

  .benefits-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 1rem;
  }

  .benefit-item {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem;
    background: var(--bg-tertiary);
    border-radius: 0.5rem;
    border: 1px solid var(--border-color);
  }

  .benefit-icon {
    width: 24px;
    height: 24px;
    background: var(--success-color);
    color: white;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 0.8rem;
    font-weight: bold;
    flex-shrink: 0;
  }

  .benefit-text {
    color: var(--text-primary);
    font-weight: 500;
  }

  .premium-form {
    padding: 2rem;
  }

  .form-group {
    margin-bottom: 1.5rem;
  }

  .form-label {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    margin-bottom: 0.5rem;
    font-weight: 600;
    color: var(--text-primary);
  }

  .label-required {
    color: var(--danger-color);
    font-weight: bold;
  }

  .form-input,
  .form-textarea {
    width: 100%;
    padding: 0.75rem 1rem;
    border-radius: 0.5rem;
    border: 1px solid var(--border-color);
    background: var(--bg-tertiary);
    color: var(--text-primary);
    font-size: 1rem;
    transition: all 0.2s;
    resize: vertical;
  }

  .form-input:focus,
  .form-textarea:focus {
    outline: none;
    border-color: var(--accent-color);
    box-shadow: 0 0 0 2px rgba(29, 161, 242, 0.2);
  }

  .form-input::placeholder,
  .form-textarea::placeholder {
    color: var(--text-secondary);
  }

  .form-input:disabled,
  .form-textarea:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .form-hint {
    display: block;
    margin-top: 0.5rem;
    font-size: 0.85rem;
    color: var(--text-secondary);
    line-height: 1.4;
  }

  .file-upload-area {
    position: relative;
  }

  .file-input {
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

  .file-upload-label {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 120px;
    padding: 1.5rem;
    border: 2px dashed var(--border-color);
    border-radius: 0.5rem;
    cursor: pointer;
    transition: all 0.2s;
    background: var(--bg-tertiary);
  }

  .file-upload-label:hover {
    border-color: var(--accent-color);
    background: var(--bg-primary);
  }

  .upload-icon {
    font-size: 2rem;
    margin-bottom: 0.75rem;
    opacity: 0.7;
  }

  .upload-text {
    text-align: center;
  }

  .upload-primary {
    display: block;
    font-weight: 600;
    color: var(--text-primary);
    margin-bottom: 0.25rem;
  }

  .upload-secondary {
    display: block;
    font-size: 0.85rem;
    color: var(--text-secondary);
  }

  .photo-preview {
    position: relative;
    display: inline-block;
    border-radius: 0.5rem;
    overflow: hidden;
    border: 1px solid var(--border-color);
  }

  .preview-image {
    width: 200px;
    height: 200px;
    object-fit: cover;
    display: block;
  }

  .remove-photo-btn {
    position: absolute;
    top: 0.5rem;
    right: 0.5rem;
    width: 32px;
    height: 32px;
    background: var(--danger-color);
    color: white;
    border: none;
    border-radius: 50%;
    cursor: pointer;
    font-size: 1.25rem;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.2s;
  }

  .remove-photo-btn:hover {
    background: var(--danger-hover);
    transform: scale(1.1);
  }

  .submit-btn {
    width: 100%;
    padding: 1rem 1.5rem;
    background: var(--accent-color);
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 1rem;
    font-weight: 700;
    cursor: pointer;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
  }

  .submit-btn:hover:not(:disabled) {
    background: var(--accent-hover);
    transform: translateY(-1px);
  }

  .submit-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
    transform: none;
  }

  .btn-icon {
    font-size: 1.1rem;
  }

  .btn-spinner {
    width: 20px;
    height: 20px;
    border: 2px solid transparent;
    border-top: 2px solid currentColor;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .message {
    margin-top: 1.5rem;
    padding: 1rem 1.25rem;
    border-radius: 0.5rem;
    display: flex;
    align-items: center;
    gap: 0.75rem;
    font-weight: 500;
  }

  .error-message {
    background: rgba(231, 76, 60, 0.1);
    color: var(--danger-color);
    border: 1px solid var(--danger-color);
  }

  .success-message {
    background: rgba(46, 204, 113, 0.1);
    color: var(--success-color);
    border: 1px solid var(--success-color);
  }

  .message-icon {
    font-size: 1.2rem;
    flex-shrink: 0;
  }

  .message-text {
    line-height: 1.5;
  }

  .premium-footer {
    padding: 1.5rem 2rem;
    background: var(--bg-tertiary);
    border-top: 1px solid var(--border-color);
  }

  .footer-note {
    margin: 0;
    font-size: 0.9rem;
    color: var(--text-secondary);
    line-height: 1.5;
    text-align: center;
  }

  .footer-note strong {
    color: var(--text-primary);
  }

  @media (max-width: 768px) {
    .premium-container {
      padding: 1rem 0.5rem;
    }

    .premium-header {
      padding: 2rem 1.5rem 1.5rem 1.5rem;
    }

    .premium-title {
      font-size: 1.75rem;
    }

    .premium-subtitle {
      font-size: 1rem;
    }

    .premium-benefits,
    .premium-form,
    .premium-footer {
      padding: 1.5rem;
    }

    .benefits-grid {
      grid-template-columns: 1fr;
    }

    .form-group {
      margin-bottom: 1.25rem;
    }

    .preview-image {
      width: 150px;
      height: 150px;
    }
  }

  @media (max-width: 480px) {
    .premium-container {
      padding: 0.5rem;
    }

    .header-icon {
      font-size: 2.5rem;
    }

    .premium-title {
      font-size: 1.5rem;
    }

    .premium-benefits,
    .premium-form,
    .premium-footer {
      padding: 1rem;
    }

    .file-upload-label {
      min-height: 100px;
      padding: 1rem;
    }

    .upload-icon {
      font-size: 1.5rem;
    }

    .preview-image {
      width: 120px;
      height: 120px;
    }
  }
</style>
