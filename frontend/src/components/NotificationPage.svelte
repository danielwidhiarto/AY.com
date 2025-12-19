<script lang="ts">
  import { onMount } from "svelte";
  import { currentPage, currentViewedUsername } from "../store/currentPage";

  let activeTab: "all" | "mentions" = "all";
  let loading = false;

  // Dummy data untuk notifications
  let allNotifications = [
    {
      id: "1",
      type: "like",
      user: {
        id: "user1",
        name: "John Doe",
        username: "john_doe",
        avatar: "/default-avatar.png",
      },
      thread: {
        id: "thread1",
        content: "This is my amazing thread about web development!",
      },
      created_at: "2025-06-06T10:30:00Z",
      read: false,
    },
    {
      id: "2",
      type: "repost",
      user: {
        id: "user2",
        name: "Jane Smith",
        username: "jane_smith",
        avatar: "/default-avatar.png",
      },
      thread: {
        id: "thread2",
        content: "JavaScript tips and tricks for beginners",
      },
      created_at: "2025-06-06T09:15:00Z",
      read: false,
    },
    {
      id: "3",
      type: "follow",
      user: {
        id: "user3",
        name: "Tech Guru",
        username: "tech_guru",
        avatar: "/default-avatar.png",
      },
      created_at: "2025-06-05T16:45:00Z",
      read: true,
    },
    {
      id: "4",
      type: "like",
      user: {
        id: "user4",
        name: "Sarah Wilson",
        username: "sarah_w",
        avatar: "/default-avatar.png",
      },
      thread: {
        id: "thread3",
        content: "Important coding best practices everyone should know",
      },
      created_at: "2025-06-05T14:20:00Z",
      read: true,
    },
  ];

  let mentionNotifications = [
    {
      id: "5",
      type: "mention",
      user: {
        id: "user5",
        name: "Mike Johnson",
        username: "mike_j",
        avatar: "/default-avatar.png",
      },
      thread: {
        id: "thread4",
        content:
          "Hey @your_username, what do you think about this new framework?",
      },
      created_at: "2025-06-06T11:00:00Z",
      read: false,
    },
    {
      id: "6",
      type: "mention",
      user: {
        id: "user6",
        name: "Lisa Chen",
        username: "lisa_chen",
        avatar: "/default-avatar.png",
      },
      thread: {
        id: "thread5",
        content: "Thanks @your_username for the helpful advice on React hooks!",
      },
      created_at: "2025-06-05T13:30:00Z",
      read: true,
    },
  ];

  $: currentNotifications =
    activeTab === "all" ? allNotifications : mentionNotifications;
  $: unreadCount = currentNotifications.filter((n) => !n.read).length;

  onMount(async () => {
    await loadNotifications();
  });

  async function loadNotifications() {
    loading = true;
    try {
      // TODO: Fetch notifications from API
      // const response = await fetch('/api/notifications');
      // const data = await response.json();
      // allNotifications = data.all;
      // mentionNotifications = data.mentions;

      // Simulate loading delay
      setTimeout(() => {
        loading = false;
      }, 500);
    } catch (error) {
      console.error("Failed to load notifications:", error);
      loading = false;
    }
  }

  function switchTab(tab: "all" | "mentions") {
    activeTab = tab;
  }

  function handleNotificationClick(notification: any) {
    // Mark as read
    notification.read = true;

    if (notification.type === "mention") {
      // Go to user profile who mentioned
      currentViewedUsername.set(notification.user.username);
      currentPage.set("view-user");
    } else if (notification.thread) {
      // Go to thread detail page
      // TODO: Implement thread detail navigation
      // currentPage.set("thread-detail");
      alert(
        `Navigate to thread: ${notification.thread.content.substring(0, 50)}...`
      );
    } else if (notification.type === "follow") {
      // Go to user profile who followed
      currentViewedUsername.set(notification.user.username);
      currentPage.set("view-user");
    }
  }

  function markAllAsRead() {
    currentNotifications.forEach((notification) => {
      notification.read = true;
    });
    // Trigger reactivity
    allNotifications = allNotifications;
    mentionNotifications = mentionNotifications;

    // TODO: Update read status on server
    // await fetch('/api/notifications/mark-all-read', { method: 'POST' });
  }

  function getNotificationIcon(type: string) {
    switch (type) {
      case "like":
        return "👍";
      case "repost":
        return "🔄";
      case "follow":
        return "👥";
      case "mention":
        return "💬";
      default:
        return "🔔";
    }
  }

  function getNotificationText(notification: any) {
    switch (notification.type) {
      case "like":
        return `liked your thread`;
      case "repost":
        return `reposted your thread`;
      case "follow":
        return `started following you`;
      case "mention":
        return `mentioned you in a thread`;
      default:
        return "interacted with your content";
    }
  }

  function formatTime(timestamp: string) {
    const now = new Date();
    const notificationTime = new Date(timestamp);
    const diffInMinutes = Math.floor(
      (now.getTime() - notificationTime.getTime()) / (1000 * 60)
    );

    if (diffInMinutes < 1) return "now";
    if (diffInMinutes < 60) return `${diffInMinutes}m`;
    if (diffInMinutes < 1440) return `${Math.floor(diffInMinutes / 60)}h`;
    return `${Math.floor(diffInMinutes / 1440)}d`;
  }
