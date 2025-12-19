<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import type { RegisterStep1Data } from "../types/register";

  const dispatch = createEventDispatcher<{
    nextStep: CustomEvent<RegisterStep1Data>;
  }>();

  export let onClose: () => void;

  let name = "";
  let email = "";
  let month = "";
  let day = "";
  let year = "";

  // variabel untuk simpan pesan error
  let nameError = "";
  let emailError = "";
  let dobError = "";

  // validasi nama
  $: nameError = /^[A-Za-z\s]{4,}$/.test(name)
    ? ""
    : name.length === 0
      ? ""
      : "Name must be at least 4 letters and contain only alphabets.";

  // validasi email
  $: emailError = /^[^\s@]+@[^\s@]+\.[a-zA-Z]{2,}$/.test(email)
    ? ""
    : email.length === 0
      ? ""
      : "Invalid email format. Must be like: example@domain.com";

  let username = "";
  let usernameError = "";

  $: usernameError = /^[a-zA-Z0-9_]{3,20}$/.test(username)
    ? ""
    : username.length === 0
      ? ""
      : "Username must be 3-20 characters, only letters, numbers, and underscores.";

  // validasi DOB & umur
  $: {
    if (!month || !day || !year) {
      dobError = "";
    } else {
      const dob = new Date(`${year}-${month}-${day}`);
      const today = new Date();
      let age = today.getFullYear() - dob.getFullYear();
      const m = today.getMonth() - dob.getMonth();
      if (m < 0 || (m === 0 && today.getDate() < dob.getDate())) {
        age--;
      }
      dobError =
        age < 13 ? "You must be at least 13 years old to register." : "";
    }
  }

  // helper untuk cek overall valid
  const isFormValid = () =>
    !nameError &&
    !emailError &&
    !dobError &&
    name &&
    email &&
    month &&
    day &&
    year;

  function goToNextStep() {
    if (!isFormValid()) return;

    dispatch("nextStep", {
      name,
      username,
      email,
      month,
      day,
      year,
    });
  }
</script>

<div class="overlay">
  <div class="modal">
    <button class="close-btn" on:click={onClose}>×</button>
    <img src="/logo-dark.png" alt="AY Logo" class="logo" />
    <h2>Create your account</h2>

    <input type="text" class="input" placeholder="Name" bind:value={name} />
    {#if nameError}
      <div class="error">{nameError}</div>
    {/if}

    <input
      type="text"
      class="input"
      placeholder="Username"
      bind:value={username}
    />
    {#if usernameError}
      <div class="error">{usernameError}</div>
    {/if}

    <input type="email" class="input" placeholder="Email" bind:value={email} />
    {#if emailError}
      <div class="error">{emailError}</div>
    {/if}

    <div class="dob-group">
      <div class="dob-label">Date of birth</div>
      <div class="dob-note">
        This will not be shown publicly. Confirm your own age, even if this
        account is for a business, a pet, or something else.
      </div>
      <div class="dob-selects">
        <select class="select" bind:value={month}>
          <option disabled value="">Month</option>
          {#each Array(12) as _, i}
            <option value={(i + 1).toString().padStart(2, "0")}>
              {(i + 1).toString().padStart(2, "0")}
            </option>
          {/each}
        </select>

        <select class="select select-day" bind:value={day}>
          <option disabled value="">Day</option>
          {#each Array(31) as _, i}
            <option value={(i + 1).toString()}>
              {i + 1}
            </option>
          {/each}
        </select>

        <select class="select select-year" bind:value={year}>
          <option disabled value="">Year</option>
          {#each Array(100) as _, i}
            <option value={new Date().getFullYear() - i}>
              {new Date().getFullYear() - i}
            </option>
          {/each}
        </select>
      </div>
      {#if month && day && year && dobError}
        <div class="error">{dobError}</div>
      {/if}
    </div>

    <button
      type="button"
      class="btn"
      on:click={goToNextStep}
      disabled={!isFormValid()}
    >
      Next
    </button>

    <button type="button" class="link" on:click={onClose}>
      Already have an account? <strong>Sign in</strong>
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
    right: 1rem;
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

  .dob-group {
    margin: 1rem 0;
  }

  .dob-label {
    font-size: 0.9rem;
    margin-bottom: 0.25rem;
    font-weight: 600;
  }

  .dob-note {
    font-size: 0.75rem;
    color: gray;
    margin-bottom: 0.5rem;
  }

  .dob-selects {
    display: flex;
    gap: 0.5rem;
  }

  .select-day,
  .select-year {
    width: 20%;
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

  .btn:hover {
    background: #0d8de3;
  }

  .link {
    display: block;
    width: 100%;
    text-align: center;
    font-size: 0.9rem;
    margin-top: 1rem;
    color: #1da1f2;
    background: transparent;
    border: none;
    cursor: pointer;
  }

  .link:hover {
    text-decoration: underline;
  }

  .error {
    color: #e74c3c;
    font-size: 0.85rem;
    margin-top: 0.25rem;
  }

  .btn[disabled] {
    opacity: 0.6;
    cursor: not-allowed;
  }
</style>
