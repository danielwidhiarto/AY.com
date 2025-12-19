<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  // PASTIKAN INI ADALAH INSTANCE AXIOS YANG SUDAH DIKONFIGURASI DENGAN BASEURL
  // Jika Anda punya file konfigurasi axios (misalnya di ../libs/axios), gunakan itu.
  // import axiosInstance from "../../libs/axios"; // Contoh jika pathnya seperti ini
  // Untuk sekarang, saya akan tetap menggunakan 'axios' sesuai kode Anda,
  // tapi jika API call tidak sampai ke backend (port 8080), ini perlu dicek.
  import axios from "axios";
  import { push } from "svelte-spa-router";
  import { userSession } from "../store/userSession";

  const dispatch = createEventDispatcher();

  export let onClose: () => void;

  let email = "";
  let password = "";
  let loginError = "";
  let isLoading = false;

  let captchaId = "";
  let captchaImage = "";
  let captchaAnswer = "";
  let captchaError = "";

  type User = {
    // Pastikan tipe User ini sesuai dengan respons backend Anda
    id: string;
    name: string;
    username: string;
    email: string;
    gender: string;
    date_of_birth: string;
    profile_picture_url: string;
    banner_url: string;
    security_question: string;
    subscribe_newsletter: boolean;
    bio: string;
    joined_at: string;
    role: string;
    is_banned: boolean;
    is_verified: boolean;
  };

  onMount(loadCaptcha);

  async function loadCaptcha() {
    try {
      captchaError = ""; // Hanya reset captchaError di sini
      // loginError = ""; // HAPUS BARIS INI DARI loadCaptcha()
      const res = await axios.get("http://localhost:8080/captcha"); // Pastikan URL ini benar
      captchaId = res.data.captcha_id;
      captchaImage = res.data.image_base64;
      captchaAnswer = "";
    } catch (err) {
      captchaError = "Failed to load captcha. Please try refreshing.";
      console.error("Captcha load error:", err);
    }
  }

  async function submitLogin() {
    loginError = ""; // Reset loginError di awal setiap percobaan login baru
    captchaError = ""; // Reset captchaError juga

    if (!email || !password) {
      loginError = "Email and password cannot be empty.";
      return;
    }
    if (!captchaAnswer) {
      captchaError = "Please enter the captcha.";
      return;
    }

    try {
      isLoading = true;
      const captchaRes = await axios.post(
        // Pastikan URL ini benar
        "http://localhost:8080/verify-captcha",
        {
          captcha_id: captchaId,
          value: captchaAnswer,
        }
      );

      if (!captchaRes.data.success) {
        captchaError =
          captchaRes.data.message || "Invalid captcha. Please try again.";
        await loadCaptcha();
        isLoading = false;
        return;
      }

      const response = await axios.post("http://localhost:8080/login", {
        // Pastikan URL ini benar
        email,
        password,
      });

      const {
        access_token,
        refresh_token,
        message,
        user,
      }: {
        access_token: string;
        refresh_token: string;
        message?: string;
        user: User;
      } = response.data;

      if (!user) {
        loginError =
          message ||
          "Login failed. Please check your credentials or verify your account.";
        // Jangan panggil loadCaptcha() di sini jika ingin error tetap tampil,
        // atau jika dipanggil, pastikan loadCaptcha() tidak clear loginError.
        // Karena kita sudah modifikasi loadCaptcha(), pemanggilan di sini aman untuk captcha.
        await loadCaptcha();
        isLoading = false;
        return;
      }

      if (user.is_banned) {
        loginError = "This account has been banned by an administrator.";
        await loadCaptcha();
        isLoading = false;
        return;
      }

      if (access_token && user) {
        localStorage.setItem("access_token", access_token);
        localStorage.setItem("refresh_token", refresh_token);
        localStorage.setItem(
          "user",
          JSON.stringify({
            id: parseInt(user.id, 10),
            name: user.name,
            username: user.username,
            email: user.email,
            profile_picture_url: user.profile_picture_url,
            role: user.role,
            is_verified: user.is_verified,
          })
        );

        userSession.set({
          isLoggedIn: true,
          id: parseInt(user.id, 10),
          name: user.name,
          username: user.username,
          email: user.email,
          gender: user.gender,
          date_of_birth: user.date_of_birth,
          profile_picture_url: user.profile_picture_url,
          banner_url: user.banner_url,
          security_question: user.security_question,
          subscribe_newsletter: user.subscribe_newsletter,
          bio: user.bio,
          joined_at: user.joined_at,
          role: user.role,
          is_banned: user.is_banned,
          is_verified: user.is_verified,
        });

        if (user.role === "admin") {
          push("/admin");
        } else {
          push("/home");
        }
        // onClose(); // Anda bisa memanggil onClose di sini jika redirect tidak langsung terjadi
        // atau jika Anda ingin modal ditutup bahkan sebelum redirect sempurna.
        // Umumnya, redirect sudah cukup.
      } else {
        // Kondisi ini mungkin jarang tercapai jika !user sudah ditangani di atas
        loginError = message || "Login failed. Please check your credentials.";
        await loadCaptcha();
      }
    } catch (err: any) {
      console.error("❌ Login error:", err);
      if (err.response && err.response.data && err.response.data.message) {
        loginError = err.response.data.message;
      } else if (err.message) {
        loginError = `Login failed: ${err.message}`;
      } else {
        loginError = "Login failed. An unexpected error occurred.";
      }
      // Panggil loadCaptcha setelah loginError di-set agar captcha di-refresh
      // tapi loginError tidak langsung hilang karena loadCaptcha sudah dimodifikasi.
      await loadCaptcha();
    } finally {
      isLoading = false;
    }
  }

  function handleOpenForgotPassword() {
    dispatch("openForgotPassword");
  }
