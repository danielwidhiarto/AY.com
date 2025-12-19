<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import type { RegisterStep2Data } from "../../types/register";

  const dispatch = createEventDispatcher<{
    nextStep: CustomEvent<RegisterStep2Data>;
  }>();

  let password = "";
  let confirmPassword = "";
  let gender = "";

  let passwordError = "";
  let confirmPasswordError = "";
  let genderError = "";

  // Validation auto jalan kalau value berubah
  $: passwordError = validatePassword(password);
  $: confirmPasswordError =
    confirmPassword && password !== confirmPassword
      ? "Passwords do not match."
      : "";
  $: genderError = gender ? "" : "Please select your gender.";

  function validatePassword(pw: string) {
    if (!pw) return "";

    const lengthValid = pw.length >= 8;
    const hasUpper = /[A-Z]/.test(pw);
    const hasLower = /[a-z]/.test(pw);
    const hasNumber = /[0-9]/.test(pw);
    const hasSpecial = /[^A-Za-z0-9]/.test(pw);

    if (!lengthValid) return "Password must be at least 8 characters.";
    if (!hasUpper)
      return "Password must include at least one uppercase letter.";
    if (!hasLower)
      return "Password must include at least one lowercase letter.";
    if (!hasNumber) return "Password must include at least one number.";
    if (!hasSpecial)
      return "Password must include at least one special character.";
    return "";
  }

  const isFormValid = () =>
    !passwordError &&
    !confirmPasswordError &&
    !genderError &&
    password &&
    confirmPassword &&
    gender;

  function goToNextStep() {
    if (!isFormValid()) return;

    dispatch("nextStep", {
      password,
      gender,
    });
  }
</script>

<div class="overlay">
  <div class="modal">
    <button class="close-btn" on:click={() => dispatch("previousStep")}
      >←</button
    >
    <img src="/logo-dark.png" alt="AY Logo" class="logo" />
    <h2>Set up your security</h2>

    <input
      type="password"
      class="input"
      placeholder="Password"
      bind:value={password}
    />
    {#if passwordError}
      <div class="error">{passwordError}</div>
    {/if}

    <input
      type="password"
      class="input"
      placeholder="Confirm Password"
      bind:value={confirmPassword}
    />
    {#if confirmPasswordError}
      <div class="error">{confirmPasswordError}</div>
    {/if}

    <select class="select" bind:value={gender}>
      <option disabled value="">Select Gender</option>
      <option value="male">Male</option>
      <option value="female">Female</option>
    </select>
    {#if genderError}
      <div class="error">{genderError}</div>
    {/if}

    <button
      type="button"
      class="btn"
      on:click={goToNextStep}
      disabled={!isFormValid()}
    >
      Next
    </button>
  </div>
</div>

<style>
  .overlay {
    position: fixed;
    inset: 0;
    background-color: rgba(0, 0, 0, 0.7);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 999;
  }

  .modal {
    background: #000;
    color: white;
    border-radius: 16px;
    padding: 2rem;
    width: 100%;
    max-width: 480px;
    font-family: "Segoe UI", Roboto, sans-serif;
    box-shadow: 0 0 30px rgba(0, 0, 0, 0.6);
    position: relative;
    text-align: left;
  }

  .close-btn {
    position: absolute;
    top: 1rem;
    left: 1rem;
    background: transparent;
    border: none;
    font-size: 1.5rem;
    color: white;
    cursor: pointer;
  }

  .logo {
    display: block;
    width: 48px;
    height: auto;
    margin: 0 auto 1rem;
  }

  h2 {
    font-size: 1.75rem;
    font-weight: bold;
    text-align: center;
    margin-bottom: 1rem;
  }

  .input,
  .select {
    width: 100%;
    padding: 0.75rem;
    margin: 0.5rem 0;
    border: 1px solid #333;
    border-radius: 8px;
    background: #111;
    color: white;
    font-size: 1rem;
  }

  .btn {
    width: 100%;
    padding: 0.75rem;
    margin: 1.5rem 0 0.5rem;
    border-radius: 999px;
    background: #1da1f2;
    color: white;
    font-weight: bold;
    font-size: 1rem;
    cursor: pointer;
    border: none;
    text-align: center;
    transition: background 0.2s;
  }

  .btn[disabled] {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .error {
    color: #e74c3c;
    font-size: 0.85rem;
    margin-top: 0.25rem;
  }
</style>
