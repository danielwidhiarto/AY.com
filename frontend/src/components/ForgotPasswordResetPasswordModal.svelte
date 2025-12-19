<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import axiosInstance from "../libs/axios"; // Pastikan path ini benar
  export let email: string; // Diterima dari LandingPage (untuk dikirim ke API)

  const dispatch = createEventDispatcher<{
    close: void;
    previousStep: void;
    finish: void; // Event setelah password berhasil direset
  }>();

  let newPassword = "";
  let confirmPassword = "";

  let passwordError = "";
  let confirmPasswordError = "";
  let generalError = ""; // Untuk error dari API

  let isLoading = false;

  // Fungsi validasi password (mirip dengan di RegisterModal2 Anda)
  function validateNewPassword() {
    passwordError = "";
    if (!newPassword) {
      passwordError = "New password is required.";
      return false;
    }
    if (newPassword.length < 8) {
      passwordError = "Password must be at least 8 characters.";
      return false;
    }
    if (!/[A-Z]/.test(newPassword)) {
      passwordError = "Password must include at least one uppercase letter.";
      return false;
    }
    if (!/[a-z]/.test(newPassword)) {
      passwordError = "Password must include at least one lowercase letter.";
      return false;
    }
    if (!/[0-9]/.test(newPassword)) {
      passwordError = "Password must include at least one number.";
      return false;
    }
    if (!/[^A-Za-z0-9]/.test(newPassword)) {
      passwordError = "Password must include at least one special character.";
      return false;
    }
    return true;
  }

  function validateConfirmPassword() {
    confirmPasswordError = "";
    if (!confirmPassword) {
      confirmPasswordError = "Please confirm your new password.";
      return false;
    }
    if (newPassword !== confirmPassword) {
      confirmPasswordError = "Passwords do not match.";
      return false;
    }
    return true;
  }

  async function handleResetPassword() {
    generalError = "";
    const isNewPasswordValid = validateNewPassword();
    const isConfirmPasswordValid = validateConfirmPassword();

    if (!isNewPasswordValid || !isConfirmPasswordValid) {
      return;
    }

    isLoading = true;
    try {
      // Gunakan endpoint yang sesuai dengan backend
      const response = await axiosInstance.post("/forgot-password/reset", {
        email: email,
        new_password: newPassword,
        confirm_password: confirmPassword,
      });

      if (response.data.success) {
        dispatch("finish");
      } else {
        generalError = response.data.message || "Failed to reset password";
      }
    } catch (error: any) {
      console.error("Reset password error:", error);
      if (error.response?.data?.message) {
        generalError = error.response.data.message;
      } else {
        generalError = "Network error occurred";
      }
    } finally {
      isLoading = false;
    }
  }

  function handlePrevious() {
    dispatch("previousStep");
  }

  function handleClose() {
    dispatch("close");
  }
</script>

