<script lang="ts">
  import { onMount } from "svelte";
  import { push } from "svelte-spa-router";
  import { isAuthenticated } from "../libs/auth";
  import LeftSidebar from "../components/LeftSideBar.svelte";
  import RightSidebar from "../components/RightSidebar.svelte";
  import Explore from "../components/Explore.svelte";
  import Feed from "../components/Feed.svelte";
  import Profile from "../components/Profile.svelte";
  import MessagesPage from "../components/MessagesPage.svelte";
  import SettingsPage from "../components/SettingsPage.svelte";
  import BookmarkPage from "../components/BookmarkPage.svelte";
  import NotificationPage from "../components/NotificationPage.svelte";
  import { currentPage, currentViewedCommunityId } from "../store/currentPage";
  import PremiumPage from "../components/PremiumPage.svelte";
  import { currentViewedUsername } from "../store/currentPage";
  import UserProfile from "../components/UserProfile.svelte";
  import CommunitiesPage from "../components/CommunitiesPage.svelte";
  import CommunityDetailPage from "../components/CommunityDetailPage.svelte";
  import CreateCommunityPage from "../components/CreateCommunityPage.svelte";

  let isMobileMenuOpen = false;

  onMount(() => {
    if (!isAuthenticated()) {
      push("/");
    }
  });

  function toggleMobileMenu() {
    isMobileMenuOpen = !isMobileMenuOpen;
  }

  function closeMobileMenu() {
    isMobileMenuOpen = false;
  }

  // Close mobile menu when clicking on overlay
  function handleOverlayClick() {
    closeMobileMenu();
  }

  // Close mobile menu on escape key
  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Escape" && isMobileMenuOpen) {
      closeMobileMenu();
    }
  }
</script>

<svelte:window on:keydown={handleKeydown} />

<!-- Mobile Header -->
<header class="mobile-header">
  <button
    class="hamburger-btn"
    on:click={toggleMobileMenu}
    class:active={isMobileMenuOpen}
    aria-label="Toggle navigation menu"
    aria-expanded={isMobileMenuOpen}
  >
    <span class="hamburger-line"></span>
    <span class="hamburger-line"></span>
    <span class="hamburger-line"></span>
  </button>

  <div class="header-brand">
    <img src="/logo-dark.png" alt="AY Logo" class="mobile-logo" />
    <span class="brand-text">AY</span>
  </div>

  <div class="mobile-header-spacer"></div>
</header>

