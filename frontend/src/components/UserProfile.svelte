<script lang="ts">
  import { onMount } from "svelte";
  import { get } from "svelte/store";
  import { currentViewedUsername } from "../store/currentPage";
  import { userSession } from "../store/userSession";

  let isFollowing = false;
  let followerCount = 0;
  let followingCount = 0;
  let isBlocked = false;
  let isCheckingBlockStatus = false;

  type User = {
    id: number;
    name: string;
    username: string;
    email: string;
    bio: string;
    banner_url: string;
    profile_picture_url: string;
    joined_at: string;
    is_verified: boolean;
  };

  let username = "";
  let user: User | null = null;
  let tab: "posts" | "replies" | "media" = "posts";
  let showReport = false;
  let reportReason = "";

  onMount(async () => {
    const viewed = get(currentViewedUsername);
    username = viewed || "";

    const res = await fetch(`http://localhost:8080/api/users/${username}`);
    user = await res.json();

    if (user?.username) {
      const countRes = await fetch(
        `http://localhost:8080/api/users/${user.username}/follow-count`
      );
      if (countRes.ok) {
        const data = await countRes.json();
        followerCount = data.followers ?? 0;
        followingCount = data.following ?? 0;
      }
    }

    const currentUser = get(userSession);
    if (user?.id && currentUser?.id && currentUser.id !== user.id) {
      // Check follow status
      const res = await fetch(
        `http://localhost:8080/api/check-follow?follower_id=${currentUser.id}&following_username=${username}`
      );
      const data = await res.json();
      isFollowing = data.is_following;

      // Check block status
      await checkBlockStatus();
    }
  });

  async function checkBlockStatus() {
    console.log("🔍 [Frontend] checkBlockStatus started");

    const currentUser = get(userSession);
    if (!user?.id || !currentUser?.id) {
      console.log("❌ [Frontend] Missing user data", {
        user: user?.id,
        currentUser: currentUser?.id,
      });
      return;
    }

    isCheckingBlockStatus = true;
    try {
      const payload = {
        user_id_1: Number(currentUser.id),
        user_id_2: Number(user.id),
      };

      console.log("🔍 [Frontend] Payload before fetch:", payload);

      const res = await fetch(
        `http://localhost:8080/api/auth/check-block-status`,
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${localStorage.getItem("access_token")}`,
          },
          body: JSON.stringify(payload),
        }
      );

      console.log("🔍 [Frontend] Response status:", res.status);

      if (res.ok) {
        const data = await res.json();
        console.log("✅ [Frontend] Response data:", data);
        isBlocked = data.user1_blocked_user2;
      } else {
        const errorText = await res.text();
        console.error("❌ [Frontend] Error response:", res.status, errorText);
      }
    } catch (error) {
      console.error("❌ [Frontend] Fetch error:", error);
    } finally {
      isCheckingBlockStatus = false;
    }
  }

  async function toggleFollow() {
    const currentUser = get(userSession);
    if (!user?.id || !currentUser?.id) return;

    const payload = {
      follower_id: Number(currentUser.id),
      following_id: Number(user.id),
    };

    const endpoint = isFollowing ? "unfollow" : "follow";

    const res = await fetch(`http://localhost:8080/api/${endpoint}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });

    if (res.ok) {
      isFollowing = !isFollowing;
      // Refresh count
      const countRes = await fetch(
        `http://localhost:8080/api/users/${user.username}/follow-count`
      );
      if (countRes.ok) {
        const data = await countRes.json();
        followerCount = data.followers ?? 0;
        followingCount = data.following ?? 0;
      }
    } else {
      alert("❌ Failed to toggle follow");
    }
  }

  function formatJoinedDate(dateStr: string) {
    const date = new Date(dateStr);
    return date.toLocaleDateString("en-US", { year: "numeric", month: "long" });
  }

  async function toggleBlockUser() {
    const currentUser = get(userSession);
    if (!user?.id || !currentUser?.id) {
      alert("⚠️ Unable to block user");
      return;
    }

    try {
      const endpoint = isBlocked ? "unblock-user" : "block-user";
      const payload = {
        blocker_user_id: Number(currentUser.id),
        blocked_user_id: Number(user.id),
      };

      console.log(`🚫 ${endpoint} payload:`, payload);

      const res = await fetch(`http://localhost:8080/api/auth/${endpoint}`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${localStorage.getItem("access_token")}`,
        },
        body: JSON.stringify(payload),
      });

      if (res.ok) {
        const data = await res.json();
        if (data.success) {
          isBlocked = !isBlocked;

          if (isBlocked && isFollowing) {
            await toggleFollow();
          }

          alert(
            isBlocked
              ? "🚫 User blocked successfully"
              : "✅ User unblocked successfully"
          );
        } else {
          alert(`❌ ${data.message || "Failed to update block status"}`);
        }
      } else {
        alert("❌ Failed to update block status");
      }
    } catch (error) {
      console.error("Error blocking/unblocking user:", error);
      alert("❌ Error updating block status");
    }
  }

  async function submitReport() {
    const currentUser = get(userSession);
    if (!currentUser?.id || !user?.id || !reportReason.trim()) {
      alert("⚠️ Report reason required.");
      return;
    }

    const payload = {
      reporter_user_id: currentUser.id,
      reported_user_id: Number(user.id),
      reason: reportReason.trim(),
    };

    console.log("📤 Submitting report:", payload);

    try {
      const res = await fetch("http://localhost:8080/api/report-user", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });

      const responseBody = await res.text();
      console.log("🧾 Server response:", res.status, responseBody);

      if (res.ok) {
        alert("📝 Report submitted successfully!");
      } else {
        alert("❌ Failed to submit report.");
      }
    } catch (err) {
      console.error("❌ Report submission error:", err);
      alert("Error submitting report.");
    }

    showReport = false;
    reportReason = "";
  }

  function formatCount(count: number): string {
    if (count === 0) return "0";
    if (count < 1000) return count.toString();
    if (count < 1000000) return `${(count / 1000).toFixed(1)}K`;
    return `${(count / 1000000).toFixed(1)}M`;
  }
</script>

{#if user}
  <div class="profile-page">
    <div class="profile-banner">
      <a
        href={user.banner_url || "/default-banner.jpg"}
        target="_blank"
        rel="noopener noreferrer"
        class="banner-link"
      >
        <div
          class="header-bg"
          style="background-image: url({user.banner_url ||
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
          href={user.profile_picture_url || "/avatar.png"}
          target="_blank"
          rel="noopener noreferrer"
          class="avatar-link"
        >
          <img
            class="avatar"
            src={user.profile_picture_url || "/avatar.png"}
            alt="{user.name}'s avatar"
            loading="lazy"
          />
        </a>
      </div>

      <div class="user-info">
        <div class="user-name-section">
          <h1 class="user-name">
            {user.name}
            {#if user.is_verified}
              <img
                src="/verified.png"
                class="verified-icon"
                alt="Verified account"
              />
            {/if}
          </h1>
          <p class="username">@{user.username}</p>
        </div>

        {#if user.bio}
          <p class="bio">{user.bio}</p>
        {:else}
          <p class="bio empty">No bio available</p>
        {/if}

        <div class="meta-info">
          <div class="joined-date">
            <span class="meta-icon">📅</span>
            <span>Joined {formatJoinedDate(user.joined_at)}</span>
          </div>

          <div class="follow-stats">
            <button class="stat-item" aria-label="Following count">
              <strong class="stat-number">{formatCount(followingCount)}</strong>
              <span class="stat-label">Following</span>
            </button>
            <button class="stat-item" aria-label="Followers count">
              <strong class="stat-number">{formatCount(followerCount)}</strong>
              <span class="stat-label">Followers</span>
            </button>
          </div>
        </div>
      </div>

      <div class="profile-actions">
        {#if user && String(get(userSession)?.id) !== String(user.id)}
          {#if !isBlocked}
            <button
              class="action-btn follow-btn"
              class:following={isFollowing}
              on:click={toggleFollow}
              aria-label="{isFollowing ? 'Unfollow' : 'Follow'} {user.name}"
            >
              <span class="btn-icon">{isFollowing ? "✓" : "+"}</span>
              {isFollowing ? "Following" : "Follow"}
            </button>
          {/if}

          <button
            class="action-btn block-btn"
            class:blocked={isBlocked}
            on:click={toggleBlockUser}
            disabled={isCheckingBlockStatus}
            aria-label="{isBlocked ? 'Unblock' : 'Block'} {user.name}"
          >
            <span class="btn-icon">{isBlocked ? "🔓" : "🚫"}</span>
            {#if isCheckingBlockStatus}
              Loading...
            {:else if isBlocked}
              Unblock
            {:else}
              Block
            {/if}
          </button>

          <button
            class="action-btn report-btn"
            on:click={() => (showReport = true)}
            aria-label="Report {user.name}"
          >
            <span class="btn-icon">⚠️</span>
            Report
          </button>
        {/if}
      </div>
    </div>

    {#if isBlocked}
      <div class="status-message blocked-message">
        <div class="status-icon">🚫</div>
        <div class="status-content">
          <h3>You have blocked this user</h3>
          <p>You won't see their content in your feeds.</p>
        </div>
      </div>
    {/if}

    <nav class="profile-tabs" role="tablist">
      <button
        class="tab-btn"
        class:active={tab === "posts"}
        on:click={() => (tab = "posts")}
        role="tab"
        aria-selected={tab === "posts"}
      >
        <span class="tab-icon">📝</span>
        <span class="tab-text">Posts</span>
      </button>
      <button
        class="tab-btn"
        class:active={tab === "replies"}
        on:click={() => (tab = "replies")}
        role="tab"
        aria-selected={tab === "replies"}
      >
        <span class="tab-icon">💬</span>
        <span class="tab-text">Replies</span>
      </button>
      <button
        class="tab-btn"
        class:active={tab === "media"}
        on:click={() => (tab = "media")}
        role="tab"
        aria-selected={tab === "media"}
      >
        <span class="tab-icon">🖼️</span>
        <span class="tab-text">Media</span>
      </button>
    </nav>

    <main class="tab-content" role="tabpanel">
      {#if isBlocked}
        <div class="blocked-content">
          <div class="blocked-icon">🚫</div>
          <h3>Content hidden</h3>
          <p>You blocked this user. Content is hidden from view.</p>
          <button class="unblock-btn" on:click={toggleBlockUser}>
            <span class="btn-icon">🔓</span>
            Unblock to see content
          </button>
        </div>
      {:else if tab === "posts"}
        <div class="content-placeholder">
          <div class="placeholder-icon">📝</div>
          <h3>Posts</h3>
          <p>User posts will appear here</p>
        </div>
      {:else if tab === "replies"}
        <div class="content-placeholder">
          <div class="placeholder-icon">💬</div>
          <h3>Replies</h3>
          <p>User replies will appear here</p>
        </div>
      {:else if tab === "media"}
        <div class="media-grid">
          <div class="media-placeholder">
            <span class="media-icon">📸</span>
            <span>Media 1</span>
          </div>
          <div class="media-placeholder">
            <span class="media-icon">🖼️</span>
            <span>Media 2</span>
          </div>
          <div class="media-placeholder">
            <span class="media-icon">🎬</span>
            <span>Media 3</span>
          </div>
        </div>
      {/if}
    </main>

    {#if showReport}
      <div
        class="modal-overlay"
        on:click={() => (showReport = false)}
        on:keydown={(e) => e.key === "Escape" && (showReport = false)}
      >
        <div class="report-modal" on:click|stopPropagation>
          <div class="modal-header">
            <h3>Report User</h3>
            <button
              class="close-btn"
              on:click={() => (showReport = false)}
              aria-label="Close modal"
            >
              ×
            </button>
          </div>

          <div class="modal-content">
            <label for="report-reason" class="form-label">
              Why are you reporting this user?
            </label>
            <textarea
              id="report-reason"
              class="report-textarea"
              bind:value={reportReason}
              placeholder="Please provide details about why you're reporting this user..."
              rows="4"
            ></textarea>
          </div>

          <div class="modal-actions">
            <button class="cancel-btn" on:click={() => (showReport = false)}>
              Cancel
            </button>
            <button
              class="submit-btn"
              on:click={submitReport}
              disabled={!reportReason.trim()}
            >
              <span class="btn-icon">📝</span>
              Submit Report
            </button>
          </div>
        </div>
      </div>
    {/if}
  </div>
{:else}
  <div class="skeleton-profile">
    <div class="skeleton-banner"></div>
    <div class="skeleton-header">
      <div class="skeleton-avatar"></div>
      <div class="skeleton-info">
        <div class="skeleton-text long"></div>
        <div class="skeleton-text medium"></div>
        <div class="skeleton-text short"></div>
      </div>
    </div>
  </div>
{/if}

<style>
  .profile-page {
    color: var(--text-primary);
    background: var(--bg-primary);
    min-height: 100vh;
    max-width: 800px;
    margin: 0 auto;
  }

  .profile-banner {
    position: relative;
  }

  .banner-link {
    display: block;
    text-decoration: none;
  }

  .header-bg {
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
    padding: 0 1.5rem 1.5rem 1.5rem;
    background: var(--bg-primary);
    border-bottom: 1px solid var(--border-color);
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

  .user-info {
    margin-top: 1rem;
    margin-bottom: 1.5rem;
  }

  .user-name-section {
    margin-bottom: 1rem;
  }

  .user-name {
    font-size: 1.75rem;
    font-weight: 700;
    margin: 0 0 0.25rem 0;
    color: var(--text-primary);
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .verified-icon {
    width: 24px;
    height: 24px;
    flex-shrink: 0;
  }

  .username {
    color: var(--text-secondary);
    margin: 0;
    font-size: 1rem;
  }

  .bio {
    font-size: 1rem;
    color: var(--text-primary);
    line-height: 1.5;
    margin: 0 0 1rem 0;
  }

  .bio.empty {
    color: var(--text-secondary);
    font-style: italic;
  }

  .meta-info {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .joined-date {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    color: var(--text-secondary);
    font-size: 0.9rem;
  }

  .meta-icon {
    font-size: 0.9rem;
  }

  .follow-stats {
    display: flex;
    gap: 1.5rem;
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

  .profile-actions {
    position: absolute;
    top: 1rem;
    right: 1.5rem;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .action-btn {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    color: var(--text-primary);
    padding: 0.75rem 1.25rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.9rem;
    min-width: 120px;
    justify-content: center;
  }

  .action-btn:hover {
    background: var(--bg-tertiary);
    transform: translateY(-1px);
  }

  .action-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
    transform: none;
  }

  .follow-btn.following {
    background: var(--accent-color);
    color: white;
    border-color: var(--accent-color);
  }

  .follow-btn.following:hover {
    background: var(--accent-hover);
    border-color: var(--accent-hover);
  }

  .block-btn.blocked {
    background: var(--danger-color);
    color: white;
    border-color: var(--danger-color);
  }

  .block-btn.blocked:hover {
    background: var(--danger-hover);
    border-color: var(--danger-hover);
  }

  .report-btn:hover {
    border-color: var(--warning-color);
    color: var(--warning-color);
  }

  .btn-icon {
    font-size: 1rem;
  }

  .status-message {
    margin: 1.5rem;
    padding: 1.5rem;
    border-radius: 0.75rem;
    display: flex;
    align-items: center;
    gap: 1rem;
  }

  .blocked-message {
    background: rgba(231, 76, 60, 0.1);
    border: 1px solid var(--danger-color);
    color: var(--danger-color);
  }

  .status-icon {
    font-size: 2rem;
    flex-shrink: 0;
  }

  .status-content h3 {
    margin: 0 0 0.5rem 0;
    font-size: 1.1rem;
  }

  .status-content p {
    margin: 0;
    opacity: 0.9;
  }

  .profile-tabs {
    display: flex;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-secondary);
    overflow-x: auto;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }

  .profile-tabs::-webkit-scrollbar {
    display: none;
  }

  .tab-btn {
    flex: 1;
    background: none;
    border: none;
    color: var(--text-secondary);
    padding: 1rem 1.5rem;
    font-size: 0.9rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    border-bottom: 3px solid transparent;
    position: relative;
  }

  .tab-btn:hover {
    color: var(--text-primary);
    background: var(--bg-tertiary);
  }

  .tab-btn.active {
    color: var(--accent-color);
    border-bottom-color: var(--accent-color);
  }

  .tab-icon {
    font-size: 1rem;
  }

  .tab-content {
    min-height: 400px;
    padding: 2rem 1.5rem;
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
    font-size: 4rem;
    margin-bottom: 1.5rem;
    opacity: 0.7;
  }

  .content-placeholder h3 {
    margin: 0 0 0.75rem 0;
    color: var(--text-primary);
    font-size: 1.5rem;
  }

  .content-placeholder p {
    margin: 0;
    font-size: 1.1rem;
  }

  .blocked-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 300px;
    text-align: center;
    color: var(--text-secondary);
  }

  .blocked-icon {
    font-size: 4rem;
    margin-bottom: 1.5rem;
    color: var(--danger-color);
  }

  .blocked-content h3 {
    margin: 0 0 0.75rem 0;
    color: var(--text-primary);
    font-size: 1.5rem;
  }

  .blocked-content p {
    margin: 0 0 1.5rem 0;
    font-size: 1.1rem;
  }

  .unblock-btn {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .unblock-btn:hover {
    background: var(--accent-hover);
    transform: translateY(-1px);
  }

  .media-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 1rem;
  }

  .media-placeholder {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 0.75rem;
    height: 150px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    color: var(--text-secondary);
    transition: all 0.2s;
  }

  .media-placeholder:hover {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
  }

  .media-icon {
    font-size: 2rem;
  }

  .modal-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.7);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    padding: 1rem;
  }

  .report-modal {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 1rem;
    width: 100%;
    max-width: 500px;
    box-shadow: 0 12px 32px rgba(0, 0, 0, 0.3);
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.5rem 1.5rem 0 1.5rem;
  }

  .modal-header h3 {
    margin: 0;
    color: var(--text-primary);
    font-size: 1.25rem;
  }

  .close-btn {
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 1.5rem;
    cursor: pointer;
    padding: 0.25rem;
    border-radius: 50%;
    transition: all 0.2s;
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .close-btn:hover {
    background: var(--bg-tertiary);
    color: var(--text-primary);
  }

  .modal-content {
    padding: 1.5rem;
  }

  .form-label {
    display: block;
    margin-bottom: 0.75rem;
    font-weight: 600;
    color: var(--text-primary);
  }

  .report-textarea {
    width: 100%;
    min-height: 120px;
    padding: 0.75rem;
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    background: var(--bg-tertiary);
    color: var(--text-primary);
    font-size: 1rem;
    resize: vertical;
    transition: border-color 0.2s;
  }

  .report-textarea:focus {
    outline: none;
    border-color: var(--accent-color);
    box-shadow: 0 0 0 2px rgba(29, 161, 242, 0.2);
  }

  .report-textarea::placeholder {
    color: var(--text-secondary);
  }

  .modal-actions {
    display: flex;
    gap: 1rem;
    padding: 0 1.5rem 1.5rem 1.5rem;
    justify-content: flex-end;
  }

  .cancel-btn {
    background: var(--bg-tertiary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
  }

  .cancel-btn:hover {
    background: var(--bg-primary);
  }

  .submit-btn {
    background: var(--danger-color);
    color: white;
    border: none;
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .submit-btn:hover:not(:disabled) {
    background: var(--danger-hover);
    transform: translateY(-1px);
  }

  .submit-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
    transform: none;
  }

  .skeleton-profile {
    padding: 1.5rem;
  }

  .skeleton-banner {
    height: 200px;
    background: var(--bg-tertiary);
    border-radius: 0.75rem 0.75rem 0 0;
    animation: pulse 2s infinite;
  }

  .skeleton-header {
    display: flex;
    gap: 1rem;
    padding: 1rem;
    background: var(--bg-secondary);
    border-radius: 0 0 0.75rem 0.75rem;
    border: 1px solid var(--border-color);
    border-top: none;
  }

  .skeleton-avatar {
    width: 120px;
    height: 120px;
    border-radius: 50%;
    background: var(--bg-tertiary);
    animation: pulse 2s infinite;
    flex-shrink: 0;
  }

  .skeleton-info {
    flex: 1;
    padding-top: 1rem;
  }

  .skeleton-text {
    height: 16px;
    background: var(--bg-tertiary);
    border-radius: 0.25rem;
    margin-bottom: 0.75rem;
    animation: pulse 2s infinite;
  }

  .skeleton-text.long {
    width: 70%;
  }

  .skeleton-text.medium {
    width: 50%;
  }

  .skeleton-text.short {
    width: 30%;
  }

  @keyframes pulse {
    0%,
    100% {
      opacity: 1;
    }
    50% {
      opacity: 0.5;
    }
  }

  @media (max-width: 768px) {
    .profile-header {
      padding: 0 1rem 1rem 1rem;
    }

    .avatar {
      width: 80px;
      height: 80px;
    }

    .user-name {
      font-size: 1.5rem;
    }

    .profile-actions {
      position: static;
      flex-direction: row;
      justify-content: center;
      margin-top: 1rem;
    }

    .action-btn {
      min-width: auto;
      padding: 0.6rem 1rem;
      font-size: 0.85rem;
    }

    .tab-content {
      padding: 1.5rem 1rem;
    }

    .follow-stats {
      gap: 1rem;
    }

    .media-grid {
      grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
    }
  }

  @media (max-width: 480px) {
    .header-bg {
      height: 150px;
    }

    .profile-header {
      padding: 0 0.75rem 1rem 0.75rem;
    }

    .user-name {
      font-size: 1.25rem;
    }

    .profile-actions {
      flex-wrap: wrap;
      gap: 0.5rem;
    }

    .action-btn {
      flex: 1;
      min-width: 100px;
    }

    .tab-btn {
      padding: 0.75rem 1rem;
    }

    .tab-text {
      display: none;
    }

    .modal-overlay {
      padding: 0.5rem;
    }

    .modal-actions {
      flex-direction: column;
    }

    .media-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