</script>

<div class="overlay">
  <div class="modal">
    <button class="close-btn" on:click={onClose} aria-label="Close modal"
      >×</button
    >
    <img src="/logo-dark.png" alt="AY Logo" class="logo" />
    <h2>
      Sign in to <img src="/logo-dark.png" alt="" class="logo-inline" />
    </h2>

    <button type="button" class="google-btn">Sign in with Google (dummy)</button
    >
    <button type="button" class="apple-btn">Sign in with Apple (dummy)</button>

    <div class="or">or</div>

    <input
      type="text"
      class="input"
      placeholder="Email or username"
      bind:value={email}
      on:input={() => {
        loginError =
          ""; /* captchaError di-clear oleh on:input di field captcha */
      }}
      aria-label="Email or username"
      required
    />
    <input
      type="password"
      class="input"
      placeholder="Password"
      bind:value={password}
      on:input={() => {
        loginError = "";
      }}
      on:keydown={(e) => {
        if (
          e.key === "Enter" &&
          !isLoading &&
          email &&
          password &&
          captchaAnswer
        )
          submitLogin();
      }}
      aria-label="Password"
      required
    />

    {#if captchaImage}
      <img
        src={captchaImage}
        alt="CAPTCHA security challenge"
        style="margin-top: 0.5rem; display: block; margin-left: auto; margin-right: auto; border: 1px solid #333;"
      />
    {:else if !captchaError}
      <p class="captcha-loading">Loading captcha...</p>
    {/if}
    <input
      class="input"
      type="text"
      placeholder="Enter captcha text"
      bind:value={captchaAnswer}
      on:input={() => (captchaError = "")}
      on:keydown={(e) => {
        if (
          e.key === "Enter" &&
          !isLoading &&
          email &&
          password &&
          captchaAnswer
        )
          submitLogin();
      }}
      aria-label="Captcha answer"
      required
    />
    {#if captchaError}
      <div class="error" role="alert">{captchaError}</div>
    {/if}

    {#if loginError}
      <div class="error" role="alert">{loginError}</div>
    {/if}

    <button
      type="button"
      class="btn login-btn"
      on:click={submitLogin}
      disabled={isLoading || !email || !password || !captchaAnswer}
    >
      {#if isLoading}
        <span class="spinner"></span> Logging in...
      {:else}
        Login
      {/if}
    </button>

    <button type="button" class="link" on:click={handleOpenForgotPassword}>
      Forgot password?
    </button>
    <button type="button" class="link" on:click={onClose}>
      Don't have an account? <strong>Sign up</strong>
    </button>
  </div>
</div>

<style>
  /* ... (Style Anda yang sudah ada dari sebelumnya) ... */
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
    max-width: 420px;
    font-family: "Segoe UI", Roboto, system-ui, sans-serif;
    box-shadow: 0 8px 30px rgba(0, 0, 0, 0.5);
    position: relative;
    text-align: center;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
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
    width: 50px;
    height: auto;
    margin: 0 auto 0.5rem;
  }

  .logo-inline {
    height: 1em;
    vertical-align: baseline;
    margin-left: 0.25rem;
    display: inline-block;
  }

  h2 {
    font-size: 1.6rem;
    font-weight: 700;
    text-align: center;
    margin-bottom: 0.5rem;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.25rem;
  }

  .google-btn,
  .apple-btn {
    width: 100%;
    padding: 0.65rem;
    border-radius: 999px;
    border: 1px solid #555;
    font-weight: 600;
    cursor: pointer;
    font-size: 0.95rem;
    transition: background-color 0.2s;
  }

  .google-btn {
    background: white;
    color: black;
  }
  .google-btn:hover {
    background-color: #f0f0f0;
  }

  .apple-btn {
    background: #000;
    color: white;
    border: 1px solid #555;
  }
  .apple-btn:hover {
    background-color: #1a1a1a;
  }

  .or {
    text-align: center;
    color: #777;
    font-size: 0.8rem;
    margin: 0.25rem 0;
    position: relative;
    display: flex;
    align-items: center;
  }
  .or::before,
  .or::after {
    content: "";
    flex-grow: 1;
    background-color: #333;
    height: 1px;
    margin: 0 0.5rem;
  }

  .input {
    width: 100%;
    padding: 0.7rem 1rem;
    margin: 0.25rem 0;
    border: 1px solid #333;
    border-radius: 6px;
    background: #1a1a1a;
    color: white;
    font-size: 0.95rem;
  }
  .input:focus {
    border-color: #1da1f2;
    outline: none;
    box-shadow: 0 0 0 2px rgba(29, 161, 242, 0.2);
  }

  .captcha-loading {
    font-size: 0.85rem;
    color: #aaa;
    margin: 0.5rem 0;
  }

  .error {
    color: #ff4d4f;
    font-size: 0.8rem;
    text-align: left;
    margin-top: 0.1rem;
    margin-bottom: 0.25rem;
  }

  .btn.login-btn {
    width: 100%;
    padding: 0.7rem;
    margin-top: 0.75rem;
    margin-bottom: 0.5rem;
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
  .btn.login-btn:hover:not([disabled]) {
    background-color: #0c85d0;
  }

  .btn.login-btn[disabled] {
    background-color: #105a8a;
    opacity: 0.7;
    cursor: not-allowed;
  }

  .link {
    display: block;
    width: auto;
    margin: 0 auto;
    padding: 0.25rem 0.5rem;
    font-size: 0.85rem;
    color: #1da1f2;
    background: transparent;
    border: none;
    cursor: pointer;
    margin-top: 0.5rem;
  }

  .link:hover {
    text-decoration: underline;
  }
  .link strong {
    font-weight: 600;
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
