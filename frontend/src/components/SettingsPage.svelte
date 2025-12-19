<script lang="ts">
  import { onMount } from "svelte";
  import { userSession } from "../store/userSession";
  import { get } from "svelte/store";

  let activeTab:
    | "security"
    | "display"
    | "account"
    | "blocked"
    | "notifications" = "security";

  // Security settings - GET FROM STORE
  let isPrivateAccount = false;

  // Display settings
  let fontSize = "medium";
  let fontColor = "#ffffff";

  // Account settings
  let showDeactivateConfirm = false;

  // Blocked accounts - REAL DATA FROM API
  let blockedAccounts: Array<{
    id: string;
    name: string;
    username: string;
    profile_picture_url: string;
  }> = [];
  let loadingBlocked = false;

  // Notification preferences
  let notifications = {
    like: true,
    repost: true,
    follow: true,
    mentions: true,
    community: false,
  };

  // LOAD INITIAL DATA FROM STORE
  onMount(async () => {
    const session = get(userSession);
    isPrivateAccount = session.is_private || false;

    // Load blocked users
    await loadBlockedUsers();
  });

  function switchTab(tab: typeof activeTab) {
    activeTab = tab;

    // Load data when switching to blocked tab
    if (tab === "blocked" && blockedAccounts.length === 0) {
      loadBlockedUsers();
    }
  }

  // IMPLEMENT SAVE SECURITY SETTINGS
  async function saveSecuritySettings() {
    try {
      const session = get(userSession);
      const token = localStorage.getItem("access_token");

      console.log("🔍 Token debug:", {
        token_exists: !!token,
        token_length: token?.length,
        session_logged_in: session.isLoggedIn,
      });

      if (!token) {
        alert("❌ No authentication token found. Please login again.");
        return;
      }

      const formData = new FormData();
      formData.append("name", session.name || "");
      formData.append("username", session.username || "");
      formData.append("email", session.email || "");
      formData.append("gender", session.gender || "");
      formData.append("date_of_birth", session.date_of_birth || "");
      formData.append("bio", session.bio || "");
      formData.append("profile_picture_url", session.profile_picture_url || "");
      formData.append("banner_url", session.banner_url || "");
      formData.append("security_question", session.security_question || "");
      formData.append(
        "subscribe_newsletter",
        (session.subscribe_newsletter || false).toString()
      );
      formData.append("is_private", isPrivateAccount.toString());

      const res = await fetch("http://localhost:8080/update-profile", {
        method: "PATCH",
        headers: {
          Authorization: `Bearer ${token}`,
        },
        body: formData,
      });

      if (res.ok) {
        const data = await res.json();
        console.log("✅ Response data:", data);

        userSession.update((session) => ({
          ...session,
          is_private: isPrivateAccount,
        }));

        alert("✅ Security settings saved successfully!");
      } else {
        const errorText = await res.text();
        console.error("❌ Save error:", res.status, errorText);

        if (res.status === 401) {
          alert("❌ Authentication failed. Please login again.");
        } else {
          alert(
            `❌ Failed to save security settings: ${res.status} ${errorText}`
          );
        }
      }
    } catch (error) {
      console.error("Error saving security settings:", error);
      alert("❌ Error saving security settings: " + error.message);
    }
  }

  async function loadBlockedUsers() {
    const session = get(userSession);
    if (!session.id) return;

    loadingBlocked = true;
    try {
      const res = await fetch(
        `http://localhost:8080/api/auth/blocked-users?user_id=${session.id}&page=1&limit=50`,
        {
          headers: {
            Authorization: `Bearer ${localStorage.getItem("access_token")}`,
          },
        }
      );

      if (res.ok) {
        const data = await res.json();
        blockedAccounts = data.blocked_users || [];
      } else {
        const errorText = await res.text();
        console.error(
          "❌ Failed to load blocked users:",
          res.status,
          errorText
        );
      }
    } catch (error) {
      console.error("Error loading blocked users:", error);
    } finally {
      loadingBlocked = false;
    }
  }

  async function unblockUser(userId: string) {
    const session = get(userSession);
    if (!session.id) return;

    const payload = {
      blocker_user_id: Number(session.id),
      blocked_user_id: Number(userId),
    };

    try {
      const res = await fetch("http://localhost:8080/api/auth/unblock-user", {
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
          blockedAccounts = blockedAccounts.filter(
            (user) => user.id !== userId
          );
          alert("✅ User unblocked successfully!");
          await loadBlockedUsers();
        } else {
          alert(`❌ ${data.message || "Failed to unblock user"}`);
        }
      } else {
        const errorText = await res.text();
        console.error("❌ Unblock HTTP error:", res.status, errorText);
        alert("❌ Failed to unblock user");
      }
    } catch (error) {
      console.error("❌ Unblock exception:", error);
      alert("❌ Error unblocking user");
    }
  }

  function saveDisplaySettings() {
    // TODO: Save to backend
    alert("Display settings saved!");
  }

  function deactivateAccount() {
    if (
      confirm(
        "Are you sure you want to deactivate your account? This action cannot be undone."
      )
    ) {
      // TODO: Deactivate account
      alert("Account deactivated!");
      showDeactivateConfirm = false;
    }
  }

  function saveNotificationSettings() {
    // TODO: Save to backend
    alert("Notification settings saved!");
  }
