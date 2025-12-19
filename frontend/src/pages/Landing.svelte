<script lang="ts">
  import { onMount, tick } from "svelte";
  import { push } from "svelte-spa-router";
  import { userSession, type UserSession } from "../store/userSession"; // Pastikan UserSession di-export jika digunakan untuk type casting
  import { forgotPasswordData } from "../store/forgotPasswordData";
  import { GOOGLE_CLIENT_ID } from "../libs/google"; // Path ke konfigurasi Client ID Anda

  import LoginModal from "../components/LoginModal.svelte";
  import RegisterModal1 from "../components/RegisterModal1.svelte";
  import RegisterModal2 from "../components/RegisterModal2.svelte";
  import RegisterModal3 from "../components/RegisterModal3.svelte";
  import RegisterModal4 from "../components/RegisterModal4.svelte";
  import type {
    RegisterStep1Data,
    RegisterStep2Data,
    RegisterStep3Data,
  } from "../types/register";
  import { registerData } from "../store/registerData";
  import axiosInstance from "../libs/axios";
  import { get } from "svelte/store";

  import ForgotPasswordEmailModal from "../components/ForgotPasswordEmailModal.svelte";
  import ForgotPasswordSecurityQuestionModal from "../components/ForgotPasswordSecurityQuestionModal.svelte";
  import ForgotPasswordResetPasswordModal from "../components/ForgotPasswordResetPasswordModal.svelte";

  let showLoginModal = false;
  let showRegisterModal = false;
  let registerStep = 1;

  let showForgotPasswordModal = false;
  let forgotPasswordStep = 1;
  let forgotPasswordEmailApiError = "";
  let forgotPasswordSecurityApiError = "";
  let forgotPasswordResetApiError = "";
  let isLoadingForgotPassword = false;

  let isLoadingGoogleLogin = false;
  let googleLoginApiError = "";

  // --- FUNGSI GOOGLE SIGN-IN ---
  async function handleGoogleCredentialResponse(response: any) {
    console.log("Google Credential Response:", response);
    if (response.credential) {
      const idToken = response.credential;
      isLoadingGoogleLogin = true;
      googleLoginApiError = "";
      console.log(
        "Received Google ID Token (first 30 chars):",
        idToken.substring(0, 30) + "..."
      );

      try {
        // Kirim idToken ini ke backend Anda
        const backendResponse = await axiosInstance.post("/auth/google/login", {
          id_token: idToken,
        });

        const {
          access_token,
          refresh_token,
          user, // Objek user dari backend AY.com Anda
          message,
        }: {
          access_token: string;
          refresh_token: string;
          user: any; // Sebaiknya definisikan tipe User yang lebih spesifik
          message?: string;
        } = backendResponse.data;

        if (access_token && user) {
          localStorage.setItem("access_token", access_token);
          localStorage.setItem("refresh_token", refresh_token);
          // Simpan data user yang relevan dari respons backend Anda
          localStorage.setItem(
            "user",
            JSON.stringify({
              id: user.id,
              name: user.name,
              username: user.username,
              email: user.email,
              profile_picture_url: user.profile_picture_url,
              role: user.role,
              is_verified: user.is_verified,
              // tambahkan field lain dari user object backend Anda jika perlu
            })
          );

          // Update Svelte store dengan data user lengkap dari backend AY.com
          userSession.set({
            isLoggedIn: true,
            id: parseInt(user.id, 10), // Pastikan ID adalah number jika diperlukan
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
            // Pastikan semua field ini ada di 'user' object dari backend atau handle jika undefined
          } as UserSession); // Cast ke UserSession

          closeModals(); // Tutup semua modal

          // Cek apakah profil perlu dilengkapi (berdasarkan data user dari backend)
          // Misalnya, jika username kosong atau gender/DOB belum diisi (karena user baru via Google)
          if (
            !user.username ||
            !user.gender ||
            !user.date_of_birth /* || field wajib lainnya kosong */
          ) {
            alert(
              "Google Sign-In successful! Please complete your profile information."
            );
            push("/home"); // Arahkan ke halaman edit profil (atau modal edit profil)
            // Anda mungkin perlu mekanisme untuk membuka modal edit profil di sini
          } else {
            if (user.role === "admin") {
              push("/admin");
            } else {
              push("/home");
            }
          }
        } else {
          // Tangani kasus jika backend tidak mengembalikan token/user meskipun sukses (jarang terjadi jika logic backend benar)
          googleLoginApiError =
            message || "Google Sign-In failed on our server. Invalid response.";
          alert(googleLoginApiError);
        }
      } catch (error: any) {
        console.error("Error sending Google ID token to backend:", error);
        if (
          error.response &&
          error.response.data &&
          error.response.data.message
        ) {
          googleLoginApiError = error.response.data.message;
        } else if (error.message) {
          googleLoginApiError = error.message;
        } else {
          googleLoginApiError =
            "Failed to process Google Sign-In with backend. Please try again.";
        }
        alert(googleLoginApiError);
      } finally {
        isLoadingGoogleLogin = false;
      }
    } else {
      console.error(
        "Google Sign-In failed: No credential returned from Google.",
        response
      );
      googleLoginApiError =
        "Google Sign-In failed. Please try again with Google.";
      alert(googleLoginApiError);
    }
  }

  let gisInitAttempts = 0;
  const MAX_GIS_INIT_ATTEMPTS = 5;

  function initializeGoogleSignIn() {
    if (
      typeof google !== "undefined" &&
      google.accounts &&
      google.accounts.id
    ) {
      google.accounts.id.initialize({
        client_id: GOOGLE_CLIENT_ID,
        callback: handleGoogleCredentialResponse,
      });

      const googleButtonContainer = document.getElementById(
        "googleSignInButtonContainer"
      );
      if (googleButtonContainer) {
        if (googleButtonContainer.childElementCount === 0) {
          // Hanya render jika belum ada tombol
          google.accounts.id.renderButton(googleButtonContainer, {
            theme: "outline",
            size: "large",
            type: "standard",
            text: "signin_with",
            shape: "pill",
          });
        }
      } else {
        console.warn(
          "Google Sign-In button container ('googleSignInButtonContainer') not found in the DOM."
        );
      }
    } else {
      gisInitAttempts++;
      if (gisInitAttempts < MAX_GIS_INIT_ATTEMPTS) {
        console.warn(
          `Google Identity Services library not ready (attempt ${gisInitAttempts}). Retrying in 1s...`
        );
        setTimeout(initializeGoogleSignIn, 1000);
      } else {
        console.error(
          "Failed to initialize Google Identity Services after multiple attempts."
        );
        googleLoginApiError =
          "Google Sign-In is currently unavailable. Please try again later or use another login method.";
      }
    }
  }

  // --- FUNGSI MODAL STANDAR (LOGIN, REGISTER, FORGOT PASSWORD) ---
  const openLogin = () => {
    /* ... kode Anda ... */ closeModals();
    showLoginModal = true;
  };
  const openRegister = () => {
    /* ... kode Anda ... */ closeModals();
    showRegisterModal = true;
    registerStep = 1;
  };
  const openForgotPassword = () => {
    /* ... kode Anda ... */ closeModals();
    showForgotPasswordModal = true; /* ... reset states ... */
  };
  const closeForgotPasswordModal = () => {
    /* ... kode Anda ... */ showForgotPasswordModal = false; /* ... reset states ... */
  };
  const closeModals = () => {
    /* ... kode Anda yang sudah lengkap untuk mereset semua state modal ... */
    showLoginModal = false;
    showRegisterModal = false;
    showForgotPasswordModal = false;
    registerStep = 1;
    forgotPasswordStep = 1;
    registerData.set({});
    forgotPasswordData.set({});
    forgotPasswordEmailApiError = "";
    forgotPasswordSecurityApiError = "";
    forgotPasswordResetApiError = "";
    isLoadingForgotPassword = false;
    isLoadingGoogleLogin = false;
    googleLoginApiError = "";
  };
  const handleForgotPasswordPreviousStep = () => {
    if (forgotPasswordStep > 1) {
      forgotPasswordStep--;
      // Clear errors
      if (forgotPasswordStep === 1) {
        forgotPasswordSecurityApiError = "";
      } else if (forgotPasswordStep === 2) {
        forgotPasswordResetApiError = "";
      }
    }
  };
  const handleForgotPasswordNextStep = async (event: CustomEvent<any>) => {
    console.log("handleForgotPasswordNextStep called!", event.detail);

    if (forgotPasswordStep === 1) {
      const { email } = event.detail;

      try {
        isLoadingForgotPassword = true;
        forgotPasswordEmailApiError = "";

        // Ubah endpoint sesuai backend
        const response = await axiosInstance.post("/forgot-password/initiate", {
          email: email,
        });

        console.log("API Response:", response.data);

        // Backend mengembalikan security_question langsung (tidak ada success field)
        if (response.data.security_question) {
          forgotPasswordData.update((data) => ({
            ...data,
            email: email,
            securityQuestion: response.data.security_question,
          }));

          forgotPasswordStep = 2;
        } else {
          forgotPasswordEmailApiError = "Failed to get security question";
        }
      } catch (error: any) {
        console.error("API Error:", error);
        if (error.response?.data?.message) {
          forgotPasswordEmailApiError = error.response.data.message;
        } else {
          forgotPasswordEmailApiError =
            error.message || "Network error occurred";
        }
      } finally {
        isLoadingForgotPassword = false;
      }
    } else if (forgotPasswordStep === 2) {
      const { securityAnswer } = event.detail;

      try {
        isLoadingForgotPassword = true;
        forgotPasswordSecurityApiError = "";

        const response = await axiosInstance.post(
          "/forgot-password/verify-answer",
          {
            email: get(forgotPasswordData).email,
            security_answer: securityAnswer,
          }
        );

        console.log("Verify Answer Response:", response.data);

        // Backend mengembalikan success dan message
        if (response.data.success) {
          forgotPasswordStep = 3;
        } else {
          forgotPasswordSecurityApiError =
            response.data.message || "Incorrect answer";
        }
      } catch (error: any) {
        console.error("API Error:", error);
        if (error.response?.data?.message) {
          forgotPasswordSecurityApiError = error.response.data.message;
        } else {
          forgotPasswordSecurityApiError = "Network error occurred";
        }
      } finally {
        isLoadingForgotPassword = false;
      }
    }
  };
  const handleForgotPasswordFinish = () => {
    alert("Password has been reset successfully!");
    closeForgotPasswordModal();
  };

  const handleNextStep = async (
    event: CustomEvent<
      RegisterStep1Data | RegisterStep2Data | RegisterStep3Data
    >
  ) => {
    console.log("handleNextStep called!", event.detail);

    if (registerStep === 1) {
      // Step 1: Save data and move to step 2
      const { name, username, email, month, day, year } =
        event.detail as RegisterStep1Data;

      registerData.update((data) => ({
        ...data,
        name,
        username,
        email,
        month: parseInt(month),
        day: parseInt(day),
        year: parseInt(year),
      }));

      registerStep = 2;
    } else if (registerStep === 2) {
      // Step 2: Save password and gender, move to step 3
      const { password, gender } = event.detail as RegisterStep2Data;

      registerData.update((data) => ({
        ...data,
        password,
        gender,
      }));

      registerStep = 3;
    } else if (registerStep === 3) {
      // Step 3: Save files and security data, move to step 4 (verification)
      const {
        profilePicture,
        banner,
        securityQuestion,
        securityAnswer,
        subscribeNewsletter,
      } = event.detail as RegisterStep3Data;

      registerData.update((data) => ({
        ...data,
        profilePicture,
        banner,
        securityQuestion,
        securityAnswer,
        subscribeNewsletter,
      }));

      registerStep = 4;
    }
  };

  const handlePreviousStep = () => {
    if (registerStep > 1) {
      registerStep--;
    }
  };

  const handleResendCode = async () => {
    try {
      const email = get(registerData).email;
      if (!email) {
        console.error("No email found in registerData");
        return;
      }

      const response = await axiosInstance.post("/send-verification-code", {
        email: email,
      });

      console.log("Verification code resent:", response.data.message);
    } catch (error) {
      console.error("Failed to resend verification code:", error);
    }
  };

  const handleVerifyCode = async (event: CustomEvent<{ code: string }>) => {
    console.log("handleVerifyCode called!", event.detail);

    // Verification logic sudah ada di RegisterModal4.svelte
    // Jadi function ini bisa kosong atau handle success callback
  };

  onMount(() => {
    const token = localStorage.getItem("access_token");
    if (token) {
      // Sebaiknya panggil fungsi restoreSession() di sini jika ada, untuk mengisi $userSession
      // Dari kode EditProfileModal, Anda punya restoreSession, jadi mungkin bisa dipakai di sini juga
      // Untuk sekarang, kita asumsikan token cukup
      // userSession.set({ isLoggedIn: true }); // Ini terlalu simpel, lengkapi dengan data user jika bisa
      push("/home");
    } else {
      userSession.set({ isLoggedIn: false } as UserSession);
    }
    initializeGoogleSignIn();
  });