<div class="overlay" on:click|self={handleClose}>
  <div class="modal" on:click|stopPropagation>
    <div class="modal-header">
      <button class="back-btn" on:click={handlePrevious} aria-label="Go back"
        >←</button
      >
      <img src="/logo-dark.png" alt="AY Logo" class="logo-header" />
      <button class="close-btn" on:click={handleClose} aria-label="Close modal"
        >×</button
      >
    </div>
    <h2>Set Your New Password</h2>
    <p class="instruction">
      Create a new, strong password for your account associated with <strong
        >{email}</strong
      >.
    </p>

    <form on:submit|preventDefault={handleResetPassword}>
      <div class="form-field">
        <label for="new-password">New Password</label>
        <input
          type="password"
          id="new-password"
          class="input"
          placeholder="Enter new password"
          bind:value={newPassword}
          on:input={() => {
            validateNewPassword();
            if (confirmPassword) validateConfirmPassword();
          }}
          aria-describedby={passwordError ? "new-password-error" : undefined}
          required
        />
        {#if passwordError}
          <div class="error" id="new-password-error" role="alert">
            {passwordError}
          </div>
        {/if}
      </div>

      <div class="form-field">
        <label for="confirm-password">Confirm New Password</label>
        <input
          type="password"
          id="confirm-password"
          class="input"
          placeholder="Confirm new password"
          bind:value={confirmPassword}
          on:input={validateConfirmPassword}
          aria-describedby={confirmPasswordError
            ? "confirm-password-error"
            : undefined}
          required
        />
        {#if confirmPasswordError}
          <div class="error" id="confirm-password-error" role="alert">
            {confirmPasswordError}
          </div>
        {/if}
      </div>

      {#if generalError}
        <div class="error general-error" role="alert">{generalError}</div>
      {/if}

      <button
        type="submit"
        class="btn submit-btn"
        disabled={isLoading ||
          !newPassword ||
          !confirmPassword ||
          !!passwordError ||
          !!confirmPasswordError}
      >
        {#if isLoading}
          <span class="spinner"></span> Resetting Password...
        {:else}
          Reset Password
        {/if}
      </button>
    </form>
  </div>
</div>

<style>
  .overlay {
    position: fixed;
    inset: 0;
    background-color: rgba(0, 0, 0, 0.75);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal {
    background: #000;
    color: white;
    border-radius: 16px;
    padding: 1.5rem 2rem;
    width: 100%;
    max-width: 480px;
    font-family: "Segoe UI", Roboto, system-ui, sans-serif;
    box-shadow: 0 8px 30px rgba(0, 0, 0, 0.5);
    position: relative;
    text-align: left;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.5rem;
    min-height: 30px;
  }

  .back-btn,
  .close-btn {
    background: transparent;
    border: none;
    font-size: 1.75rem;
    color: #aaa;
    cursor: pointer;
    line-height: 1;
    padding: 0.25rem;
    width: 40px;
    height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .back-btn:hover,
  .close-btn:hover {
    color: white;
  }
  .logo-header {
    height: 28px;
    width: auto;
  }

  h2 {
    font-size: 1.6rem;
    font-weight: 700;
    text-align: center;
    margin-top: 0;
    margin-bottom: 0.25rem;
  }

  .instruction {
    font-size: 0.9rem;
    color: #bbb;
    text-align: center;
    margin-bottom: 1rem;
    line-height: 1.4;
  }
  .instruction strong {
    color: white;
  }

  .form-field {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
    margin-bottom: 0.75rem; /* Mengurangi sedikit margin bawah antar field */
  }

  .form-field label {
    font-size: 0.85rem;
    font-weight: 600;
    color: #ccc;
  }

  .input {
    width: 100%;
    padding: 0.8rem 1rem;
    border: 1px solid #333;
    border-radius: 6px;
    background: #1a1a1a;
    color: white;
    font-size: 1rem;
  }
  .input:focus {
    border-color: #1da1f2;
    outline: none;
    box-shadow: 0 0 0 2px rgba(29, 161, 242, 0.2);
  }

  .error {
    color: #ff4d4f;
    font-size: 0.8rem;
  }
  .general-error {
    /* Untuk error API */
    margin-top: 0.5rem;
    text-align: center;
    background-color: rgba(
      255,
      77,
      79,
      0.1
    ); /* Latar belakang soft untuk error umum */
    padding: 0.5rem;
    border-radius: 4px;
  }

  .btn.submit-btn {
    width: 100%;
    padding: 0.8rem;
    margin-top: 1rem; /* Margin atas sebelum tombol submit */
    border-radius: 999px;
    background: #1da1f2;
    color: white;
    font-weight: bold;
    font-size: 1rem;
    cursor: pointer;
    border: none;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s;
  }
  .btn.submit-btn:hover:not([disabled]) {
    background-color: #0c85d0;
  }
  .btn.submit-btn[disabled] {
    background-color: #105a8a;
    opacity: 0.7;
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
</style>
