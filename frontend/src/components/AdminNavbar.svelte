<script lang="ts">
  import { push } from "svelte-spa-router";
  import { userSession } from "../store/userSession";
  import { onMount } from "svelte";

  const navItems = [
    { label: "Users", path: "/admin/users" },
    { label: "Communities", path: "/admin/communities" },
    { label: "Threads", path: "/admin/threads" },
    { label: "Requests", path: "/admin/requests" },
    { label: "Newsletter", path: "/admin/newsletter" },
  ];

  let menuOpen = false;
  let isMobile = false;

  function goTo(path: string) {
    push(path);
    if (isMobile) {
      menuOpen = false;
    }
  }

  function logout() {
    localStorage.removeItem("access_token");
    localStorage.removeItem("refresh_token");
    userSession.set({ isLoggedIn: false });
    push("/");
  }

  function toggleMenu() {
    menuOpen = !menuOpen;
  }

  function checkScreenSize() {
    isMobile = window.innerWidth < 768;
    if (!isMobile) {
      menuOpen = false;
    }
  }

  onMount(() => {
    checkScreenSize();
    window.addEventListener("resize", checkScreenSize);
    return () => {
      window.removeEventListener("resize", checkScreenSize);
    };
  });
</script>

<nav class="admin-navbar">
  <div class="navbar-container">
    <div class="navbar-brand">
      <div class="logo-container" on:click={() => goTo("/admin")}>
        <img src="/logo-dark.png" alt="AY Logo" class="logo" />
      </div>
      <button class="mobile-toggle" on:click={toggleMenu}>
        {#if menuOpen}
          <span class="icon">✕</span>
        {:else}
          <span class="icon">☰</span>
        {/if}
      </button>
    </div>

    <div class="navbar-content" class:active={menuOpen}>
      <div class="navbar-items">
        {#each navItems as item}
          <button on:click={() => goTo(item.path)}>{item.label}</button>
        {/each}
      </div>
      <div class="navbar-actions">
        <button class="logout-btn" on:click={logout}>Logout</button>
      </div>
    </div>
  </div>
</nav>

<style>
  .logo-container {
    cursor: pointer;
    margin-right: 1rem;
    transition: transform 0.2s ease;
  }

  .logo-container:hover {
    transform: scale(1.05);
  }
  .admin-navbar {
    background: #111;
    border-bottom: 1px solid #333;
    position: sticky;
    top: 0;
    z-index: 1000;
    width: 100%;
  }

  .navbar-container {
    max-width: 1400px;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
    padding: 0 1rem;
  }

  .navbar-brand {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 0;
  }

  .logo {
    height: 40px;
    width: auto;
  }

  .mobile-toggle {
    display: none;
    background: transparent;
    border: none;
    color: white;
    font-size: 1.5rem;
    cursor: pointer;
  }

  .icon {
    display: inline-block;
    transition: transform 0.3s ease;
  }

  .navbar-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
    width: 100%;
  }

  .navbar-items {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .navbar-actions {
    display: flex;
    align-items: center;
  }

  button {
    background: transparent;
    border: none;
    color: white;
    font-weight: 500;
    font-size: 0.95rem;
    padding: 0.5rem 1rem;
    cursor: pointer;
    border-radius: 6px;
    transition: all 0.2s ease;
  }

  button:hover {
    background: #1da1f2;
    color: black;
  }

  .logout-btn {
    background: #e74c3c;
    color: white;
    font-weight: bold;
    border: none;
  }

  .logout-btn:hover {
    background: #c0392b;
    color: white;
  }

  @media (min-width: 768px) {
    .navbar-container {
      flex-direction: row;
      padding: 0 2rem;
    }

    .navbar-brand {
      padding: 1rem 0;
    }

    .navbar-content {
      flex: 1;
    }
  }

  @media (max-width: 767px) {
    .mobile-toggle {
      display: block;
    }

    .navbar-content {
      flex-direction: column;
      align-items: flex-start;
      max-height: 0;
      overflow: hidden;
      transition: max-height 0.3s ease;
      opacity: 0;
      visibility: hidden;
    }

    .navbar-content.active {
      max-height: 300px;
      opacity: 1;
      visibility: visible;
      padding-bottom: 1rem;
    }

    .navbar-items {
      flex-direction: column;
      align-items: flex-start;
      width: 100%;
    }

    .navbar-actions {
      margin-top: 1rem;
      width: 100%;
    }

    button {
      width: 100%;
      text-align: left;
      padding: 0.75rem 1rem;
    }

    .logout-btn {
      text-align: center;
      margin-top: 0.5rem;
    }
  }
</style>
