<script lang="ts">
  import { onMount, createEventDispatcher } from "svelte";
  import { userSession } from "../store/userSession";
  import { get } from "svelte/store";
  import axios from "axios";
  import { uploadFile } from "../libs/upload";
  import { restoreSession } from "../utils/restoreSession";
  import { push } from "svelte-spa-router";

  const dispatch = createEventDispatcher<{
    close: void;
  }>();

  // State untuk form fields
  let name = "";
  let username = "";
  let email = "";
  let currentPassword = "";
  let newPassword = "";
  let confirmPassword = "";
  let gender = "";
  let month = "";
  let day = "";
  let year = "";
  let bio = "";

  // State untuk file dan preview gambar
  let profilePictureFile: File | null = null;
  let bannerFile: File | null = null;
  let profilePicturePreview: string | ArrayBuffer | null = "";
  let bannerPreview: string | ArrayBuffer | null = "";

  // State untuk error validasi dan API
  let nameError = "";
  let usernameError = "";
  let emailError = "";
  let currentPasswordError = "";
  let newPasswordError = "";
  let confirmPasswordError = "";
  let genderError = "";
  let dobError = "";
  let generalApiError = "";

  let isLoading = false;

  // Prefill data saat komponen dimuat
  onMount(() => {
    const u = get(userSession);
    if (u && u.isLoggedIn) {
      name = u.name || "";
      username = u.username || "";
      email = u.email || "";
      gender = u.gender || "";
      bio = u.bio || "";
      profilePicturePreview = u.profile_picture_url || "";
      bannerPreview = u.banner_url || "";

      if (u.date_of_birth) {
        const [y, m, d] = u.date_of_birth.split("-");
        year = y;
        month = m.padStart(2, "0");
        day = d.padStart(2, "0");
      }
    }
  });

  // --- VALIDATION LOGIC ---
  function validateName() {
    nameError = /^[A-Za-z\s]{4,}$/.test(name)
      ? ""
      : name
        ? "Min 4 letters, only alphabets and spaces."
        : "";
    return !nameError;
  }
  function validateUsername() {
    usernameError = /^[a-zA-Z0-9_]{3,20}$/.test(username)
      ? ""
      : username
        ? "3-20 chars, letters, numbers, underscores."
        : "";
    return !usernameError;
  }
  function validateEmail() {
    emailError = /^[^\s@]+@[^\s@]+\.[a-zA-Z]{2,}$/.test(email)
      ? ""
      : email
        ? "Invalid email format."
        : "";
    return !emailError;
  }

  function validateCurrentPassword() {
    currentPasswordError = "";
    if (newPassword && !currentPassword) {
      currentPasswordError = "Current password is required to set a new one.";
      return false;
    }
    return true;
  }

  function validateNewPassword() {
    newPasswordError = "";
    if (!newPassword) return true;
    if (newPassword.length < 8) {
      newPasswordError = "Min 8 chars.";
      return false;
    }
    if (!/[A-Z]/.test(newPassword)) {
      newPasswordError = "Must have uppercase.";
      return false;
    }
    if (!/[a-z]/.test(newPassword)) {
      newPasswordError = "Must have lowercase.";
      return false;
    }
    if (!/[0-9]/.test(newPassword)) {
      newPasswordError = "Must have number.";
      return false;
    }
    if (!/[^A-Za-z0-9]/.test(newPassword)) {
      newPasswordError = "Must have special char.";
      return false;
    }
    return true;
  }

  function validateConfirmPassword() {
    confirmPasswordError = "";
    if (!newPassword) return true;
    if (newPassword && !confirmPassword) {
      confirmPasswordError = "Please confirm new password.";
      return false;
    }
    if (newPassword !== confirmPassword) {
      confirmPasswordError = "New passwords do not match.";
      return false;
    }
    return true;
  }

  function validateGender() {
    genderError = gender ? "" : "Please select your gender.";
    return !genderError;
  }
  function validateDOB() {
    dobError = "";
    if (!month || !day || !year) return true;
    const dobDate = new Date(`${year}-${month}-${day}`);
    if (isNaN(dobDate.getTime())) {
      dobError = "Invalid date.";
      return false;
    }
    const today = new Date();
    let age = today.getFullYear() - dobDate.getFullYear();
    const m = today.getMonth() - dobDate.getMonth();
    if (m < 0 || (m === 0 && today.getDate() < dobDate.getDate())) age--;
    if (age < 13) {
      dobError = "You must be at least 13 years old.";
      return false;
    }
    return true;
  }

  function runAllValidations(): boolean {
    const vName = validateName();
    const vUsername = validateUsername();
    const vEmail = validateEmail();
    const vCurrentPwd = validateCurrentPassword();
    const vNewPwd = validateNewPassword();
    const vConfirmPwd = validateConfirmPassword();
    const vGender = validateGender();
    const vDob = validateDOB();
    return (
      vName &&
      vUsername &&
      vEmail &&
      vCurrentPwd &&
      vNewPwd &&
      vConfirmPwd &&
      vGender &&
      vDob
    );
  }

  // --- FILE UPLOAD HANDLERS ---
  async function handleProfilePictureUpload(event: Event) {
    const target = event.target as HTMLInputElement;
    if (target.files && target.files[0]) {
      profilePictureFile = target.files[0];
      const reader = new FileReader();
      reader.onload = (e) => {
        profilePicturePreview = e.target?.result || null;
      };
      reader.readAsDataURL(profilePictureFile);
    } else {
      profilePictureFile = null;
      profilePicturePreview = get(userSession).profile_picture_url || "";
    }
  }

  async function handleBannerUpload(event: Event) {
    const target = event.target as HTMLInputElement;
    if (target.files && target.files[0]) {
      bannerFile = target.files[0];
      const reader = new FileReader();
      reader.onload = (e) => {
        bannerPreview = e.target?.result || null;
      };
      reader.readAsDataURL(bannerFile);
    } else {
      bannerFile = null;
      bannerPreview = get(userSession).banner_url || "";
    }
  }

  // --- SAVE LOGIC ---
  async function handleSave() {
    generalApiError = "";
    if (!runAllValidations()) {
      alert("Please correct the errors in the form.");
      return;
    }

    isLoading = true;
    let finalProfilePictureUrl = get(userSession).profile_picture_url || "";
    let finalBannerUrl = get(userSession).banner_url || "";

    try {
      if (profilePictureFile) {
        const uploadedUrl = await uploadFile(
          profilePictureFile,
          "profile-pictures"
        );
        if (uploadedUrl) finalProfilePictureUrl = uploadedUrl;
        else throw new Error("Profile picture upload failed.");
      }
      if (bannerFile) {
        const uploadedUrl = await uploadFile(bannerFile, "banners");
        if (uploadedUrl) finalBannerUrl = uploadedUrl;
        else throw new Error("Banner upload failed.");
      }

      const formData = new FormData();
      formData.append("name", name);
      formData.append("username", username);
      formData.append("email", email);
      if (newPassword) {
        formData.append("current_password", currentPassword);
        formData.append("password", newPassword);
      }
      formData.append("gender", gender);
      if (year && month && day) {
        formData.append(
          "date_of_birth",
          `${year}-${month.padStart(2, "0")}-${day.padStart(2, "0")}`
        );
      } else {
        formData.append("date_of_birth", "");
      }
      formData.append("bio", bio);
      formData.append("profile_picture_url", finalProfilePictureUrl);
      formData.append("banner_url", finalBannerUrl);

      const response = await axios.patch(
        "http://localhost:8080/update-profile",
        formData,
        {
          headers: {
            Authorization: `Bearer ${localStorage.getItem("access_token") || ""}`,
          },
          timeout: 15000,
        }
      );

      if (response.data && response.data.message) {
        await restoreSession();

        if (response.data.email_changed_requires_relogin) {
          alert(
            "Profile updated. Your credentials changed. Please log in again."
          );
          localStorage.removeItem("access_token");
          localStorage.removeItem("refresh_token");
          localStorage.removeItem("user");
          userSession.set({ isLoggedIn: false });
          dispatch("close");
          push("/");
        } else {
          alert("Profile updated successfully!");
          dispatch("close");
        }
      } else {
        throw new Error(
          response.data.error || "Update failed with an unexpected response."
        );
      }
    } catch (error: any) {
      console.error("❌ Failed to update profile:", error);
      if (
        error.response &&
        error.response.data &&
        error.response.data.message
      ) {
        generalApiError = error.response.data.message;
      } else if (error.message) {
        generalApiError = error.message;
      } else {
        generalApiError = "An unexpected error occurred. Please try again.";
      }
    } finally {
      isLoading = false;
    }
  }

  function handleClose() {
    dispatch("close");
  }
