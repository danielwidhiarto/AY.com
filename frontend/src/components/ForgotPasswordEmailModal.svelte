<script lang="ts">
  import { createEventDispatcher } from "svelte";

  export let apiError: string = ""; // Prop untuk error dari API, dikontrol oleh parent
  export let isLoading: boolean = false; // Prop untuk status loading, dikontrol oleh parent

  const dispatch = createEventDispatcher<{
    close: void;
    nextStep: { email: string };
    // clearApiError: void; // Opsi jika ingin modal bisa clear error parent
  }>();

  let email = "";
  let emailError = ""; // Hanya untuk validasi sisi client

  function validateEmailLocally() {
    // Validasi ini hanya untuk feedback instan ke pengguna,
    // error API akan menimpa ini jika ada.
    if (!email.trim()) {
      emailError = "Email address is required.";
      return false;
    }
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    if (!emailRegex.test(email)) {
      emailError = "Please enter a valid email address.";
      return false;
    }
    emailError = ""; // Clear error client jika valid
    return true;
  }

  function handleNext() {
    console.log("handleNext called!"); // Tambahkan ini
    if (!validateEmailLocally()) {
      return;
    }
    dispatch("nextStep", { email: email.trim() });
  }

  function handleClose() {
    dispatch("close");
  }

  function handleInput() {
    validateEmailLocally();
    // Tambahkan debug log
    console.log("Debug - email:", email);
    console.log("Debug - emailError:", emailError);
    console.log("Debug - apiError:", apiError);
    console.log("Debug - isLoading:", isLoading);
  }
</script>

<div class="overlay" on:click|self={handleClose}>
  <div class="modal" on:click|stopPropagation>
    <button class="close-btn" on:click={handleClose} aria-label="Close modal"
      >×</button
    >
    <img src="/logo-dark.png" alt="AY Logo" class="logo" />
    <h2>Find Your Account</h2>
    <p class="instruction">
      Please enter your email address to search for your account.
    </p>

    <form on:submit|preventDefault={handleNext}>
      <div class="form-field">
        <label for="email-forgot">Email Address</label>
        <input
          type="email"
          id="email-forgot"
          class="input"
          placeholder="e.g., user@example.com"
          bind:value={email}
          on:input={handleInput}
          aria-describedby={apiError
            ? "email-error-api"
            : emailError
              ? "email-error-client"
              : undefined}
          aria-invalid={!!apiError || !!emailError}
          required
          disabled={isLoading}
        />
        {#if apiError}
          <div class="error api-error" id="email-error-api" role="alert">
            {apiError}
          </div>
        {/if}
        {#if emailError && !apiError}
          <div class="error" id="email-error-client" role="alert">
            {emailError}
          </div>
        {/if}
      </div>

      <button
        type="submit"
        class="btn submit-btn"
        disabled={isLoading || !email || (!!emailError && !apiError)}
      >
        {#if isLoading}
          <span class="spinner"></span> Sending...
        {:else}
          Next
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
    padding: 2rem 2.5rem;
    width: 100%;
    max-width: 450px;
    font-family: "Segoe UI", Roboto, system-ui, sans-serif;
    box-shadow: 0 8px 30px rgba(0, 0, 0, 0.5);
    position: relative;
    text-align: left;
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .close-btn {
    position: absolute;
    top: 1rem;
    right: 1rem;
    background: transparent;
    border: none;
    font-size: 1.75rem;
    color: #aaa;
    cursor: pointer;
    line-height: 1;
    padding: 0.25rem;
  }
  .close-btn:hover {
    color: white;
  }

  .logo {
    width: 48px;
    height: auto;
    margin: 0 auto 0.5rem;
    display: block;
  }

  h2 {
    font-size: 1.75rem;
    font-weight: 700;
    text-align: center;
    margin-bottom: 0.25rem;
  }

  .instruction {
    font-size: 0.9rem;
    color: #bbb;
    text-align: center;
    margin-bottom: 1rem;
  }

  .form-field {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    margin-bottom: 0.75rem;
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
  .input:disabled {
    background-color: #2a2a2a;
    cursor: not-allowed;
    opacity: 0.7;
  }

  .error {
    color: #ff4d4f;
    font-size: 0.8rem;
  }
  .error.api-error {
    /* Style khusus untuk error API jika mau */
    font-weight: 600; /* Misalnya dibuat lebih menonjol */
  }

  .btn.submit-btn {
    width: 100%;
    padding: 0.8rem;
    margin-top: 1rem;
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