</script>

<div class="settings-container">
  <div class="settings-header">
    <div class="header-icon">⚙️</div>
    <h1>Settings</h1>
    <p>Manage your account preferences and privacy settings</p>
  </div>

  <!-- Tab Navigation -->
  <nav class="tab-container" role="tablist">
    <button
      class="tab-button"
      class:active={activeTab === "security"}
      on:click={() => switchTab("security")}
      role="tab"
      aria-selected={activeTab === "security"}
    >
      <span class="tab-icon">🔒</span>
      <span class="tab-text">Security</span>
    </button>
    <button
      class="tab-button"
      class:active={activeTab === "display"}
      on:click={() => switchTab("display")}
      role="tab"
      aria-selected={activeTab === "display"}
    >
      <span class="tab-icon">🎨</span>
      <span class="tab-text">Display</span>
    </button>
    <button
      class="tab-button"
      class:active={activeTab === "account"}
      on:click={() => switchTab("account")}
      role="tab"
      aria-selected={activeTab === "account"}
    >
      <span class="tab-icon">👤</span>
      <span class="tab-text">Your Account</span>
    </button>
    <button
      class="tab-button"
      class:active={activeTab === "blocked"}
      on:click={() => switchTab("blocked")}
      role="tab"
      aria-selected={activeTab === "blocked"}
    >
      <span class="tab-icon">🚫</span>
      <span class="tab-text">Blocked Accounts</span>
    </button>
    <button
      class="tab-button"
      class:active={activeTab === "notifications"}
      on:click={() => switchTab("notifications")}
      role="tab"
      aria-selected={activeTab === "notifications"}
    >
      <span class="tab-icon">🔔</span>
      <span class="tab-text">Notifications</span>
    </button>
  </nav>

  <!-- Tab Content -->
  <main class="tab-content" role="tabpanel">
    {#if activeTab === "security"}
      <div class="settings-section">
        <div class="section-header">
          <h2>🔒 Security Settings</h2>
          <p>Control your account privacy and security preferences</p>
        </div>

        <div class="setting-item">
          <div class="setting-info">
            <h3>Account Privacy</h3>
            <p>Control who can view your content and profile</p>
          </div>
          <div class="setting-control">
            <label class="toggle-switch">
              <input type="checkbox" bind:checked={isPrivateAccount} />
              <span class="slider"></span>
            </label>
            <span class="toggle-label">
              {isPrivateAccount ? "Private Account" : "Public Account"}
            </span>
          </div>
        </div>

        <div class="section-actions">
          <button class="save-btn" on:click={saveSecuritySettings}>
            <span class="btn-icon">💾</span>
            Save Security Settings
          </button>
        </div>
      </div>
    {:else if activeTab === "display"}
      <div class="settings-section">
        <div class="section-header">
          <h2>🎨 Display Settings</h2>
          <p>Customize your viewing experience</p>
        </div>

        <div class="setting-item">
          <div class="setting-info">
            <h3>Font Size</h3>
            <p>Choose your preferred font size for better readability</p>
          </div>
          <div class="setting-control">
            <select bind:value={fontSize} class="select-input">
              <option value="small">Small</option>
              <option value="medium">Medium</option>
              <option value="large">Large</option>
              <option value="extra-large">Extra Large</option>
            </select>
          </div>
        </div>

        <div class="setting-item">
          <div class="setting-info">
            <h3>Font Color</h3>
            <p>Customize your text color</p>
          </div>
          <div class="setting-control">
            <input type="color" bind:value={fontColor} class="color-input" />
            <div
              class="color-preview"
              style="background-color: {fontColor}"
            ></div>
          </div>
        </div>

        <div class="section-actions">
          <button class="save-btn" on:click={saveDisplaySettings}>
            <span class="btn-icon">💾</span>
            Save Display Settings
          </button>
        </div>
      </div>
    {:else if activeTab === "account"}
      <div class="settings-section">
        <div class="section-header">
          <h2>👤 Your Account</h2>
          <p>Manage your account settings</p>
        </div>

        <div class="setting-item danger-zone">
          <div class="setting-info">
            <h3>⚠️ Deactivate Account</h3>
            <p>
              Permanently deactivate your account. This action cannot be undone.
            </p>
          </div>
          <div class="setting-control">
            <button
              class="danger-btn"
              on:click={() => (showDeactivateConfirm = true)}
            >
              <span class="btn-icon">🗑️</span>
              Deactivate Account
            </button>
          </div>
        </div>

        {#if showDeactivateConfirm}
          <div class="confirm-dialog">
            <div class="confirm-header">
              <span class="confirm-icon">⚠️</span>
              <h3>Are you sure?</h3>
            </div>
            <p>
              This will permanently deactivate your account and delete all your
              data.
            </p>
            <div class="confirm-actions">
              <button
                class="cancel-btn"
                on:click={() => (showDeactivateConfirm = false)}
              >
                Cancel
              </button>
              <button class="danger-btn" on:click={deactivateAccount}>
                Yes, Deactivate
              </button>
            </div>
          </div>
        {/if}
      </div>
    {:else if activeTab === "blocked"}
      <div class="settings-section">
        <div class="section-header">
          <h2>🚫 Blocked Accounts</h2>
          <p>Manage users you've blocked</p>
        </div>

        {#if loadingBlocked}
          <div class="loading-state">
            <div class="loading-spinner"></div>
            <p>Loading blocked accounts...</p>
          </div>
        {:else if blockedAccounts.length === 0}
          <div class="empty-state">
            <div class="empty-icon">🚫</div>
            <h3>No blocked accounts</h3>
            <p>You haven't blocked any accounts yet.</p>
          </div>
        {:else}
          <div class="blocked-list">
            {#each blockedAccounts as user (user.id)}
              <div class="blocked-user">
                <img
                  src={user.profile_picture_url || "/avatar.png"}
                  alt="{user.name}'s avatar"
                  class="user-avatar"
                  loading="lazy"
                />
                <div class="user-info">
                  <h4 class="user-name">{user.name}</h4>
                  <p class="user-username">@{user.username}</p>
                </div>
                <button
                  class="unblock-btn"
                  on:click={() => unblockUser(user.user_id || user.id)}
                  aria-label="Unblock {user.name}"
                >
                  <span class="btn-icon">🔓</span>
                  Unblock
                </button>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {:else if activeTab === "notifications"}
      <div class="settings-section">
        <div class="section-header">
          <h2>🔔 Notification Preferences</h2>
          <p>Choose which notifications you want to receive</p>
        </div>

        <div class="notification-list">
          <div class="notification-item">
            <div class="notification-info">
              <h3>👍 Likes</h3>
              <p>When someone likes your posts</p>
            </div>
            <label class="toggle-switch">
              <input type="checkbox" bind:checked={notifications.like} />
              <span class="slider"></span>
            </label>
          </div>

          <div class="notification-item">
            <div class="notification-info">
              <h3>🔄 Reposts</h3>
              <p>When someone reposts your content</p>
            </div>
            <label class="toggle-switch">
              <input type="checkbox" bind:checked={notifications.repost} />
              <span class="slider"></span>
            </label>
          </div>

          <div class="notification-item">
            <div class="notification-info">
              <h3>👥 Follows</h3>
              <p>When someone follows you</p>
            </div>
            <label class="toggle-switch">
              <input type="checkbox" bind:checked={notifications.follow} />
              <span class="slider"></span>
            </label>
          </div>

          <div class="notification-item">
            <div class="notification-info">
              <h3>💬 Mentions</h3>
              <p>When someone mentions you in a post</p>
            </div>
            <label class="toggle-switch">
              <input type="checkbox" bind:checked={notifications.mentions} />
              <span class="slider"></span>
            </label>
          </div>

          <div class="notification-item">
            <div class="notification-info">
              <h3>👥 Community</h3>
              <p>Updates from communities you've joined</p>
            </div>
            <label class="toggle-switch">
              <input type="checkbox" bind:checked={notifications.community} />
              <span class="slider"></span>
            </label>
          </div>
        </div>

        <div class="section-actions">
          <button class="save-btn" on:click={saveNotificationSettings}>
            <span class="btn-icon">💾</span>
            Save Notification Settings
          </button>
        </div>
      </div>
    {/if}
  </main>
</div>

<style>
  :root {
    --bg-primary: #0d1117;
    --bg-secondary: #161b22;
    --bg-tertiary: #21262d;
    --text-primary: #c9d1d9;
    --text-secondary: #f0f6fc;
    --border-color: #30363d;
    --accent-color: #1da1f2;
    --accent-hover: #0d8ae0;
    --danger-color: #e74c3c;
    --danger-hover: #c0392b;
  }

  @keyframes spin {
    0% {
      transform: rotate(0deg);
    }
    100% {
      transform: rotate(360deg);
    }
  }

  .settings-container {
    max-width: 900px;
    margin: 0 auto;
    padding: 2rem;
    color: var(--text-primary);
    background: var(--bg-primary);
    min-height: 100vh;
  }

  .settings-header {
    text-align: center;
    margin-bottom: 2.5rem;
    padding-bottom: 1.5rem;
    border-bottom: 1px solid var(--border-color);
  }

  .header-icon {
    font-size: 3rem;
    margin-bottom: 1rem;
    display: inline-block;
  }

  .settings-header h1 {
    font-size: 2.5rem;
    margin: 0 0 0.75rem 0;
    font-weight: 700;
    color: var(--text-primary);
  }

  .settings-header p {
    color: var(--text-secondary);
    margin: 0;
    font-size: 1.1rem;
  }

  .tab-container {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
    gap: 0.75rem;
    margin-bottom: 2rem;
    background: var(--bg-secondary);
    padding: 0.5rem;
    border-radius: 1rem;
    border: 1px solid var(--border-color);
  }

  .tab-button {
    background: transparent;
    border: none;
    color: var(--text-secondary);
    padding: 1rem 1.25rem;
    border-radius: 0.75rem;
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 0.9rem;
    font-weight: 600;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    justify-content: center;
  }

  .tab-button:hover {
    background: var(--bg-tertiary);
    color: var(--text-primary);
  }

  .tab-button.active {
    background: var(--accent-color);
    color: white;
  }

  .tab-icon {
    font-size: 1.1rem;
  }

  .tab-content {
    min-height: 500px;
  }

  .settings-section {
    background: var(--bg-secondary);
    border-radius: 1rem;
    border: 1px solid var(--border-color);
    padding: 2rem;
  }

  .section-header {
    margin-bottom: 2rem;
    padding-bottom: 1rem;
    border-bottom: 1px solid var(--border-color);
  }

  .section-header h2 {
    margin: 0 0 0.5rem 0;
    font-size: 1.75rem;
    font-weight: 600;
    color: var(--text-primary);
  }

  .section-header p {
    color: var(--text-secondary);
    margin: 0;
    font-size: 1rem;
    line-height: 1.5;
  }

  .setting-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.5rem 0;
    border-bottom: 1px solid var(--border-color);
  }

  .setting-item:last-child {
    border-bottom: none;
  }

  .setting-info h3 {
    margin: 0 0 0.5rem 0;
    font-size: 1.2rem;
    font-weight: 600;
    color: var(--text-primary);
  }

  .setting-info p {
    margin: 0;
    color: var(--text-secondary);
    font-size: 0.95rem;
    line-height: 1.4;
  }

  .setting-control {
    display: flex;
    align-items: center;
    gap: 1rem;
    flex-shrink: 0;
  }

  .toggle-switch {
    position: relative;
    display: inline-block;
    width: 56px;
    height: 28px;
  }

  .toggle-switch input {
    opacity: 0;
    width: 0;
    height: 0;
  }

  .slider {
    position: absolute;
    cursor: pointer;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: var(--bg-tertiary);
    transition: 0.3s;
    border-radius: 28px;
    border: 1px solid var(--border-color);
  }

  .slider:before {
    position: absolute;
    content: "";
    height: 20px;
    width: 20px;
    left: 4px;
    bottom: 3px;
    background-color: var(--text-primary);
    transition: 0.3s;
    border-radius: 50%;
  }

  input:checked + .slider {
    background-color: var(--accent-color);
    border-color: var(--accent-color);
  }

  input:checked + .slider:before {
    transform: translateX(28px);
    background-color: white;
  }

  .toggle-label {
    font-size: 0.9rem;
    color: var(--text-secondary);
    font-weight: 500;
  }

  .select-input {
    background: var(--bg-tertiary);
    border: 1px solid var(--border-color);
    color: var(--text-primary);
    padding: 0.75rem 1rem;
    border-radius: 0.5rem;
    font-size: 0.9rem;
    cursor: pointer;
    transition: all 0.2s;
    min-width: 150px;
  }

  .select-input:focus {
    outline: none;
    border-color: var(--accent-color);
    box-shadow: 0 0 0 2px rgba(29, 161, 242, 0.2);
  }

  .color-input {
    width: 48px;
    height: 48px;
    border: 2px solid var(--border-color);
    border-radius: 0.75rem;
    cursor: pointer;
    background: none;
    transition: border-color 0.2s;
  }

  .color-input:hover {
    border-color: var(--accent-color);
  }

  .color-preview {
    width: 28px;
    height: 28px;
    border-radius: 50%;
    border: 2px solid var(--border-color);
  }

  .save-btn {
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

  .save-btn:hover {
    background: var(--accent-hover);
    transform: translateY(-1px);
  }

  .btn-icon {
    font-size: 1rem;
  }

  .section-actions {
    margin-top: 2rem;
    padding-top: 1.5rem;
    border-top: 1px solid var(--border-color);
    text-align: center;
  }

  .danger-zone {
    border: 1px solid var(--danger-color);
    border-radius: 0.75rem;
    padding: 1.5rem;
    background: rgba(231, 76, 60, 0.05);
  }

  .danger-btn {
    background: var(--danger-color);
    color: white;
    border: none;
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 700;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .danger-btn:hover {
    background: var(--danger-hover);
    transform: translateY(-1px);
  }

  .confirm-dialog {
    background: var(--bg-tertiary);
    border-radius: 0.75rem;
    padding: 2rem;
    margin-top: 1.5rem;
    border: 1px solid var(--border-color);
  }

  .confirm-header {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    margin-bottom: 1rem;
  }

  .confirm-icon {
    font-size: 1.5rem;
    color: var(--danger-color);
  }

  .confirm-dialog h3 {
    margin: 0;
    color: var(--danger-color);
    font-size: 1.25rem;
  }

  .confirm-dialog p {
    margin: 0 0 1.5rem 0;
    color: var(--text-secondary);
    line-height: 1.5;
  }

  .confirm-actions {
    display: flex;
    gap: 1rem;
    justify-content: flex-end;
  }

  .cancel-btn {
    background: var(--bg-secondary);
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

  .empty-state,
  .loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 300px;
    text-align: center;
    color: var(--text-secondary);
  }

  .empty-icon {
    font-size: 4rem;
    margin-bottom: 1.5rem;
    opacity: 0.7;
  }

  .loading-spinner {
    width: 48px;
    height: 48px;
    border: 4px solid var(--border-color);
    border-top: 4px solid var(--accent-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 1.5rem;
  }

  .blocked-list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .blocked-user {
    display: flex;
    align-items: center;
    gap: 1rem;
    padding: 1.25rem;
    background: var(--bg-tertiary);
    border-radius: 0.75rem;
    border: 1px solid var(--border-color);
    transition: all 0.2s;
  }

  .blocked-user:hover {
    background: var(--bg-primary);
  }

  .user-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid var(--border-color);
    flex-shrink: 0;
  }

  .user-info {
    flex: 1;
    min-width: 0;
  }

  .user-name {
    margin: 0 0 0.25rem 0;
    font-size: 1.1rem;
    font-weight: 600;
    color: var(--text-primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user-username {
    margin: 0;
    color: var(--text-secondary);
    font-size: 0.9rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .unblock-btn {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.75rem 1.25rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-shrink: 0;
  }

  .unblock-btn:hover {
    background: var(--accent-hover);
  }

  .notification-list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .notification-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.5rem;
    background: var(--bg-tertiary);
    border-radius: 0.75rem;
    border: 1px solid var(--border-color);
    transition: all 0.2s;
  }

  .notification-item:hover {
    background: var(--bg-primary);
  }

  .notification-info h3 {
    margin: 0 0 0.5rem 0;
    font-size: 1.1rem;
    font-weight: 600;
    color: var(--text-primary);
  }

  .notification-info p {
    margin: 0;
    color: var(--text-secondary);
    font-size: 0.95rem;
    line-height: 1.4;
  }

  @media (max-width: 768px) {
    .settings-container {
      padding: 1rem;
    }

    .settings-header h1 {
      font-size: 2rem;
    }

    .tab-container {
      grid-template-columns: 1fr;
      gap: 0.5rem;
    }

    .tab-button {
      padding: 1rem;
      justify-content: flex-start;
    }

    .settings-section {
      padding: 1.5rem;
    }

    .setting-item {
      flex-direction: column;
      align-items: flex-start;
      gap: 1rem;
      padding: 1rem 0;
    }

    .setting-control {
      width: 100%;
      justify-content: space-between;
    }

    .confirm-actions {
      flex-direction: column;
    }

    .blocked-user {
      flex-direction: column;
      align-items: flex-start;
      gap: 1rem;
      padding: 1rem;
    }

    .notification-item {
      flex-direction: column;
      align-items: flex-start;
      gap: 1rem;
      padding: 1rem;
    }
  }

  @media (max-width: 480px) {
    .settings-header {
      margin-bottom: 1.5rem;
    }

    .header-icon {
      font-size: 2rem;
    }

    .settings-header h1 {
      font-size: 1.75rem;
    }

    .tab-text {
      display: none;
    }

    .tab-container {
      grid-template-columns: repeat(5, 1fr);
    }

    .tab-button {
      flex-direction: column;
      gap: 0.25rem;
      padding: 0.75rem 0.5rem;
    }

    .settings-section {
      padding: 1rem;
    }
  }
</style>