</script>

<div class="overlay" on:click|self={handleClose}>
  <div class="modal" on:click|stopPropagation>
    <button class="close-btn" on:click={handleClose} aria-label="Close modal"
      >×</button
    >
    <h2>Edit Profile</h2>

    <form on:submit|preventDefault={handleSave} class="edit-profile-form">
      <div class="form-section">
        <label for="edit-name">Name</label>
        <input
          id="edit-name"
          class="input"
          placeholder="Name"
          bind:value={name}
          on:input={validateName}
          disabled={isLoading}
        />
        {#if nameError}<div class="error" role="alert">{nameError}</div>{/if}

        <label for="edit-username">Username</label>
        <input
          id="edit-username"
          class="input"
          placeholder="Username"
          bind:value={username}
          on:input={validateUsername}
          disabled={isLoading}
        />
        {#if usernameError}<div class="error" role="alert">
            {usernameError}
          </div>{/if}

        <label for="edit-email">Email</label>
        <input
          id="edit-email"
          type="email"
          class="input"
          placeholder="Email"
          bind:value={email}
          on:input={validateEmail}
          disabled={isLoading}
        />
        {#if emailError}<div class="error" role="alert">{emailError}</div>{/if}
      </div>

      <div class="form-section password-section">
        <h4>Change Password (optional)</h4>
        <label for="edit-current-password">Current Password</label>
        <input
          id="edit-current-password"
          type="password"
          class="input"
          placeholder="Enter current password to change"
          bind:value={currentPassword}
          on:input={validateCurrentPassword}
          disabled={isLoading}
        />
        {#if currentPasswordError}<div class="error" role="alert">
            {currentPasswordError}
          </div>{/if}

        <label for="edit-new-password">New Password</label>
        <input
          id="edit-new-password"
          type="password"
          class="input"
          placeholder="Enter new password"
          bind:value={newPassword}
          on:input={() => {
            validateNewPassword();
            validateConfirmPassword();
            validateCurrentPassword();
          }}
          disabled={isLoading}
        />
        {#if newPasswordError}<div class="error" role="alert">
            {newPasswordError}
          </div>{/if}

        <label for="edit-confirm-password">Confirm New Password</label>
        <input
          id="edit-confirm-password"
          type="password"
          class="input"
          placeholder="Confirm new password"
          bind:value={confirmPassword}
          on:input={validateConfirmPassword}
          disabled={isLoading}
        />
        {#if confirmPasswordError}<div class="error" role="alert">
            {confirmPasswordError}
          </div>{/if}
      </div>

      <div class="form-section">
        <label for="edit-gender">Gender</label>
        <select
          id="edit-gender"
          class="select"
          bind:value={gender}
          on:change={validateGender}
          disabled={isLoading}
        >
          <option value="">Select Gender</option>
          <option value="male">Male</option>
          <option value="female">Female</option>
        </select>
        {#if genderError}<div class="error" role="alert">
            {genderError}
          </div>{/if}

        <label>Date of Birth</label>
        <div class="dob-selects">
          <select
            class="select"
            bind:value={month}
            on:change={validateDOB}
            aria-label="Month of birth"
            disabled={isLoading}
          >
            <option value="">Month</option>
            {#each Array(12) as _, i}
              <option value={(i + 1).toString().padStart(2, "0")}
                >{(i + 1).toString().padStart(2, "0")}</option
              >
            {/each}
          </select>
          <select
            class="select"
            bind:value={day}
            on:change={validateDOB}
            aria-label="Day of birth"
            disabled={isLoading}
          >
            <option value="">Day</option>
            {#each Array(31) as _, i}
              <option value={(i + 1).toString().padStart(2, "0")}
                >{i + 1}</option
              >
            {/each}
          </select>
          <select
            class="select"
            bind:value={year}
            on:change={validateDOB}
            aria-label="Year of birth"
            disabled={isLoading}
          >
            <option value="">Year</option>
            {#each Array(100) as _, i}
              <option value={new Date().getFullYear() - i}
                >{new Date().getFullYear() - i}</option
              >
            {/each}
          </select>
        </div>
        {#if dobError}<div class="error" role="alert">{dobError}</div>{/if}

        <label for="edit-bio">Bio</label>
        <textarea
          id="edit-bio"
          class="input textarea"
          placeholder="Tell us about yourself"
          bind:value={bio}
          rows="3"
          disabled={isLoading}
        ></textarea>
      </div>

      <div class="form-section file-uploads">
        <label for="profile-pic-upload">Profile Picture</label>
        {#if profilePicturePreview}
          <img
            src={profilePicturePreview}
            alt="Profile preview"
            class="preview-img"
          />
        {/if}
        <input
          type="file"
          id="profile-pic-upload"
          class="input-file"
          accept="image/*"
          on:change={handleProfilePictureUpload}
          disabled={isLoading}
        />

        <label for="banner-upload">Banner Image</label>
        {#if bannerPreview}
          <img src={bannerPreview} alt="Banner preview" class="preview-img" />
        {/if}
        <input
          type="file"
          id="banner-upload"
          class="input-file"
          accept="image/*"
          on:change={handleBannerUpload}
          disabled={isLoading}
        />
      </div>

      {#if generalApiError}
        <div class="error general-api-error" role="alert">
          {generalApiError}
        </div>
      {/if}

      <button type="submit" class="btn save-btn" disabled={isLoading}>
        {#if isLoading}
          <span class="spinner"></span> Saving...
        {:else}
          Save Changes
        {/if}
      </button>
    </form>
  </div>
</div>

<style>
  .overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.7);
    backdrop-filter: blur(6px);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal {
    background: var(--bg-secondary);
    color: var(--text-primary);
    border-radius: 18px;
    padding: 2rem 2.5rem;
    width: 100%;
    max-width: 560px;
    box-shadow:
      0 0 0 1px var(--border-color),
      0 8px 32px rgba(0, 0, 0, 0.3);
    position: relative;
    font-family: "Segoe UI", Roboto, system-ui, sans-serif;
    overflow-y: auto;
    max-height: 90vh;
    animation: fadeIn 0.3s ease-out;
    border: 1px solid var(--border-color);
  }

  @keyframes fadeIn {
    from {
      transform: translateY(20px) scale(0.98);
      opacity: 0;
    }
    to {
      transform: translateY(0) scale(1);
      opacity: 1;
    }
  }

  .close-btn {
    position: absolute;
    top: 1rem;
    right: 1rem;
    font-size: 1.8rem;
    color: var(--text-secondary);
    border: none;
    background: transparent;
    cursor: pointer;
    transition: color 0.2s;
    padding: 0.5rem;
    line-height: 1;
    border-radius: 50%;
  }

  .close-btn:hover {
    color: var(--text-primary);
    background: var(--bg-tertiary);
  }

  h2 {
    font-size: 1.8rem;
    margin-bottom: 1.5rem;
    font-weight: 700;
    text-align: center;
    color: var(--text-primary);
  }

  .edit-profile-form {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
  }

  .form-section {
    padding-bottom: 1rem;
  }

  .form-section:last-child {
    border-bottom: none;
    padding-bottom: 0;
  }

  .password-section h4 {
    font-size: 0.9rem;
    color: var(--text-secondary);
    text-transform: uppercase;
    margin-bottom: 0.75rem;
    border-bottom: 1px solid var(--border-color);
    padding-bottom: 0.25rem;
    font-weight: 600;
  }

  label {
    font-size: 0.9rem;
    font-weight: 500;
    color: var(--text-primary);
    display: block;
    margin-bottom: 0.5rem;
  }

  .input,
  .select,
  .textarea {
    width: 100%;
    padding: 0.8rem 1rem;
    margin-bottom: 0.25rem;
    border-radius: 8px;
    border: 1px solid var(--border-color);
    background: var(--bg-tertiary);
    color: var(--text-primary);
    font-size: 0.95rem;
    transition: all 0.2s ease;
  }

  .input:focus,
  .select:focus,
  .textarea:focus {
    border-color: var(--accent-color);
    outline: none;
    background: var(--bg-primary);
    box-shadow: 0 0 0 3px rgba(29, 161, 242, 0.15);
  }

  .input::placeholder,
  .textarea::placeholder {
    color: var(--text-secondary);
  }

  .input:disabled,
  .select:disabled,
  .textarea:disabled {
    background-color: var(--bg-primary);
    opacity: 0.7;
    cursor: not-allowed;
  }

  .textarea {
    resize: vertical;
    min-height: 80px;
    font-family: inherit;
  }

  .dob-selects {
    display: flex;
    gap: 0.75rem;
  }

  .dob-selects select {
    flex: 1;
    margin-bottom: 0;
  }

  .file-uploads {
    margin-top: 0.5rem;
  }

  .input-file {
    padding: 0.4rem 0;
    margin-top: 0.25rem;
    margin-bottom: 0.5rem;
    background: transparent;
    color: var(--text-secondary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    font-size: 0.9rem;
    transition: border-color 0.2s;
  }

  .input-file:hover {
    border-color: var(--accent-color);
  }

  .input-file::file-selector-button {
    padding: 0.5rem 1rem;
    margin-right: 1rem;
    background-color: var(--bg-secondary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    border-radius: 6px;
    cursor: pointer;
    transition: all 0.2s;
    font-family: inherit;
  }

  .input-file::file-selector-button:hover {
    background-color: var(--bg-tertiary);
    border-color: var(--accent-color);
  }

  .preview-img {
    max-width: 100px;
    max-height: 100px;
    border-radius: 8px;
    margin-top: 0.5rem;
    margin-bottom: 0.5rem;
    object-fit: cover;
    border: 1px solid var(--border-color);
    background: var(--bg-tertiary);
  }

  .error {
    color: var(--danger-color);
    font-size: 0.8rem;
    margin-top: 0.25rem;
    margin-bottom: 0.75rem;
    font-weight: 500;
  }

  .general-api-error {
    text-align: center;
    background-color: rgba(231, 76, 60, 0.1);
    padding: 0.75rem;
    border-radius: 6px;
    margin-top: 1rem;
    margin-bottom: 0.5rem;
    border: 1px solid var(--danger-color);
  }

  .btn.save-btn {
    width: 100%;
    padding: 0.9rem;
    border-radius: 999px;
    background: var(--accent-color);
    color: white;
    font-weight: bold;
    font-size: 1rem;
    border: none;
    cursor: pointer;
    margin-top: 1.5rem;
    transition: all 0.2s ease;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .btn.save-btn:hover:not([disabled]) {
    background: var(--accent-hover);
    transform: translateY(-1px);
  }

  .btn.save-btn[disabled] {
    background-color: var(--text-secondary);
    opacity: 0.6;
    cursor: not-allowed;
  }

  .spinner {
    display: inline-block;
    width: 16px;
    height: 16px;
    border: 2px solid rgba(255, 255, 255, 0.3);
    border-top-color: white;
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
    margin-right: 0.5rem;
    vertical-align: middle;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  @media (max-width: 768px) {
    .modal {
      width: 95vw;
      max-width: none;
      margin: 1rem;
      padding: 1.5rem;
    }

    .dob-selects {
      flex-direction: column;
      gap: 0.5rem;
    }

    .preview-img {
      max-width: 80px;
      max-height: 80px;
    }

    h2 {
      font-size: 1.5rem;
    }
  }
</style>
