<script lang="ts">
  import { userSession } from "../store/userSession";
  import EditProfileModal from "./EditProfileModal.svelte";
  import { onMount } from "svelte";

  let showEditModal = false;
  let followerCount = 0;
  let followingCount = 0;
  let activeTab = "posts";

  onMount(async () => {
    if ($userSession?.username) {
      const res = await fetch(
        `http://localhost:8080/api/users/${$userSession.username}/follow-count`
      );
      if (res.ok) {
        const data = await res.json();
        followerCount = data.followers ?? 0;
        followingCount = data.following ?? 0;
      }
    }
  });

  function formatJoinedDate(dateStr: string) {
    const date = new Date(dateStr);
    return date.toLocaleDateString("en-US", {
      year: "numeric",
      month: "long",
    });
  }

  function handleSave(data: FormData) {
    // TODO: PATCH /update-profile
    console.log("🔁 Updating profile with:", [...data.entries()]);
    showEditModal = false;
  }

  function handleTabClick(tab: string) {
    activeTab = tab;
  }

  function handleBack() {
    // TODO: Implement back navigation
    history.back();
  }
</script>

<div class="profile-page">
  <div class="nav-bar">
    <button class="back-btn" on:click={handleBack} aria-label="Go back">
      ←
    </button>
    <div class="nav-info">
      <h1 class="title">{$userSession.name}</h1>
      <span class="post-count">{$userSession.post_count || 0} posts</span>
    </div>
    <div class="nav-spacer"></div>
  </div>

  <div class="banner-container">
    <a
      href={$userSession.banner_url || "/default-banner.jpg"}
      target="_blank"
      rel="noopener noreferrer"
      class="banner-link"
    >
      <div
        class="header-bg"
        style="background-image: url({$userSession.banner_url ||
          '/default-banner.jpg'})"
        role="img"
        aria-label="Profile banner"
      >
        <div class="banner-overlay"></div>
      </div>
    </a>
  </div>

  <div class="profile-header">
    <div class="avatar-section">
      <a
        href={$userSession.profile_picture_url || "/avatar.png"}
        target="_blank"
        rel="noopener noreferrer"
        class="avatar-link"
      >
        <img
          class="avatar"
          src={$userSession.profile_picture_url || "/avatar.png"}
          alt="{$userSession.name}'s avatar"
          loading="lazy"
        />
      </a>
    </div>

    <div class="header-content">
      <div class="profile-info">
        <div class="name-section">
          <h2 class="name">
            {$userSession.name}
            {#if $userSession.is_verified}
              <img
                class="verified-icon"
                src="/verified.png"
                alt="Verified account"
              />
            {:else}
              <span class="badge">Get verified</span>
            {/if}
          </h2>
          <p class="username">@{$userSession.username}</p>
        </div>

        <div class="profile-meta">
          <p class="joined">
            <span class="meta-icon">📅</span>
            Joined {formatJoinedDate($userSession.joined_at)}
          </p>

          <div class="stats">
            <button class="stat-item" aria-label="Following">
              <strong class="stat-number">{followingCount}</strong>
              <span class="stat-label">Following</span>
            </button>
            <button class="stat-item" aria-label="Followers">
              <strong class="stat-number">{followerCount}</strong>
              <span class="stat-label">Followers</span>
            </button>
          </div>
        </div>
      </div>

      <div class="actions">
        <button
          class="edit-btn"
          on:click={() => (showEditModal = true)}
          aria-label="Edit profile"
        >
          <span class="btn-icon">✏️</span>
          Edit profile
        </button>
      </div>
    </div>

    <nav class="tabs" role="tablist">
      <button
        class="tab"
        class:active={activeTab === "posts"}
        on:click={() => handleTabClick("posts")}
        role="tab"
        aria-selected={activeTab === "posts"}
        aria-controls="posts-content"
      >
        <span class="tab-icon">📝</span>
        <span class="tab-text">Posts</span>
      </button>
      <button
        class="tab"
        class:active={activeTab === "replies"}
        on:click={() => handleTabClick("replies")}
        role="tab"
        aria-selected={activeTab === "replies"}
        aria-controls="replies-content"
      >
        <span class="tab-icon">💬</span>
        <span class="tab-text">Replies</span>
      </button>
      <button
        class="tab"
        class:active={activeTab === "highlights"}
        on:click={() => handleTabClick("highlights")}
        role="tab"
        aria-selected={activeTab === "highlights"}
        aria-controls="highlights-content"
      >
        <span class="tab-icon">⭐</span>
        <span class="tab-text">Highlights</span>
      </button>
      <button
        class="tab"
        class:active={activeTab === "articles"}
        on:click={() => handleTabClick("articles")}
        role="tab"
        aria-selected={activeTab === "articles"}
        aria-controls="articles-content"
      >
        <span class="tab-icon">📄</span>
        <span class="tab-text">Articles</span>
      </button>
      <button
        class="tab"
        class:active={activeTab === "media"}
        on:click={() => handleTabClick("media")}
        role="tab"
        aria-selected={activeTab === "media"}
        aria-controls="media-content"
      >
        <span class="tab-icon">🖼️</span>
        <span class="tab-text">Media</span>
      </button>
      <button
        class="tab"
        class:active={activeTab === "likes"}
        on:click={() => handleTabClick("likes")}
        role="tab"
        aria-selected={activeTab === "likes"}
        aria-controls="likes-content"
      >
        <span class="tab-icon">👍</span>
        <span class="tab-text">Likes</span>
      </button>
    </nav>
  </div>

  <main class="tab-content" role="tabpanel" id="{activeTab}-content">
    <div class="content-placeholder">
      <div class="placeholder-icon">📋</div>
      <h3>No {activeTab} yet</h3>
      <p>Content for {activeTab} will appear here when available.</p>
    </div>
  </main>
</div>

{#if showEditModal}
  <EditProfileModal
    onClose={() => (showEditModal = false)}
    onSave={handleSave}
  />
{/if}

<style>
  *,
  *::before,
  *::after {
    box-sizing: border-box;
  }

  .profile-page {
    background: var(--bg-primary);
    color: var(--text-primary);
    min-height: 100vh;
    overflow-y: auto;
  }

  .nav-bar {
    position: sticky;
    top: 0;
    z-index: 100;
    display: flex;
    align-items: center;
    padding: 0.75rem 1rem;
    background: var(--bg-primary);
    border-bottom: 1px solid var(--border-color);
    backdrop-filter: blur(12px);
  }

  .back-btn {
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 1.25rem;
    cursor: pointer;
    padding: 0.5rem;
    border-radius: 50%;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
  }

  .back-btn:hover {
    background: var(--bg-tertiary);
  }

  .nav-info {
    flex: 1;
    text-align: center;
    min-width: 0;
  }

  .title {
    font-weight: 700;
    font-size: 1.25rem;
    margin: 0 0 0.25rem 0;
    color: var(--text-primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .post-count {
    font-size: 0.85rem;
    color: var(--text-secondary);
    display: block;
  }

  .nav-spacer {
    width: 36px;
  }

  .banner-container {
    position: relative;
  }

  .banner-link {
    display: block;
    text-decoration: none;
  }

  .header-bg {
    width: 100%;
    height: 200px;
    background-size: cover;
    background-position: center;
    background-color: var(--bg-tertiary);
    position: relative;
    overflow: hidden;
  }

  .banner-overlay {
    position: absolute;
    inset: 0;
    background: linear-gradient(
      to bottom,
      transparent 0%,
      rgba(0, 0, 0, 0.3) 100%
    );
  }

  .profile-header {
    position: relative;
    background: var(--bg-primary);
    border-bottom: 1px solid var(--border-color);
    padding: 0 1rem 1rem 1rem;
  }

  .avatar-section {
    position: relative;
    height: 60px;
    display: flex;
    align-items: flex-end;
  }

  .avatar-link {
    display: block;
    border-radius: 50%;
    border: 4px solid var(--bg-primary);
    background: var(--bg-primary);
  }

  .avatar {
    width: 120px;
    height: 120px;
    border-radius: 50%;
    object-fit: cover;
    display: block;
    transition: transform 0.2s;
  }

  .avatar:hover {
    transform: scale(1.05);
  }

  .header-content {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
    margin-top: 1rem;
  }

  .profile-info {
    flex: 1;
    min-width: 0;
  }

  .name-section {
    margin-bottom: 1rem;
  }

  .name {
    font-size: 1.5rem;
    font-weight: 700;
    margin: 0 0 0.25rem 0;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    color: var(--text-primary);
  }

  .verified-icon {
    width: 20px;
    height: 20px;
    flex-shrink: 0;
  }

  .badge {
    font-size: 0.8rem;
    padding: 0.25rem 0.75rem;
    border: 1px solid var(--border-color);
    border-radius: 999px;
    color: var(--text-secondary);
    background: var(--bg-secondary);
    transition: all 0.2s;
    cursor: pointer;
  }

  .badge:hover {
    border-color: var(--accent-color);
    color: var(--accent-color);
  }

  .username {
    font-size: 0.95rem;
    color: var(--text-secondary);
    margin: 0;
  }

  .profile-meta {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .joined {
    font-size: 0.9rem;
    color: var(--text-secondary);
    margin: 0;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .meta-icon {
    font-size: 0.85rem;
  }

  .stats {
    display: flex;
    gap: 1rem;
  }

  .stat-item {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 0;
    display: flex;
    align-items: center;
    gap: 0.25rem;
    transition: color 0.2s;
  }

  .stat-item:hover {
    color: var(--text-primary);
  }

  .stat-number {
    color: var(--text-primary);
    font-weight: 700;
  }

  .stat-label {
    font-size: 0.9rem;
  }

  .actions {
    flex-shrink: 0;
  }

  .edit-btn {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 999px;
    padding: 0.5rem 1.5rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
    color: var(--text-primary);
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.9rem;
  }

  .edit-btn:hover {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
    color: var(--accent-color);
  }

  .btn-icon {
    font-size: 1rem;
  }

  .tabs {
    display: flex;
    margin-top: 1.5rem;
    border-bottom: 1px solid var(--border-color);
    overflow-x: auto;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }

  .tabs::-webkit-scrollbar {
    display: none;
  }

  .tab {
    flex: 0 0 auto;
    background: none;
    border: none;
    padding: 1rem 1.5rem;
    font-size: 0.9rem;
    color: var(--text-secondary);
    position: relative;
    cursor: pointer;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-weight: 500;
    border-bottom: 3px solid transparent;
  }

  .tab:hover {
    color: var(--text-primary);
    background: var(--bg-tertiary);
  }

  .tab.active {
    color: var(--accent-color);
    border-bottom-color: var(--accent-color);
  }

  .tab-icon {
    font-size: 1rem;
  }

  .tab-content {
    padding: 2rem 1rem;
    min-height: 400px;
  }

  .content-placeholder {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 300px;
    text-align: center;
    color: var(--text-secondary);
  }

  .placeholder-icon {
    font-size: 3rem;
    margin-bottom: 1rem;
    opacity: 0.7;
  }

  .content-placeholder h3 {
    margin: 0 0 0.5rem 0;
    color: var(--text-primary);
    font-size: 1.25rem;
  }

  .content-placeholder p {
    margin: 0;
    font-size: 1rem;
    line-height: 1.5;
  }

  @media (max-width: 1024px) {
    .header-content {
      flex-direction: column;
      align-items: stretch;
      gap: 1rem;
    }

    .actions {
      align-self: center;
    }

    .edit-btn {
      width: 100%;
      justify-content: center;
    }
  }

  @media (max-width: 768px) {
    .header-bg {
      height: 150px;
    }

    .avatar {
      width: 80px;
      height: 80px;
    }

    .profile-header {
      padding: 0 0.75rem 1rem 0.75rem;
    }

    .name {
      font-size: 1.25rem;
    }

    .stats {
      gap: 0.75rem;
    }

    .tabs {
      margin-top: 1rem;
      gap: 0;
    }

    .tab {
      padding: 0.75rem 1rem;
      font-size: 0.85rem;
    }

    .tab-text {
      display: none;
    }

    .tab-content {
      padding: 1.5rem 0.75rem;
    }
  }

  @media (max-width: 480px) {
    .nav-bar {
      padding: 0.5rem 0.75rem;
    }

    .title {
      font-size: 1.1rem;
    }

    .post-count {
      font-size: 0.8rem;
    }

    .avatar {
      width: 70px;
      height: 70px;
    }

    .name {
      font-size: 1.1rem;
    }

    .header-content {
      gap: 0.75rem;
    }

    .profile-meta {
      gap: 0.5rem;
    }

    .tab {
      padding: 0.75rem 0.5rem;
      min-width: 60px;
    }

    .tab-icon {
      font-size: 0.9rem;
    }

    .content-placeholder {
      min-height: 200px;
      padding: 1rem;
    }

    .placeholder-icon {
      font-size: 2rem;
    }
  }
</style>
