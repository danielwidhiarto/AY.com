<script lang="ts">
  import axios from "axios";
  import { onMount, createEventDispatcher } from "svelte";
  import { registerData } from "../store/registerData";
  import { get } from "svelte/store";
  import { uploadFile } from "../libs/upload";

  const dispatch = createEventDispatcher();

  let code = "";
  let captchaId = "";
  let captchaImage = "";
  let captchaAnswer = "";
  let captchaError = "";
  let successMessage = "";
  let errorMessage = "";
  let loading = false;

  let canResend = true;
  let countdown = 0;
  let interval: ReturnType<typeof setInterval> | null = null;

  onMount(async () => {
    await loadCaptcha();
  });

  async function loadCaptcha() {
    try {
      const res = await axios.get("http://localhost:8080/captcha");
      captchaId = res.data.captcha_id;
      captchaImage = res.data.image_base64;
      captchaAnswer = "";
      captchaError = "";
    } catch (err) {
      captchaError = "Failed to load captcha";
    }
  }
  async function verifyCaptchaAndSendOTP() {
    if (!captchaAnswer) return;

    try {
      const res = await axios.post("http://localhost:8080/verify-captcha", {
        captcha_id: captchaId,
        value: captchaAnswer,
      });

      if (!res.data.success) {
        captchaError = res.data.message || "Invalid captcha";
        await loadCaptcha(); // refresh captcha if wrong
        return;
      }

      // ✅ CAPTCHA valid → kirim OTP
      await axios.post("http://localhost:8080/send-verification-code", {
        email: get(registerData).email,
      });

      successMessage = "OTP sent!";
      startCountdown(30);
    } catch (err) {
      captchaError = "Failed to verify captcha or send OTP";
      console.error(err);
    }
  }

  async function submitCode() {
    try {
      loading = true;
      errorMessage = "";
      successMessage = "";

      const verifyResponse = await axios.post(
        "http://localhost:8080/verify-code",
        {
          email: get(registerData).email,
          code: code,
        }
      );

      if (verifyResponse.data.success) {
        successMessage = "Verification successful!";
        const data = get(registerData);

        let profilePictureUrl = "";
        let bannerUrl = "";

        if (data.profilePicture instanceof File) {
          profilePictureUrl =
            (await uploadFile(data.profilePicture, "profile-pictures")) || "";
        }
        if (data.banner instanceof File) {
          bannerUrl = (await uploadFile(data.banner, "banners")) || "";
        }

        const dob = `${data.year}-${String(data.month).padStart(2, "0")}-${String(data.day).padStart(2, "0")}`;

        const payload = {
          username: data.username,
          name: data.name,
          email: data.email,
          password: data.password,
          gender: data.gender,
          date_of_birth: dob,
          profile_picture_url: profilePictureUrl,
          banner_url: bannerUrl,
          security_question: data.securityQuestion,
          security_answer: data.securityAnswer,
          subscribe_newsletter: data.subscribeNewsletter || false,
        };

        const registerResponse = await axios.post(
          "http://localhost:8080/register",
          payload,
          {
            headers: { "Content-Type": "application/json" },
          }
        );

        if (
          registerResponse.data.message?.includes("already registered") ||
          registerResponse.data.message?.includes("already taken")
        ) {
          errorMessage = registerResponse.data.message;
          return;
        }

        setTimeout(() => {
          dispatch("close");
          dispatch("goToLogin");
          resetRegisterData();
        }, 1500);
      } else {
        errorMessage = verifyResponse.data.message || "Verification failed.";
      }
    } catch (error) {
      console.error("Error:", error);
      errorMessage = "Something went wrong!";
    } finally {
      loading = false;
    }
  }

  async function resendCode() {
    if (!canResend) return;
    try {
      await axios.post("http://localhost:8080/send-verification-code", {
        email: get(registerData).email,
      });
      successMessage = "Verification code resent successfully!";
      startCountdown(30);
    } catch (error) {
      console.error("Failed to resend code:", error);
      errorMessage = "Failed to resend code.";
    }
  }

  function startCountdown(seconds: number) {
    canResend = false;
    countdown = seconds;
    if (interval) clearInterval(interval);
    interval = setInterval(() => {
      countdown--;
      if (countdown <= 0) {
        canResend = true;
        clearInterval(interval!);
        interval = null;
      }
    }, 1000);
  }

  function resetRegisterData() {
    registerData.set({});
  }
</script>

<div class="overlay">
  <div class="modal">
    <h2>Verify Your Email</h2>
    <button class="close-btn" on:click={() => dispatch("close")}>×</button>

    <img src={captchaImage} alt="CAPTCHA" />
    <input
      type="text"
      placeholder="Enter captcha"
      class="input"
      bind:value={captchaAnswer}
    />
    {#if captchaError}
      <div class="captcha-error">{captchaError}</div>
    {/if}
    <button
      type="button"
      class="btn"
      on:click={verifyCaptchaAndSendOTP}
      disabled={!captchaAnswer}
    >
      Verify Captcha & Send OTP
    </button>

    <input
      type="text"
      placeholder="Enter verification code"
      bind:value={code}
      maxlength="6"
      class="input"
    />

    {#if errorMessage}
      <div class="code-error">{errorMessage}</div>
    {/if}

    {#if successMessage}
      <div class="success">{successMessage}</div>
    {/if}

    <button
      type="button"
      class="btn"
      on:click={submitCode}
      disabled={code.length !== 6 || loading}
    >
      {#if loading}
        Loading...
      {:else}
        Verify
      {/if}
    </button>

    <button
      type="button"
      class="btn"
      on:click={resendCode}
      disabled={!canResend || loading || !captchaId}
    >
      {#if canResend}
        Resend Code
      {:else}
        Resend in {countdown}s
      {/if}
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
    text-align: center;
  }
  .input {
    width: 100%;
    padding: 0.75rem;
    margin: 0.5rem 0;
    border-radius: 8px;
    background: #111;
    color: white;
    border: 1px solid #333;
    font-size: 1rem;
  }
  .btn {
    width: 100%;
    padding: 0.75rem;
    margin-top: 1rem;
    border-radius: 999px;
    background: #1da1f2;
    color: white;
    font-weight: bold;
    font-size: 1rem;
    cursor: pointer;
    border: none;
  }
  .btn[disabled] {
    opacity: 0.6;
    cursor: not-allowed;
  }
  .error {
    color: red;
    margin-top: 0.5rem;
  }
  .success {
    color: green;
    margin-top: 0.5rem;
  }

  .captcha-error {
    color: #ff6b6b;
    font-size: 0.85rem;
    margin-top: -0.3rem;
    margin-bottom: 0.5rem;
    text-align: left;
  }

  .code-error {
    color: #ff6b6b;
    font-size: 0.85rem;
    margin-top: -0.3rem;
    margin-bottom: 0.5rem;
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
</style>