</script>

{#if showForgotPasswordModal}
  {#if forgotPasswordStep === 1}
    <ForgotPasswordEmailModal
      on:close={closeForgotPasswordModal}
      on:nextStep={handleForgotPasswordNextStep}
      apiError={forgotPasswordEmailApiError}
      isLoading={isLoadingForgotPassword}
    />
  {:else if forgotPasswordStep === 2}
    <ForgotPasswordSecurityQuestionModal
      email={get(forgotPasswordData).email || ""}
      question={get(forgotPasswordData).securityQuestion || ""}
      on:close={closeForgotPasswordModal}
      on:nextStep={handleForgotPasswordNextStep}
      on:previousStep={handleForgotPasswordPreviousStep}
      apiError={forgotPasswordSecurityApiError}
      isLoading={isLoadingForgotPassword}
    />
  {:else if forgotPasswordStep === 3}
    <ForgotPasswordResetPasswordModal
      email={get(forgotPasswordData).email || ""}
      on:close={closeForgotPasswordModal}
      on:previousStep={handleForgotPasswordPreviousStep}
      on:finish={handleForgotPasswordFinish}
      apiError={forgotPasswordResetApiError}
      isLoading={isLoadingForgotPassword}
    />
  {/if}
{/if}

{#if showLoginModal}
  <LoginModal
    onClose={closeModals}
    on:openForgotPassword={openForgotPassword}
  />
{/if}

{#if showRegisterModal}
  {#if registerStep === 1}
    <RegisterModal1 onClose={closeModals} on:nextStep={handleNextStep} />
  {:else if registerStep === 2}
    <RegisterModal2
      onClose={closeModals}
      on:nextStep={handleNextStep}
      on:previousStep={handlePreviousStep}
    />
  {:else if registerStep === 3}
    <RegisterModal3
      onClose={closeModals}
      on:nextStep={handleNextStep}
      on:previousStep={handlePreviousStep}
    />
  {:else if registerStep === 4}
    <RegisterModal4
      onClose={closeModals}
      on:verifyCode={handleVerifyCode}
      on:resendCode={handleResendCode}
      on:previousStep={handlePreviousStep}
      on:goToLogin={openLogin}
    />
  {/if}
{/if}

<div class="landing">
  <div class="landing-inner">
    <div class="left">
      <img src="/logo-dark.png" alt="AY Logo" />
    </div>
    <div class="right">
      <h1>Happening now</h1>
      <h2>Join today.</h2>
      <div class="actions">
        <div
          id="googleSignInButtonContainer"
          style="margin-bottom: 0.75rem; display: flex; justify-content: center;"
        >
          {#if isLoadingGoogleLogin}
            <div class="loading-indicator">Loading Google Sign-In...</div>
          {/if}
        </div>
        {#if googleLoginApiError}
          <div class="error-message google-error">{googleLoginApiError}</div>
        {/if}
        <button type="button" class="btn apple">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            width="20"
            height="20"
            fill="currentColor"
            style="margin-right: 8px;"
          >
            <path
              d="M16.365 1.43a4.486 4.486 0 0 0-3.14 1.439 4.347 4.347 0 0 0-1.145 3.15c0 .07.002.14.007.21a4.533 4.533 0 0 1 3.22-1.431c.51 0 1.02.098 1.51.29a4.445 4.445 0 0 0-2.115-2.658zM20.55 6.35c-1.13-1.304-2.942-1.58-4.37-.8-1.2.64-1.96 1.956-1.96 3.06 0 .08.003.16.01.24.043-.03.087-.06.133-.086.51-.32 1.09-.49 1.68-.49.75 0 1.52.26 2.17.77.59.45 1.02 1.08 1.26 1.78.2-.1.38-.23.55-.38.52-.43 1.04-.9 1.55-1.36a7.32 7.32 0 0 0-1.07-2.23zM8.66 14.03a3.85 3.85 0 1 1 3.52 2.09 3.846 3.846 0 0 1-3.52-2.09zM12 0C5.383 0 0 5.383 0 12c0 6.62 5.383 12 12 12s12-5.38 12-12C24 5.383 18.62 0 12 0z"
            />
          </svg>
          Sign up with Apple
        </button>
        <div class="or">OR</div>
        <button type="button" class="btn create" on:click={openRegister}
          >Create account</button
        >
      </div>
      <div class="tos">
        By signing up, you agree to the Terms of Service and Privacy Policy,
        including Cookie Use.
      </div>
      <div style="margin-top: 2rem; font-weight: 600;">
        Already have an account?
      </div>
      <button type="button" class="btn signin" on:click={openLogin}
        >Sign in</button
      >
    </div>
  </div>
  <div class="footer">
    <span>About</span>
    <span>Download the AY app</span>
    <span>Grok</span>
    <span>Help Center</span>
    <span>Terms of Service</span>
    <span>Privacy Policy</span>
    <span>Cookie Policy</span>
    <span>Ads info</span>
    <span>Blog</span>
    <span>Careers</span>
    <span>Brand Resources</span>
    <span>Developers</span>
    <span>Settings</span>
    <span>&copy; AY.com 2025</span>
  </div>
</div>

<style>
  /* Style Anda yang sudah ada di sini ... */
  :global(:root) {
    --bg: #000;
    --text: #fff;
  }

  .landing {
    width: 100vw;
    background-color: var(--bg);
    color: var(--text);
    overflow-x: hidden;
    display: flex;
    flex-direction: column;
    min-height: 100vh;
  }
  .landing-inner {
    display: flex;
    flex: 1;
    font-family: "Segoe UI", Roboto, system-ui, sans-serif;
    width: 100%;
    max-width: 1280px;
    margin: 0 auto;
  }

  .left {
    flex: 1;
    background-color: black;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .left img {
    width: 100%;
    max-width: 420px;
    object-fit: contain;
  }

  .right {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding: 0 4rem;
    gap: 1.5rem;
  }

  h1 {
    font-size: 3.5rem;
    font-weight: 900;
  }
  h2 {
    font-size: 2rem;
    font-weight: 700;
  }

  .actions {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    max-width: 320px;
    width: 100%;
  }

  .user-dropdown {
    /* Mengubah ini menjadi tombol Google sederhana */
    display: flex;
    align-items: center;
    justify-content: center; /* Center content */
    gap: 8px; /* Spasi antara ikon dan teks */
    background: #fff;
    border-radius: 999px;
    padding: 0.65rem 1rem;
    font-size: 0.95rem;
    font-weight: 600;
    color: #000;
    cursor: pointer;
    border: 1px solid #555;
    transition: background-color 0.2s;
  }
  .user-dropdown:hover {
    background-color: #f0f0f0;
  }

  .google-icon {
    width: 18px; /* Ukuran ikon disesuaikan */
    height: 18px;
  }

  .btn {
    padding: 0.9rem;
    font-size: 1rem;
    border-radius: 999px;
    font-weight: 600;
    border: none;
    cursor: pointer;
    transition: background 0.2s;
    display: flex; /* Untuk alignment ikon di tombol Apple */
    align-items: center;
    justify-content: center;
  }
  .btn.apple {
    gap: 0.5rem;
    background: #000;
    color: #fff;
    border: 1px solid #555; /* Samakan dengan Google */
    font-size: 0.95rem; /* Samakan font size */
    padding: 0.65rem 1rem; /* Samakan padding */
  }
  .btn.apple:hover {
    background: #111;
  }
  .btn.create {
    background: #1da1f2;
    color: white;
    font-size: 1rem; /* Ukuran font standar */
    padding: 0.75rem 1rem; /* Padding standar */
  }
  .btn.create:hover {
    background: #0d8de3;
  }
  .btn.signin {
    border: 1px solid #555; /* Ganti dengan var(--text) jika lebih suka */
    background: transparent;
    color: var(--text);
    max-width: 320px;
    width: 100%;
    font-size: 0.95rem; /* Samakan font size */
    padding: 0.65rem 1rem; /* Samakan padding */
  }
  .btn.signin:hover {
    background: rgba(255, 255, 255, 0.1); /* Efek hover lebih subtle */
  }

  .or {
    font-size: 0.85rem;
    color: gray;
    text-align: center;
    margin: 0.5rem 0;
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

  .tos {
    font-size: 0.7rem;
    color: gray;
    max-width: 320px; /* Samakan dengan lebar tombol */
    text-align: center; /* Tengahkan teks ToS */
    margin: 0 auto; /* Tengahkan blok ToS */
  }

  .footer {
    font-size: 0.75rem;
    color: gray;
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem 1rem; /* Spasi horizontal lebih besar */
    justify-content: center;
    padding: 1.5rem 1rem; /* Padding lebih */
    background: var(--bg);
    border-top: 1px solid #222; /* Garis pemisah halus */
  }
  .footer span {
    cursor: pointer;
  }
  .footer span:hover {
    text-decoration: underline;
  }

  @media (max-width: 768px) {
    .landing-inner {
      flex-direction: column;
    }
    .left {
      padding: 2rem 1rem; /* Kurangi padding horizontal */
      order: 2; /* Pindahkan gambar ke bawah di mobile */
    }
    .left img {
      max-width: 200px;
    }
    .right {
      order: 1; /* Konten kanan di atas */
      align-items: center;
      text-align: center;
      padding: 2rem 1.5rem; /* Padding konsisten */
      gap: 1.25rem; /* Kurangi gap sedikit */
    }
    .actions,
    .btn.signin {
      max-width: 100%;
    }
    h1 {
      font-size: 2.25rem; /* Ukuran font disesuaikan */
    }
    h2 {
      font-size: 1.4rem;
    }
    .tos {
      max-width: 90%;
    }
  }
</style>