</script>

<div class="notification-container">
  <div class="notification-header">
    <div class="header-title">
      <h1>Notifications</h1>
      {#if unreadCount > 0}
        <span class="unread-count-badge">{unreadCount}</span>
      {/if}
    </div>
    {#if unreadCount > 0}
      <button class="mark-all-read" on:click={markAllAsRead}>
        <span class="btn-icon">✓</span>
        Mark all as read
      </button>
    {/if}
  </div>

  <!-- Tab Navigation -->
  <div class="tab-container">
    <button
      class="tab-button"
      class:active={activeTab === "all"}
      on:click={() => switchTab("all")}
      aria-label="All notifications"
    >
      <span class="tab-icon">🔔</span>
      <span class="tab-text">All</span>
      {#if activeTab === "all" && allNotifications.filter((n) => !n.read).length > 0}
        <span class="notification-badge">
          {allNotifications.filter((n) => !n.read).length}
        </span>
      {/if}
    </button>
    <button
      class="tab-button"
      class:active={activeTab === "mentions"}
      on:click={() => switchTab("mentions")}
      aria-label="Mention notifications"
    >
      <span class="tab-icon">💬</span>
      <span class="tab-text">Mentions</span>
      {#if activeTab === "mentions" && mentionNotifications.filter((n) => !n.read).length > 0}
        <span class="notification-badge">
          {mentionNotifications.filter((n) => !n.read).length}
        </span>
      {/if}
    </button>
  </div>

  <!-- Content -->
  {#if loading}
    <div class="loading-state">
      <div class="loading-spinner"></div>
      <h3>Loading notifications...</h3>
      <p>Please wait while we fetch your latest notifications</p>
    </div>
  {:else if currentNotifications.length === 0}
    <div class="empty-state">
      <div class="empty-icon">
        {#if activeTab === "all"}
          🔔
        {:else}
          💬
        {/if}
      </div>
      <h3>No notifications yet</h3>
      <p>
        {#if activeTab === "all"}
          When someone likes, reposts, or follows you, you'll see it here.
        {:else}
          When someone mentions you in a thread, you'll see it here.
        {/if}
      </p>
      <div class="empty-actions">
        <button
          class="refresh-btn"
          on:click={loadNotifications}
          aria-label="Refresh notifications"
        >
          <span class="btn-icon">🔄</span>
          Refresh
        </button>
      </div>
    </div>
  {:else}
    <div class="notifications-list">
      {#each currentNotifications as notification (notification.id)}
        <div
          class="notification-item"
          class:unread={!notification.read}
          on:click={() => handleNotificationClick(notification)}
          on:keydown={(e) =>
            e.key === "Enter" && handleNotificationClick(notification)}
          tabindex="0"
          role="button"
          aria-label="View notification"
        >
          <div class="notification-icon-wrapper">
            <span class="notification-type-icon" data-type={notification.type}>
              {getNotificationIcon(notification.type)}
            </span>
          </div>

          <div class="notification-content">
            <div class="notification-main">
              <img
                src={notification.user.avatar}
                alt={notification.user.name}
                class="user-avatar"
                loading="lazy"
              />
              <div class="notification-text">
                <div class="notification-header-text">
                  <span class="user-name">{notification.user.name}</span>
                  <span class="username">@{notification.user.username}</span>
                  <span class="action-text"
                    >{getNotificationText(notification)}</span
                  >
                </div>
                {#if notification.thread}
                  <div class="thread-preview">
                    <span class="quote-icon">"</span>
                    {notification.thread.content}
                    <span class="quote-icon">"</span>
                  </div>
                {/if}
              </div>
            </div>
            <div class="notification-meta">
              <span class="notification-time">
                {formatTime(notification.created_at)}
              </span>
              {#if !notification.read}
                <div class="unread-indicator" aria-label="Unread"></div>
              {/if}
            </div>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .notification-container {
    max-width: 800px;
    margin: 0 auto;
    padding: 1.5rem;
    color: var(--text-primary);
    min-height: 100vh;
    background: var(--bg-primary);
  }

  .notification-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 2rem;
    padding-bottom: 1rem;
    border-bottom: 1px solid var(--border-color);
  }

  .header-title {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }

  .notification-header h1 {
    font-size: 2rem;
    margin: 0;
    font-weight: 700;
    color: var(--text-primary);
  }

  .unread-count-badge {
    background: var(--accent-color);
    color: white;
    font-size: 0.85rem;
    font-weight: 600;
    padding: 0.25rem 0.75rem;
    border-radius: 999px;
    min-width: 24px;
    height: 24px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .mark-all-read {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.5rem 1rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 0.9rem;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .mark-all-read:hover {
    background: var(--accent-hover);
    transform: translateY(-1px);
  }

  .btn-icon {
    font-size: 1rem;
  }

  .tab-container {
    display: grid;
    grid-template-columns: 1fr 1fr;
    border-bottom: 1px solid var(--border-color);
    margin-bottom: 1.5rem;
    background: var(--bg-secondary);
    border-radius: 0.75rem 0.75rem 0 0;
    overflow: hidden;
  }

  .tab-button {
    background: transparent;
    border: none;
    color: var(--text-secondary);
    padding: 1rem 1.5rem;
    font-size: 1rem;
    font-weight: 600;
    cursor: pointer;
    position: relative;
    transition: all 0.2s ease;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    border-bottom: 3px solid transparent;
  }

  .tab-button:hover {
    color: var(--text-primary);
    background: var(--bg-tertiary);
  }

  .tab-button.active {
    color: var(--accent-color);
    background: var(--bg-primary);
    border-bottom-color: var(--accent-color);
  }

  .tab-icon {
    font-size: 1.1rem;
  }

  .notification-badge {
    background: var(--danger-color);
    color: white;
    font-size: 0.7rem;
    font-weight: 700;
    padding: 0.2rem 0.5rem;
    border-radius: 999px;
    min-width: 18px;
    height: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 4rem 2rem;
    text-align: center;
    color: var(--text-secondary);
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

  @keyframes spin {
    0% {
      transform: rotate(0deg);
    }
    100% {
      transform: rotate(360deg);
    }
  }

  .loading-state h3 {
    margin: 0 0 0.5rem 0;
    color: var(--text-primary);
    font-size: 1.25rem;
  }

  .loading-state p {
    margin: 0;
    font-size: 1rem;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 400px;
    text-align: center;
    color: var(--text-secondary);
    padding: 2rem;
  }

  .empty-icon {
    font-size: 4rem;
    margin-bottom: 1.5rem;
    opacity: 0.7;
  }

  .empty-state h3 {
    font-size: 1.5rem;
    margin: 0 0 1rem 0;
    color: var(--text-primary);
    font-weight: 600;
  }

  .empty-state p {
    font-size: 1.1rem;
    line-height: 1.6;
    max-width: 400px;
    margin: 0 0 2rem 0;
  }

  .empty-actions {
    display: flex;
    gap: 1rem;
  }

  .refresh-btn {
    background: var(--bg-secondary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .refresh-btn:hover {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
    color: var(--accent-color);
  }

  .notifications-list {
    display: flex;
    flex-direction: column;
    background: var(--bg-secondary);
    border-radius: 0.75rem;
    overflow: hidden;
    border: 1px solid var(--border-color);
  }

  .notification-item {
    display: flex;
    align-items: flex-start;
    gap: 1rem;
    padding: 1.25rem;
    border-bottom: 1px solid var(--border-color);
    cursor: pointer;
    transition: all 0.2s;
    position: relative;
  }

  .notification-item:last-child {
    border-bottom: none;
  }

  .notification-item:hover {
    background: var(--bg-tertiary);
  }

  .notification-item:focus {
    outline: none;
    background: var(--bg-tertiary);
    box-shadow: inset 3px 0 0 var(--accent-color);
  }

  .notification-item.unread {
    background: rgba(29, 161, 242, 0.05);
    border-left: 3px solid var(--accent-color);
  }

  .notification-item.unread:hover {
    background: rgba(29, 161, 242, 0.08);
  }

  .notification-icon-wrapper {
    flex-shrink: 0;
    margin-top: 0.25rem;
  }

  .notification-type-icon {
    font-size: 1.2rem;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    background: var(--bg-tertiary);
    border-radius: 50%;
    border: 1px solid var(--border-color);
  }

  .notification-type-icon[data-type="like"] {
    background: rgba(46, 204, 113, 0.1);
    border-color: #2ecc71;
  }

  .notification-type-icon[data-type="repost"] {
    background: rgba(52, 152, 219, 0.1);
    border-color: #3498db;
  }

  .notification-type-icon[data-type="follow"] {
    background: rgba(155, 89, 182, 0.1);
    border-color: #9b59b6;
  }

  .notification-type-icon[data-type="mention"] {
    background: rgba(241, 196, 15, 0.1);
    border-color: #f1c40f;
  }

  .notification-content {
    flex: 1;
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
    min-width: 0;
  }

  .notification-main {
    display: flex;
    gap: 0.75rem;
    align-items: flex-start;
    flex: 1;
    min-width: 0;
  }

  .user-avatar {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    object-fit: cover;
    flex-shrink: 0;
    border: 2px solid var(--border-color);
  }

  .notification-text {
    flex: 1;
    min-width: 0;
  }

  .notification-header-text {
    line-height: 1.4;
    margin-bottom: 0.5rem;
  }

  .user-name {
    font-weight: 700;
    color: var(--text-primary);
  }

  .username {
    color: var(--text-secondary);
    font-size: 0.9rem;
    margin-left: 0.5rem;
  }

  .action-text {
    color: var(--text-secondary);
    margin-left: 0.5rem;
  }

  .thread-preview {
    margin-top: 0.75rem;
    padding: 0.75rem;
    background: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    color: var(--text-secondary);
    font-size: 0.9rem;
    line-height: 1.4;
    position: relative;
  }

  .quote-icon {
    color: var(--accent-color);
    font-weight: bold;
  }

  .notification-meta {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 0.5rem;
    flex-shrink: 0;
  }

  .notification-time {
    color: var(--text-secondary);
    font-size: 0.85rem;
    white-space: nowrap;
  }

  .unread-indicator {
    width: 10px;
    height: 10px;
    background: var(--accent-color);
    border-radius: 50%;
    box-shadow: 0 0 0 2px var(--bg-secondary);
  }

  @media (max-width: 768px) {
    .notification-container {
      padding: 1rem;
    }

    .notification-header {
      flex-direction: column;
      gap: 1rem;
      align-items: flex-start;
    }

    .notification-header h1 {
      font-size: 1.75rem;
    }

    .tab-button {
      padding: 0.75rem 1rem;
      font-size: 0.9rem;
    }

    .tab-text {
      display: none;
    }

    .notification-item {
      padding: 1rem;
    }

    .notification-main {
      flex-direction: column;
      gap: 0.5rem;
    }

    .user-avatar {
      width: 36px;
      height: 36px;
    }

    .notification-content {
      flex-direction: column;
      gap: 0.75rem;
    }

    .notification-meta {
      flex-direction: row;
      justify-content: space-between;
      align-items: center;
      width: 100%;
    }

    .thread-preview {
      padding: 0.5rem;
      font-size: 0.85rem;
    }
  }

  @media (max-width: 480px) {
    .notification-container {
      padding: 0.75rem;
    }

    .header-title {
      flex-direction: column;
      align-items: flex-start;
      gap: 0.5rem;
    }

    .mark-all-read {
      padding: 0.5rem 0.75rem;
      font-size: 0.85rem;
    }

    .notification-item {
      padding: 0.75rem;
    }

    .notification-type-icon {
      width: 32px;
      height: 32px;
      font-size: 1rem;
    }
  }
</style>
