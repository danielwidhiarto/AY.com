<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import { userSession } from "../store/userSession";

  export let thread_id: number | string;
  export let user_id: number;
  export let username: string = "";
  export let user_name: string = "";
  export let user_avatar: string = "/default-avatar.png";
  export let is_verified: boolean = false;
  export let content: string;
  export let created_at: string;
  export let like_count: number = 0;
  export let reply_count: number = 0;
  export let repost_count: number = 0;
  export let is_liked: boolean = false;
  export let is_reposted: boolean = false;
  export let media_urls: string[] = [];

  const dispatch = createEventDispatcher();

  function timeAgo(dateStr: string): string {
    const date = new Date(dateStr);
    const now = new Date();
    const diff = Math.floor((now.getTime() - date.getTime()) / 1000);

    if (diff < 60) return `${diff}s`;
    if (diff < 3600) return `${Math.floor(diff / 60)}m`;
    if (diff < 86400) return `${Math.floor(diff / 3600)}h`;
    if (diff < 604800) return `${Math.floor(diff / 86400)}d`;
    if (diff < 2592000) return `${Math.floor(diff / 604800)}w`;

    // For older posts, show date
    return date.toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      year: date.getFullYear() !== now.getFullYear() ? "numeric" : undefined,
    });
  }

  function formatCount(count: number): string {
    if (count === 0) return "";
    if (count < 1000) return count.toString();
    if (count < 1000000) return `${(count / 1000).toFixed(1)}K`;
    return `${(count / 1000000).toFixed(1)}M`;
  }

  function handleLike() {
    dispatch("like", { thread_id, is_liked: !is_liked });
  }

  function handleReply() {
    dispatch("reply", { thread_id });
  }

  function handleRepost() {
    dispatch("repost", { thread_id, is_reposted: !is_reposted });
  }

  function handleShare() {
    dispatch("share", { thread_id });
  }

  function handleUserClick() {
    dispatch("userClick", { username: username || `user${user_id}` });
  }

  function handleThreadClick() {
    dispatch("threadClick", { thread_id });
  }

  function handleMoreOptions() {
    dispatch("moreOptions", { thread_id });
  }
</script>

<article
  class="thread-card"
  on:click={handleThreadClick}
  on:keydown={(e) => e.key === "Enter" && handleThreadClick()}
  tabindex="0"
  role="button"
