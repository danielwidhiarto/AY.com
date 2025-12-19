<script lang="ts">
  import { userSession } from "../store/userSession";
  import { push } from "svelte-spa-router";
  import { currentPage } from "../store/currentPage";
  import { theme, toggleTheme } from "../store/theme";

  type NavItem = {
    icon: string;
    label: string;
    page?: string;
    path?: string;
  };

  const navItems: NavItem[] = [
    { icon: "🏠", label: "Home", page: "home" },
    { icon: "🔍", label: "Explore", page: "explore" },
    { icon: "🔔", label: "Notifications", page: "notifications" },
    { icon: "✉️", label: "Messages", page: "messages" },
    { icon: "🧠", label: "Grok", path: "/grok" },
    { icon: "🔖", label: "Bookmarks", page: "bookmarks" },
    { icon: "👥", label: "Communities", page: "communities" },
    { icon: "💎", label: "Premium", page: "premium" },
    { icon: "⚡", label: "Verified Orgs", path: "/verified" },
    { icon: "👤", label: "Profile", page: "profile" },
    { icon: "⚙️", label: "Settings", page: "settings" },
    { icon: "⋯", label: "More", path: "/more" },
  ];

  function goTo(item: NavItem) {
    if (item.page) currentPage.set(item.page);
    else if (item.path) push(item.path);
  }

  function logout() {
    localStorage.removeItem("access_token");
    localStorage.removeItem("refresh_token");
    localStorage.removeItem("user");
    userSession.set({ isLoggedIn: false });
    push("/");
  }

  // Reactive logo berdasarkan theme
  $: logoSrc = $theme === "dark" ? "/logo-white.png" : "/logo-dark.png";
</script>

