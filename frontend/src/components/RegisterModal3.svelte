<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import type { RegisterStep3Data } from "../../types/register";

  const dispatch = createEventDispatcher<{
    nextStep: CustomEvent<RegisterStep3Data>;
    previousStep: CustomEvent<void>;
  }>();

  let profilePicture: File | null = null;
  let banner: File | null = null;
  let securityQuestion = "";
  let securityAnswer = "";
  let subscribeNewsletter = false;

  const securityQuestions = [
    "What was the name of your first pet?",
    "What city were you born in?",
    "What is your favorite video game?",
    "What was the name of your first school?",
    "What was your childhood nickname?",
  ];

  const isFormValid = () =>
    profilePicture && banner && securityQuestion && securityAnswer;

  function handleProfileUpload(event: Event) {
    const files = (event.target as HTMLInputElement).files;
    if (files && files.length > 0) {
      profilePicture = files[0];
    }
  }

  function handleBannerUpload(event: Event) {
    const files = (event.target as HTMLInputElement).files;
    if (files && files.length > 0) {
      banner = files[0];
    }
  }

  function goToNextStep() {
    if (!isFormValid()) return;

    dispatch("nextStep", {
      profilePicture,
      banner,
      securityQuestion,
      securityAnswer,
      subscribeNewsletter,
    });
  }
</script>

<div class="overlay">
  <div class="modal">
    <button class="close-btn" on:click={() => dispatch("previousStep")}
      >←</button
    >
    <img src="/logo-dark.png" alt="AY Logo" class="logo" />
    <h2>Personalize your profile</h2>

    <label>Upload Profile Picture</label>
    <input
      type="file"
      accept="image/*"
      on:change={handleProfileUpload}
      class="input"
    />
    {#if !profilePicture}
      <div class="error">Profile picture is required.</div>
    {/if}

    <label>Upload Banner</label>
    <input
      type="file"
      accept="image/*"
      on:change={handleBannerUpload}
      class="input"
    />
    {#if !banner}
      <div class="error">Banner is required.</div>
    {/if}

    <label>Security Question</label>
    <select bind:value={securityQuestion} class="select">
      <option disabled value="">Select a question</option>
      {#each securityQuestions as question}
        <option value={question}>{question}</option>
      {/each}
    </select>
    {#if !securityQuestion}
      <div class="error">Please select a security question.</div>
    {/if}

    <input
      type="text"
      placeholder="Your Answer"
      bind:value={securityAnswer}
      class="input"
    />
    {#if !securityAnswer}
      <div class="error">Please provide an answer.</div>
    {/if}

    <label class="checkbox">
      <input type="checkbox" bind:checked={subscribeNewsletter} />
      Subscribe to newsletters
    </label>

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

  .checkbox {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin: 1rem 0;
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