>
  <div class="thread-header">
    <button
      class="user-info"
      on:click|stopPropagation={handleUserClick}
      on:keydown|stopPropagation={(e) => e.key === "Enter" && handleUserClick()}
      aria-label="View {user_name || `user${user_id}`}'s profile"
    >
      <img
        src={user_avatar}
        alt="{user_name || `user${user_id}`}'s avatar"
        class="avatar"
        loading="lazy"
      />
      <div class="user-details">
        <div class="user-names">
          <span class="user-name">
            {user_name || `User ${user_id}`}
            {#if is_verified}
              <span class="verified-badge" title="Verified account">✓</span>
            {/if}
          </span>
          <span class="username">@{username || `user${user_id}`}</span>
        </div>
        <time class="timestamp" datetime={created_at}>
          {timeAgo(created_at)}
        </time>
      </div>
    </button>

    <button
      class="more-btn"
      on:click|stopPropagation={handleMoreOptions}
      aria-label="More options"
    >
      <span class="more-icon">⋯</span>
    </button>
  </div>

  <div class="thread-content">
    <p class="content-text">{content}</p>

    {#if media_urls && media_urls.length > 0}
      <div
        class="media-container"
        class:single={media_urls.length === 1}
        class:multiple={media_urls.length > 1}
      >
        {#each media_urls as media_url, index}
          <img
            src={media_url}
            alt="Thread media {index + 1}"
            class="media-image"
            loading="lazy"
            on:click|stopPropagation={() =>
              dispatch("mediaClick", { media_url, index })}
            on:keydown|stopPropagation={(e) =>
              e.key === "Enter" && dispatch("mediaClick", { media_url, index })}
            tabindex="0"
            role="button"
          />
        {/each}
      </div>
    {/if}
  </div>

  <div class="thread-actions">
    <button
      class="action-btn reply-btn"
      on:click|stopPropagation={handleReply}
      aria-label="Reply to thread"
    >
      <span class="action-icon">💬</span>
      {#if reply_count > 0}
        <span class="action-count">{formatCount(reply_count)}</span>
      {/if}
    </button>

    <button
      class="action-btn repost-btn"
      class:active={is_reposted}
      on:click|stopPropagation={handleRepost}
      aria-label={is_reposted ? "Undo repost" : "Repost thread"}
    >
      <span class="action-icon">🔄</span>
      {#if repost_count > 0}
        <span class="action-count">{formatCount(repost_count)}</span>
      {/if}
    </button>

    <button
      class="action-btn like-btn"
      class:active={is_liked}
      on:click|stopPropagation={handleLike}
      aria-label={is_liked ? "Unlike thread" : "Like thread"}
    >
      <span class="action-icon">{is_liked ? "❤️" : "🤍"}</span>
      {#if like_count > 0}
        <span class="action-count">{formatCount(like_count)}</span>
      {/if}
    </button>

    <button
      class="action-btn share-btn"
      on:click|stopPropagation={handleShare}
      aria-label="Share thread"
    >
      <span class="action-icon">📤</span>
    </button>
  </div>
</article>

<style>
  .thread-card {
    width: 100%;
    max-width: 600px;
    margin: 0 auto;
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 1rem;
    padding: 1.25rem;
    transition: all 0.2s ease;
    cursor: pointer;
    position: relative;
  }

  .thread-card:hover {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }

  .thread-card:focus {
    outline: none;
    box-shadow: 0 0 0 2px var(--accent-color);
  }

  .thread-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 1rem;
  }

  .user-info {
    display: flex;
    gap: 0.75rem;
    align-items: flex-start;
    background: none;
    border: none;
    cursor: pointer;
    text-align: left;
    color: inherit;
    flex: 1;
    min-width: 0;
    transition: opacity 0.2s;
  }

  .user-info:hover {
    opacity: 0.8;
  }

  .avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid var(--border-color);
    flex-shrink: 0;
    transition: border-color 0.2s;
  }

  .user-info:hover .avatar {
    border-color: var(--accent-color);
  }

  .user-details {
    flex: 1;
    min-width: 0;
  }

  .user-names {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 0.25rem;
    flex-wrap: wrap;
  }

  .user-name {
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
    font-size: 0.9rem;
    flex-shrink: 0;
  }

  .username {
    color: var(--text-secondary);
    font-size: 0.9rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .timestamp {
    color: var(--text-secondary);
    font-size: 0.85rem;
    font-weight: normal;
  }

  .more-btn {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 0.5rem;
    border-radius: 50%;
    transition: all 0.2s;
    flex-shrink: 0;
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .more-btn:hover {
    background: var(--bg-primary);
    color: var(--text-primary);
  }

  .more-icon {
    font-size: 1.2rem;
    line-height: 1;
  }

  .thread-content {
    margin-bottom: 1rem;
  }

  .content-text {
    font-size: 1rem;
    color: var(--text-primary);
    line-height: 1.5;
    margin: 0 0 1rem 0;
    word-break: break-word;
    white-space: pre-wrap;
  }

  .media-container {
    border-radius: 0.75rem;
    overflow: hidden;
    border: 1px solid var(--border-color);
    margin-top: 0.75rem;
  }

  .media-container.single {
    max-height: 400px;
  }

  .media-container.multiple {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 2px;
    max-height: 300px;
  }

  .media-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
    cursor: pointer;
    transition: all 0.2s;
    display: block;
  }

  .media-image:hover {
    transform: scale(1.02);
    filter: brightness(1.1);
  }

  .thread-actions {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding-top: 0.75rem;
    border-top: 1px solid var(--border-color);
    max-width: 400px;
  }

  .action-btn {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 0.5rem;
    border-radius: 999px;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.25rem;
    font-size: 0.9rem;
    min-width: 44px;
    justify-content: center;
  }

  .action-btn:hover {
    background: var(--bg-primary);
    transform: scale(1.05);
  }

  .action-icon {
    font-size: 1.1rem;
    line-height: 1;
  }

  .action-count {
    font-size: 0.85rem;
    font-weight: 500;
    color: inherit;
  }

  .reply-btn:hover {
    color: var(--accent-color);
    background: rgba(29, 161, 242, 0.1);
  }

  .repost-btn:hover,
  .repost-btn.active {
    color: var(--success-color);
    background: rgba(46, 204, 113, 0.1);
  }

  .like-btn:hover,
  .like-btn.active {
    color: var(--danger-color);
    background: rgba(231, 76, 60, 0.1);
  }

  .share-btn:hover {
    color: var(--accent-color);
    background: rgba(29, 161, 242, 0.1);
  }

  .action-btn.active .action-count {
    font-weight: 700;
  }

  @media (max-width: 768px) {
    .thread-card {
      padding: 1rem;
      margin: 0 0.5rem;
    }

    .avatar {
      width: 40px;
      height: 40px;
    }

    .user-names {
      flex-direction: column;
      align-items: flex-start;
      gap: 0.25rem;
    }

    .thread-actions {
      max-width: none;
      gap: 0.5rem;
    }

    .action-btn {
      padding: 0.4rem;
      min-width: 40px;
    }

    .action-icon {
      font-size: 1rem;
    }

    .action-count {
      font-size: 0.8rem;
    }
  }

  @media (max-width: 480px) {
    .thread-card {
      padding: 0.75rem;
      border-radius: 0.75rem;
    }

    .thread-header {
      margin-bottom: 0.75rem;
    }

    .user-info {
      gap: 0.5rem;
    }

    .avatar {
      width: 36px;
      height: 36px;
    }

    .content-text {
      font-size: 0.95rem;
    }

    .media-container.multiple {
      grid-template-columns: 1fr;
      max-height: 250px;
    }

    .thread-actions {
      padding-top: 0.5rem;
    }

    .action-btn {
      padding: 0.3rem;
      gap: 0.2rem;
    }

    .more-btn {
      width: 28px;
      height: 28px;
      padding: 0.25rem;
    }
  }
</style>