<!-- Mobile Menu Overlay -->
{#if isMobileMenuOpen}
  <div
    class="mobile-menu-overlay"
    on:click={handleOverlayClick}
    on:keydown={(e) => e.key === "Enter" && handleOverlayClick()}
    role="button"
    tabindex="0"
    aria-label="Close navigation menu"
  ></div>
{/if}

<div class="home-layout">
  <aside class="left" class:mobile-menu-open={isMobileMenuOpen}>
    <LeftSidebar on:navigate={closeMobileMenu} />
  </aside>

  {#if $currentPage === "messages"}
    <main class="center messages-layout" role="main">
      <MessagesPage />
    </main>
  {:else}
    <main class="center" role="main">
      {#if $currentPage === "home"}
        <Feed />
      {:else if $currentPage === "explore"}
        <Explore />
      {:else if $currentPage === "communities"}
        <CommunitiesPage />
      {:else if $currentPage === "community-detail"}
        <CommunityDetailPage id={$currentViewedCommunityId} />
      {:else if $currentPage === "create-community"}
        <CreateCommunityPage />
      {:else if $currentPage === "profile"}
        <Profile />
      {:else if $currentPage === "premium"}
        <PremiumPage />
      {:else if $currentPage === "settings"}
        <SettingsPage />
      {:else if $currentPage === "bookmarks"}
        <BookmarkPage />
      {:else if $currentPage === "notifications"}
        <NotificationPage />
      {:else if $currentPage === "view-user"}
        <UserProfile username={$currentViewedUsername} />
      {:else}
        <div class="error-page">
          <div class="error-icon">🔍</div>
          <h2>Page not found</h2>
          <p>The page you're looking for doesn't exist.</p>
          <button class="home-btn" on:click={() => currentPage.set("home")}>
            <span class="btn-icon">🏠</span>
            Go to Home
          </button>
        </div>
      {/if}
    </main>

    <aside class="right" role="complementary">
      <RightSidebar />
    </aside>
  {/if}
</div>

<style>
  *,
  *::before,
  *::after {
    box-sizing: border-box;
  }

  .mobile-header {
    display: none;
    align-items: center;
    justify-content: space-between;
    padding: 1rem;
    background: var(--bg-primary);
    border-bottom: 1px solid var(--border-color);
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    z-index: 1000;
    height: 60px;
    backdrop-filter: blur(12px);
  }

  .hamburger-btn {
    background: none;
    border: none;
    color: var(--text-primary);
    cursor: pointer;
    padding: 0.5rem;
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    width: 40px;
    height: 40px;
    justify-content: center;
    align-items: center;
    border-radius: 0.5rem;
    transition: all 0.3s ease;
  }

  .hamburger-btn:hover {
    background: var(--bg-tertiary);
  }

  .hamburger-line {
    width: 20px;
    height: 2px;
    background: var(--text-primary);
    transition: all 0.3s ease;
    border-radius: 1px;
  }

  .hamburger-btn.active .hamburger-line:nth-child(1) {
    transform: rotate(45deg) translate(5px, 5px);
  }

  .hamburger-btn.active .hamburger-line:nth-child(2) {
    opacity: 0;
  }

  .hamburger-btn.active .hamburger-line:nth-child(3) {
    transform: rotate(-45deg) translate(7px, -6px);
  }

  .header-brand {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .mobile-logo {
    width: 30px;
    height: 30px;
    border-radius: 0.25rem;
  }

  .brand-text {
    font-size: 1.25rem;
    font-weight: 700;
    color: var(--accent-color);
    letter-spacing: -0.025em;
  }

  .mobile-header-spacer {
    width: 40px;
  }

  .mobile-menu-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.6);
    z-index: 1001;
    display: none;
    backdrop-filter: blur(4px);
    animation: fadeIn 0.3s ease;
  }

  @keyframes fadeIn {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }

  .home-layout {
    display: grid;
    grid-template-columns:
      minmax(70px, 260px)
      1fr
      minmax(0, 350px);
    height: 100vh;
    background: var(--bg-primary);
    color: var(--text-primary);
    overflow: hidden;
  }

  .center {
    min-width: 0;
    overflow-y: auto;
    height: 100vh;
    border-right: 1px solid var(--border-color);
    background: var(--bg-primary);
    position: relative;
  }

  .left,
  .right {
    position: sticky;
    top: 0;
    height: 100vh;
    overflow-y: auto;
    background: var(--bg-primary);
  }

  .left {
    border-right: 1px solid var(--border-color);
  }

  .right {
    padding: 1rem;
    border-left: 1px solid var(--border-color);
  }

  .messages-layout {
    grid-column: 2 / span 2;
    display: flex;
    height: 100%;
    border-right: none;
  }

  .error-page {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 60vh;
    text-align: center;
    padding: 2rem;
    color: var(--text-secondary);
  }

  .error-icon {
    font-size: 4rem;
    margin-bottom: 1.5rem;
    opacity: 0.7;
  }

  .error-page h2 {
    font-size: 1.75rem;
    margin: 0 0 1rem 0;
    color: var(--text-primary);
    font-weight: 600;
  }

  .error-page p {
    font-size: 1.1rem;
    margin: 0 0 2rem 0;
    line-height: 1.5;
    max-width: 400px;
  }

  .home-btn {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.875rem 1.75rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 700;
    font-size: 1rem;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .home-btn:hover {
    background: var(--accent-hover);
    transform: translateY(-1px);
  }

  .btn-icon {
    font-size: 1rem;
  }

  /* Tablet styles */
  @media (max-width: 1024px) {
    .home-layout {
      grid-template-columns:
        minmax(70px, 260px)
        1fr;
    }

    .right {
      display: none;
    }

    .messages-layout {
      grid-column: 2;
    }
  }

  /* Mobile styles */
  @media (max-width: 768px) {
    .mobile-header {
      display: flex;
    }

    .mobile-menu-overlay {
      display: block;
    }

    .home-layout {
      grid-template-columns: 1fr;
      padding-top: 60px;
      height: calc(100vh - 60px);
    }

    .center {
      height: calc(100vh - 60px);
      border-right: none;
    }

    .left {
      position: fixed;
      top: 60px;
      left: -280px;
      width: 280px;
      height: calc(100vh - 60px);
      background: var(--bg-primary);
      z-index: 1002;
      transition: left 0.3s ease;
      border-right: 1px solid var(--border-color);
      box-shadow: 2px 0 8px rgba(0, 0, 0, 0.1);
    }

    .left.mobile-menu-open {
      left: 0;
    }

    .right {
      display: none;
    }

    .messages-layout {
      grid-column: 1;
    }

    .error-page {
      min-height: 50vh;
      padding: 1.5rem;
    }

    .error-icon {
      font-size: 3rem;
    }

    .error-page h2 {
      font-size: 1.5rem;
    }

    .error-page p {
      font-size: 1rem;
    }
  }

  /* Small mobile styles */
  @media (max-width: 480px) {
    .mobile-header {
      padding: 0.75rem;
    }

    .brand-text {
      font-size: 1.1rem;
    }

    .left {
      width: 260px;
      left: -260px;
    }

    .error-page {
      padding: 1rem;
    }

    .home-btn {
      padding: 0.75rem 1.5rem;
      font-size: 0.9rem;
    }
  }

  /* Improved scrollbar for webkit browsers */
  .center::-webkit-scrollbar {
    width: 6px;
  }

  .center::-webkit-scrollbar-track {
    background: var(--bg-secondary);
  }

  .center::-webkit-scrollbar-thumb {
    background: var(--border-color);
    border-radius: 3px;
  }

  .center::-webkit-scrollbar-thumb:hover {
    background: var(--text-secondary);
  }

  .left::-webkit-scrollbar,
  .right::-webkit-scrollbar {
    width: 4px;
  }

  .left::-webkit-scrollbar-track,
  .right::-webkit-scrollbar-track {
    background: var(--bg-secondary);
  }

  .left::-webkit-scrollbar-thumb,
  .right::-webkit-scrollbar-thumb {
    background: var(--border-color);
    border-radius: 2px;
  }

  /* Focus styles for accessibility */
  .hamburger-btn:focus {
    outline: 2px solid var(--accent-color);
    outline-offset: 2px;
  }

  .home-btn:focus {
    outline: 2px solid var(--accent-color);
    outline-offset: 2px;
  }

  /* Animation for mobile menu */
  @media (max-width: 768px) {
    .left {
      animation: slideOut 0.3s ease;
    }

    .left.mobile-menu-open {
      animation: slideIn 0.3s ease;
    }

    @keyframes slideIn {
      from {
        left: -280px;
      }
      to {
        left: 0;
      }
    }

    @keyframes slideOut {
      from {
        left: 0;
      }
      to {
        left: -280px;
      }
    }
  }
</style>