<aside class="sidebar">
  <!-- Logo yang responsive terhadap theme -->
  <div class="logo-container">
    <img
      src={logoSrc}
      alt="AY Logo"
      class="logo"
      on:error={(e) => {
        // Fallback jika logo tidak ditemukan
        e.target.src = "/logo-dark.png";
      }}
    />
  </div>

  <nav class="nav">
    {#each navItems as item}
      <button
        class="nav-item"
        class:active={$currentPage === item.page}
        on:click={() => goTo(item)}
        aria-label="Navigate to {item.label}"
      >
        <span class="icon">{item.icon}</span>
        <span class="label">{item.label}</span>
      </button>
    {/each}
  </nav>

  <!-- Theme Toggle Button -->
  <button
    class="theme-btn"
    on:click={toggleTheme}
    title="Toggle between light and dark mode"
    aria-label="Toggle theme"
  >
    <span class="icon">{$theme === "dark" ? "☀️" : "🌙"}</span>
    <span class="label">{$theme === "dark" ? "Light Mode" : "Dark Mode"}</span>
  </button>

  <button class="post-btn" aria-label="Create new post">
    <span class="post-icon">✏️</span>
    <span class="post-text">Post</span>
  </button>

  <div class="profile">
    <img
      src={$userSession.profile_picture_url || "/avatar.png"}
      alt="{$userSession.name || 'User'}'s avatar"
      class="avatar"
      loading="lazy"
    />
    <div class="info">
      <div class="name">
        {$userSession.isLoggedIn ? $userSession.name : "Guest"}
        {#if $userSession.is_verified}
          <span class="verified-badge">✓</span>
        {/if}
      </div>
      <div class="username">
        {$userSession.isLoggedIn ? "@" + $userSession.username : "@guest"}
      </div>
    </div>
  </div>

  <button class="logout-btn" on:click={logout} aria-label="Sign out">
    <span class="logout-icon">🚪</span>
    <span class="logout-text">Logout</span>
  </button>
</aside>

<style>
  .sidebar {
    width: 100%;
    background: var(--bg-primary);
    color: var(--text-primary);
    display: flex;
    flex-direction: column;
    padding: 1.25rem;
    height: 100%;
    overflow-y: auto;
    border-right: 1px solid var(--border-color);
    position: relative;
  }

  .logo-container {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    margin-bottom: 2rem;
    padding: 0.5rem;
    border-radius: 0.75rem;
    transition: all 0.2s;
  }

  .logo-container:hover {
    background: var(--bg-tertiary);
  }

  .logo {
    width: 40px;
    height: 40px;
    border-radius: 0.5rem;
    transition: all 0.2s;
    object-fit: contain;
  }

  .logo-text {
    font-size: 1.5rem;
    font-weight: 800;
    color: var(--accent-color);
    letter-spacing: -0.025em;
    text-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
  }

  .nav {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    margin-bottom: 1rem;
  }

  .nav-item {
    background: transparent;
    border: none;
    color: var(--text-primary);
    font-size: 1rem;
    font-weight: 500;
    display: flex;
    align-items: center;
    gap: 0.75rem;
    cursor: pointer;
    padding: 0.875rem 1rem;
    text-align: left;
    transition: all 0.2s ease;
    border-radius: 999px;
    position: relative;
    min-height: 48px;
  }

  .nav-item:hover {
    background: var(--bg-tertiary);
    transform: translateX(2px);
  }

  .nav-item.active {
    background: var(--accent-color);
    color: white;
    font-weight: 700;
  }

  .nav-item.active .icon {
    transform: scale(1.1);
  }

  .icon {
    font-size: 1.25rem;
    line-height: 1;
    transition: transform 0.2s;
    flex-shrink: 0;
  }

  .label {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    font-weight: inherit;
  }

  .theme-btn {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    color: var(--text-primary);
    font-size: 0.9rem;
    font-weight: 600;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    cursor: pointer;
    padding: 0.75rem 1rem;
    border-radius: 999px;
    margin: 0.75rem 0;
    width: 100%;
    transition: all 0.2s ease;
    min-height: 44px;
  }

  .theme-btn:hover {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
    transform: translateY(-1px);
  }

  .theme-btn:active {
    transform: translateY(0);
  }

  .post-btn {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.875rem 1.25rem;
    font-weight: 700;
    font-size: 1rem;
    border-radius: 999px;
    margin: 1rem 0;
    cursor: pointer;
    width: 100%;
    transition: all 0.2s ease;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    min-height: 48px;
  }

  .post-btn:hover {
    background: var(--accent-hover);
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(29, 161, 242, 0.3);
  }

  .post-btn:active {
    transform: translateY(-1px);
  }

  .post-icon {
    font-size: 1rem;
  }

  .profile {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    margin-top: auto;
    padding: 1rem;
    background: var(--bg-secondary);
    border-radius: 0.75rem;
    border: 1px solid var(--border-color);
    transition: all 0.2s;
  }

  .profile:hover {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
  }

  .avatar {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid var(--border-color);
    transition: border-color 0.2s;
    flex-shrink: 0;
  }

  .profile:hover .avatar {
    border-color: var(--accent-color);
  }

  .info {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    font-size: 0.875rem;
    min-width: 0;
    flex: 1;
  }

  .name {
    font-weight: 700;
    color: var(--text-primary);
    display: flex;
    align-items: center;
    gap: 0.25rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .verified-badge {
    color: var(--accent-color);
    font-size: 0.8rem;
    flex-shrink: 0;
  }

  .username {
    color: var(--text-secondary);
    font-weight: 500;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .logout-btn {
    background: var(--danger-color);
    color: white;
    border: none;
    padding: 0.75rem 1rem;
    border-radius: 999px;
    margin-top: 1rem;
    cursor: pointer;
    width: 100%;
    font-weight: 700;
    font-size: 0.9rem;
    transition: all 0.2s ease;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    min-height: 44px;
  }

  .logout-btn:hover {
    background: var(--danger-hover);
    transform: translateY(-1px);
  }

  .logout-btn:active {
    transform: translateY(0);
  }

  .logout-icon {
    font-size: 1rem;
  }

  /* Mobile responsiveness */
  @media (max-width: 1200px) {
    .label,
    .post-text,
    .logout-text {
      display: none;
    }

    .logo-text {
      display: none;
    }

    .sidebar {
      padding: 1rem 0.75rem;
    }

    .nav-item,
    .theme-btn,
    .post-btn,
    .logout-btn {
      padding: 0.75rem;
      justify-content: center;
    }

    .profile {
      padding: 0.75rem;
      justify-content: center;
    }

    .info {
      display: none;
    }

    .logo-container {
      justify-content: center;
      margin-bottom: 1.5rem;
    }
  }

  @media (max-width: 768px) {
    .sidebar {
      padding: 1rem;
    }

    .logo {
      width: 36px;
      height: 36px;
    }

    .nav-item,
    .theme-btn,
    .post-btn,
    .logout-btn {
      min-height: 44px;
      touch-action: manipulation;
    }
  }

  /* Accessibility improvements */
  .nav-item:focus,
  .theme-btn:focus,
  .post-btn:focus,
  .logout-btn:focus {
    outline: 2px solid var(--accent-color);
    outline-offset: 2px;
  }

  /* High contrast mode support */
  @media (prefers-contrast: high) {
    .nav-item,
    .theme-btn,
    .profile {
      border: 1px solid var(--text-primary);
    }
  }

  /* Reduced motion support */
  @media (prefers-reduced-motion: reduce) {
    .nav-item,
    .theme-btn,
    .post-btn,
    .logout-btn,
    .logo,
    .avatar {
      transition: none;
    }
  }
</style>
