<script lang="ts">
  import { createEventDispatcher } from "svelte";

  export let email: string;
  export let question: string;
  export let apiError: string = ""; // Prop untuk error API dari parent
  export let isLoading: boolean = false; // Prop untuk status loading dari parent

  const dispatch = createEventDispatcher<{
    close: void;
    previousStep: void;
    nextStep: { securityAnswer: string };
  }>();

  let securityAnswer = "";
  let answerError = ""; // Untuk validasi sisi client

  function validateAnswerLocally() {
    // Validasi ini hanya untuk feedback instan ke pengguna.
    // Error API akan ditangani secara terpisah oleh parent.
    if (!securityAnswer.trim()) {
      answerError = "Security answer is required.";
      return false;
    }
    answerError = ""; // Clear error client jika valid
    return true;
  }

  function handleNext() {
    // Pastikan validasi client lolos sebelum mengirim event.
    if (!validateAnswerLocally()) {
      return;
    }
    // `isLoading` dikontrol oleh parent yang melakukan API call.
    // Modal ini hanya mengirimkan event.
    dispatch("nextStep", { securityAnswer: securityAnswer.trim() });
  }

  function handlePrevious() {
    dispatch("previousStep");
  }

  function handleClose() {
    dispatch("close");
  }

  function handleInput() {
    // Saat pengguna mengetik, validasi client bisa berjalan.
    // Error API akan di-clear oleh LandingPage pada percobaan submit berikutnya.
    validateAnswerLocally();
  }
</script>

<div class="overlay" on:click|self={handleClose}>
  <div class="modal" on:click|stopPropagation>
    <div class="modal-header">
      <button
        class="back-btn"
        on:click={handlePrevious}
        aria-label="Go back"
        disabled={isLoading}>←</button
      >
      <img src="/logo-dark.png" alt="AY Logo" class="logo-header" />
      <button
        class="close-btn"
        on:click={handleClose}
        aria-label="Close modal"
        disabled={isLoading}>×</button
      >
    </div>
    <h2>Answer Your Security Question</h2>
    <p class="instruction">
      To continue, please answer the security question for your account
      associated with <strong>{email || "your email"}</strong>.
    </p>

    <form on:submit|preventDefault={handleNext}>
      <div class="form-field">
        <label for="security-question-display">Your Security Question:</label>
        <p id="security-question-display" class="question-text">
          {question || "Loading question..."}
        </p>
      </div>

      <div class="form-field">
        <label for="security-answer">Your Answer</label>
        <input
          type="text"
          id="security-answer"
          class="input"
          placeholder="Enter your answer"
          bind:value={securityAnswer}
          on:input={handleInput}
          aria-describedby={apiError
            ? "answer-error-api"
            : answerError
              ? "answer-error-client"
              : undefined}
          aria-invalid={!!apiError || !!answerError}
          required
          disabled={isLoading}
        />
        {#if apiError}
          <div class="error api-error" id="answer-error-api" role="alert">
            {apiError}
          </div>
        {/if}
        {#if answerError && !apiError}
          <div class="error" id="answer-error-client" role="alert">
            {answerError}
          </div>
        {/if}
      </div>

      <button
        type="submit"
        class="btn submit-btn"
        disabled={isLoading ||
          !securityAnswer ||
          (!!answerError && !apiError) ||
          !question}
      >
        {#if isLoading}
          <span class="spinner"></span> Verifying...
        {:else}
          Verify Answer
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
  .back-btn:hover:not([disabled]),
  .close-btn:hover:not([disabled]) {
    color: white;
  }
  .back-btn[disabled],
  .close-btn[disabled] {
    color: #555;
    cursor: not-allowed;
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
    margin-bottom: 1rem;
  }

  .form-field label {
    font-size: 0.85rem;
    font-weight: 600;
    color: #ccc;
  }

  .question-text {
    background-color: #1a1a1a;
    padding: 0.75rem 1rem;
    border-radius: 6px;
    font-size: 0.95rem;
    color: #e0e0e0;
    border: 1px solid #282828;
    line-height: 1.5;
    word-break: break-word;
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
    font-weight: 600;
  }

  .btn.submit-btn {
    width: 100%;
    padding: 0.8rem;
    margin-top: 0.5rem;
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
