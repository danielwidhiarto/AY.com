<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import { currentPage, currentViewedUsername } from "../store/currentPage";
  import { userSession } from "../store/userSession"; // ← Tambahkan import ini
  import { get } from "svelte/store"; // ← Tambahkan import ini

  export let query: string;
  export let results: {
    people?: {
      id: string;
      name: string;
      username: string;
      avatar: string;
      bio: string;
      is_verified?: boolean;
    }[];
    top?: any[];
    latest?: any[];
    media?: any[];
    lists?: any[];
  };

  // ✅ Tambahkan props untuk pagination
  export let pagination: {
    currentPage: number;
    totalPages: number;
    totalResults: number;
    hasNext: boolean;
    hasPrevious: boolean;
    resultsPerPage: number;
  } = {
    currentPage: 1,
    totalPages: 1,
    totalResults: 0,
    hasNext: false,
    hasPrevious: false,
    resultsPerPage: 10,
  };

  let activeTab = "people";
  const dispatch = createEventDispatcher();

  function backToSearch() {
    dispatch("back");
  }

  function viewUserProfile(username: string) {
    currentViewedUsername.set(username);
    currentPage.set("view-user");
  }

  function switchTab(tab: string) {
    activeTab = tab;
    // Reset ke halaman pertama saat ganti tab
    handlePageChange(1);
  }

  // ✅ Tambahkan function untuk handle page change
  function handlePageChange(newPage: number) {
    if (newPage < 1 || newPage > pagination.totalPages) return;

    dispatch("pageChange", {
      page: newPage,
      tab: activeTab,
      query: query,
    });
  }

  // ✅ Generate array untuk pagination buttons
  function getPaginationButtons() {
    const buttons = [];
    const current = pagination.currentPage;
    const total = pagination.totalPages;
    const maxVisible = 5;

    if (total <= maxVisible) {
      // Show all pages if total is small
      for (let i = 1; i <= total; i++) {
        buttons.push(i);
      }
    } else {
      // Show smart pagination
      if (current <= 3) {
        // Show first 3 pages + ... + last page
        for (let i = 1; i <= 4; i++) buttons.push(i);
        if (total > 4) {
          buttons.push("...");
          buttons.push(total);
        }
      } else if (current >= total - 2) {
        // Show first page + ... + last 3 pages
        buttons.push(1);
        if (total > 4) buttons.push("...");
        for (let i = total - 3; i <= total; i++) buttons.push(i);
      } else {
        // Show first + ... + current-1, current, current+1 + ... + last
        buttons.push(1);
        buttons.push("...");
        for (let i = current - 1; i <= current + 1; i++) buttons.push(i);
        buttons.push("...");
        buttons.push(total);
      }
    }

    return buttons;
  }

  function formatResultCount(count: number) {
    if (count === 0) return "No results";
    if (count === 1) return "1 result";
    return `${count.toLocaleString()} results`;
  }

  // ✅ Format pagination info
  function getPaginationInfo() {
    const start = (pagination.currentPage - 1) * pagination.resultsPerPage + 1;
    const end = Math.min(
      pagination.currentPage * pagination.resultsPerPage,
      pagination.totalResults
    );
    return `Showing ${start}-${end} of ${pagination.totalResults.toLocaleString()} results`;
  }

  // ✅ Tambahkan state untuk follow status
  let followingUsers = new Map(); // Track follow status untuk setiap user
  let followingInProgress = new Set(); // Track loading state per user

  // ✅ Tambahkan function untuk toggle follow
  async function toggleFollow(user: any, event: Event) {
    event.stopPropagation(); // Prevent navigating to profile

    const currentUser = get(userSession);
    if (!currentUser?.id || !user.id) {
      alert("Please login to follow users");
      return;
    }

    if (followingInProgress.has(user.id)) return; // Prevent double-click

    const isCurrentlyFollowing = followingUsers.get(user.id) || false;
    const endpoint = isCurrentlyFollowing ? "unfollow" : "follow";

    // Add to loading state
    followingInProgress.add(user.id);
    followingInProgress = followingInProgress; // Trigger reactivity

    try {
      const payload = {
        follower_id: Number(currentUser.id),
        following_id: Number(user.id),
      };

      const response = await fetch(`http://localhost:8080/api/${endpoint}`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${localStorage.getItem("access_token")}`,
        },
        body: JSON.stringify(payload),
      });

      if (response.ok) {
        // Update follow status
        followingUsers.set(user.id, !isCurrentlyFollowing);
        followingUsers = followingUsers; // Trigger reactivity

        console.log(
          `✅ ${isCurrentlyFollowing ? "Unfollowed" : "Followed"} ${user.username}`
        );
      } else {
        const errorText = await response.text();
        console.error(`❌ Failed to ${endpoint}:`, errorText);
        alert(`Failed to ${isCurrentlyFollowing ? "unfollow" : "follow"} user`);
      }
    } catch (error) {
      console.error(`❌ Error ${endpoint}ing user:`, error);
      alert(`Error ${isCurrentlyFollowing ? "unfollowing" : "following"} user`);
    } finally {
      // Remove from loading state
      followingInProgress.delete(user.id);
      followingInProgress = followingInProgress; // Trigger reactivity
    }
  }

  // ✅ Function untuk check follow status saat component load
  async function checkFollowStatus(users: any[]) {
    const currentUser = get(userSession);
    if (!currentUser?.id || !users.length) return;

    try {
      for (const user of users) {
        if (user.id === currentUser.id) continue; // Skip self

        const response = await fetch(
          `http://localhost:8080/api/check-follow?follower_id=${currentUser.id}&following_username=${user.username}`
        );

        if (response.ok) {
          const data = await response.json();
          followingUsers.set(user.id, data.is_following);
        }
      }
      followingUsers = followingUsers; // Trigger reactivity
    } catch (error) {
      console.error("❌ Error checking follow status:", error);
    }
  }

  // ✅ Check follow status ketika results berubah
  $: if (results.people && results.people.length > 0) {
    checkFollowStatus(results.people);
  }
</script>

<div class="search-result-container">
  <div class="search-header">
    <button
      class="back-btn"
      on:click={backToSearch}
      aria-label="Go back to search"
    >
      <span class="back-icon">←</span>
      <span class="back-text">Back</span>
    </button>

    <div class="search-info">
      <h1 class="search-title">Search results</h1>
      <p class="search-query">for: <span class="query-text">"{query}"</span></p>
    </div>
  </div>

  <nav class="tab-navigation" role="tablist">
    <button
      class="tab-btn"
      class:active={activeTab === "people"}
      on:click={() => switchTab("people")}
      role="tab"
      aria-selected={activeTab === "people"}
    >
      <span class="tab-icon">👥</span>
      <span class="tab-label">People</span>
      {#if results.people}
        <span class="tab-count">({results.people.length})</span>
      {/if}
    </button>

    <button
      class="tab-btn"
      class:active={activeTab === "posts"}
      on:click={() => switchTab("posts")}
      role="tab"
      aria-selected={activeTab === "posts"}
    >
      <span class="tab-icon">📝</span>
      <span class="tab-label">Posts</span>
      {#if results.top}
        <span class="tab-count">({results.top.length})</span>
      {/if}
    </button>

    <button
      class="tab-btn"
      class:active={activeTab === "media"}
      on:click={() => switchTab("media")}
      role="tab"
      aria-selected={activeTab === "media"}
    >
      <span class="tab-icon">🖼️</span>
      <span class="tab-label">Media</span>
      {#if results.media}
        <span class="tab-count">({results.media.length})</span>
      {/if}
    </button>

    <button
      class="tab-btn"
      class:active={activeTab === "lists"}
      on:click={() => switchTab("lists")}
      role="tab"
      aria-selected={activeTab === "lists"}
    >
      <span class="tab-icon">📋</span>
      <span class="tab-label">Lists</span>
      {#if results.lists}
        <span class="tab-count">({results.lists.length})</span>
      {/if}
    </button>
  </nav>

  <main class="search-content" role="tabpanel">
    {#if activeTab === "people"}
      {#if results.people && results.people.length > 0}
        <div class="results-header">
          <h2 class="results-title">People</h2>
          <div class="results-info">
            <span class="results-count">
              {formatResultCount(pagination.totalResults)}
            </span>
            <span class="pagination-info">
              {getPaginationInfo()}
            </span>
          </div>
        </div>

        <div class="people-results">
          {#each results.people as user (user.id)}
            <div
              class="user-card"
              on:click={() => viewUserProfile(user.username)}
              on:keydown={(e) =>
                e.key === "Enter" && viewUserProfile(user.username)}
              role="button"
              tabindex="0"
              aria-label="View {user.name}'s profile"
            >
              <div class="user-avatar-section">
                <img
                  src={user.avatar}
                  alt="{user.name}'s avatar"
                  class="user-avatar"
                  loading="lazy"
                />
              </div>

              <div class="user-info">
                <div class="user-header">
                  <div class="user-names">
                    <h3 class="user-name">
                      {user.name}
                      {#if user.is_verified}
                        <span class="verified-badge">✓</span>
                      {/if}
                    </h3>
                    <p class="user-username">@{user.username}</p>
                  </div>
                </div>

                {#if user.bio}
                  <p class="user-bio">{user.bio}</p>
                {/if}
              </div>

              <div class="user-actions">
                {#if get(userSession)?.id && String(get(userSession)?.id) !== String(user.id)}
                  <button
                    class="follow-btn"
                    class:following={followingUsers.get(user.id)}
                    class:loading={followingInProgress.has(user.id)}
                    on:click={(e) => toggleFollow(user, e)}
                    disabled={followingInProgress.has(user.id)}
                    aria-label="{followingUsers.get(user.id)
                      ? 'Unfollow'
                      : 'Follow'} {user.name}"
                  >
                    {#if followingInProgress.has(user.id)}
                      <span class="btn-spinner">⏳</span>
                      Loading...
                    {:else if followingUsers.get(user.id)}
                      <span class="btn-icon">✓</span>
                      Following
                    {:else}
                      <span class="btn-icon">+</span>
                      Follow
                    {/if}
                  </button>
                {:else if !get(userSession)?.id}
                  <button
                    class="follow-btn login-required"
                    on:click|stopPropagation={() =>
                      alert("Please login to follow users")}
                    aria-label="Login required to follow"
                  >
                    <span class="btn-icon">+</span>
                    Follow
                  </button>
                {/if}
              </div>
            </div>
          {/each}
        </div>

        <!-- ✅ Tambahkan Pagination Component -->
        {#if pagination.totalPages > 1}
          <div class="pagination-container">
            <nav class="pagination" aria-label="Search results pagination">
              <!-- Previous Button -->
              <button
                class="pagination-btn prev-btn"
                class:disabled={!pagination.hasPrevious}
                on:click={() => handlePageChange(pagination.currentPage - 1)}
                disabled={!pagination.hasPrevious}
                aria-label="Previous page"
              >
                <span class="pagination-icon">←</span>
                <span class="pagination-text">Previous</span>
              </button>

              <!-- Page Numbers -->
              <div class="pagination-numbers">
                {#each getPaginationButtons() as button}
                  {#if button === "..."}
                    <span class="pagination-ellipsis">...</span>
                  {:else}
                    <button
                      class="pagination-btn page-btn"
                      class:active={button === pagination.currentPage}
                      on:click={() => handlePageChange(button)}
                      aria-label="Go to page {button}"
                      aria-current={button === pagination.currentPage
                        ? "page"
                        : undefined}
                    >
                      {button}
                    </button>
                  {/if}
                {/each}
              </div>

              <!-- Next Button -->
              <button
                class="pagination-btn next-btn"
                class:disabled={!pagination.hasNext}
                on:click={() => handlePageChange(pagination.currentPage + 1)}
                disabled={!pagination.hasNext}
                aria-label="Next page"
              >
                <span class="pagination-text">Next</span>
                <span class="pagination-icon">→</span>
              </button>
            </nav>

            <!-- Page Jump -->
            <div class="page-jump">
              <span>Go to page:</span>
              <input
                type="number"
                min="1"
                max={pagination.totalPages}
                value={pagination.currentPage}
                on:change={(e) => handlePageChange(parseInt(e.target.value))}
                class="page-input"
              />
              <span>of {pagination.totalPages}</span>
            </div>
          </div>
        {/if}
      {:else}
        <div class="empty-state">
          <div class="empty-icon">👥</div>
          <h3 class="empty-title">No people found</h3>
          <p class="empty-description">
            We couldn't find any people matching "<strong>{query}</strong>".
          </p>
          <div class="empty-suggestions">
            <p>Try:</p>
            <ul>
              <li>Checking your spelling</li>
              <li>Using different keywords</li>
              <li>Using more general terms</li>
            </ul>
          </div>
        </div>
      {/if}
    {:else if activeTab === "posts"}
      <div class="coming-soon">
        <div class="coming-soon-icon">📝</div>
        <h3>Posts search coming soon</h3>
        <p>We're working on adding post search functionality.</p>
      </div>
    {:else if activeTab === "media"}
      <div class="coming-soon">
        <div class="coming-soon-icon">🖼️</div>
        <h3>Media search coming soon</h3>
        <p>We're working on adding media search functionality.</p>
      </div>
    {:else if activeTab === "lists"}
      <div class="coming-soon">
        <div class="coming-soon-icon">📋</div>
        <h3>Lists search coming soon</h3>
        <p>We're working on adding lists search functionality.</p>
      </div>
    {/if}
  </main>
</div>

<style>
  .search-result-container {
    max-width: 800px;
    margin: 0 auto;
    background: var(--bg-primary);
    color: var(--text-primary);
    min-height: 100vh;
  }

  .search-header {
    position: sticky;
    top: 0;
    z-index: 100;
    background: var(--bg-primary);
    border-bottom: 1px solid var(--border-color);
    padding: 1rem 1.5rem;
    backdrop-filter: blur(12px);
  }

  .back-btn {
    background: none;
    border: none;
    color: var(--accent-color);
    font-size: 1rem;
    cursor: pointer;
    margin-bottom: 1rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem;
    border-radius: 0.5rem;
    transition: all 0.2s;
  }

  .back-btn:hover {
    background: var(--bg-tertiary);
  }

  .back-icon {
    font-size: 1.2rem;
  }

  .search-info {
    margin-bottom: 0.5rem;
  }

  .search-title {
    font-size: 1.5rem;
    font-weight: 700;
    margin: 0 0 0.25rem 0;
    color: var(--text-primary);
  }

  .search-query {
    font-size: 1rem;
    color: var(--text-secondary);
    margin: 0;
  }

  .query-text {
    color: var(--accent-color);
    font-weight: 600;
  }

  .tab-navigation {
    display: flex;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-secondary);
    overflow-x: auto;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }

  .tab-navigation::-webkit-scrollbar {
    display: none;
  }

  .tab-btn {
    flex: 0 0 auto;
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

  .tab-count {
    font-size: 0.8rem;
    color: var(--text-secondary);
    font-weight: normal;
  }

  .search-content {
    padding: 1.5rem;
  }

  .results-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1.5rem;
    padding-bottom: 0.75rem;
    border-bottom: 1px solid var(--border-color);
  }

  .results-title {
    font-size: 1.25rem;
    font-weight: 600;
    margin: 0;
    color: var(--text-primary);
  }

  .results-count {
    font-size: 0.9rem;
    color: var(--text-secondary);
  }

  .results-info {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 0.25rem;
  }

  .pagination-info {
    font-size: 0.8rem;
    color: var(--text-secondary);
  }

  .people-results {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .user-card {
    display: flex;
    gap: 1rem;
    padding: 1.25rem;
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 0.75rem;
    cursor: pointer;
    transition: all 0.2s;
    align-items: flex-start;
  }

  .user-card:hover {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
  }

  .user-card:focus {
    outline: none;
    box-shadow: 0 0 0 2px var(--accent-color);
  }

  .user-avatar-section {
    flex-shrink: 0;
  }

  .user-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid var(--border-color);
  }

  .user-info {
    flex: 1;
    min-width: 0;
  }

  .user-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 0.5rem;
  }

  .user-names {
    min-width: 0;
  }

  .user-name {
    font-size: 1.1rem;
    font-weight: 700;
    margin: 0 0 0.25rem 0;
    color: var(--text-primary);
    display: flex;
    align-items: center;
    gap: 0.5rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .verified-badge {
    color: var(--accent-color);
    font-size: 0.9rem;
    flex-shrink: 0;
  }

  .user-username {
    font-size: 0.9rem;
    color: var(--text-secondary);
    margin: 0;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user-bio {
    font-size: 0.9rem;
    color: var(--text-secondary);
    line-height: 1.4;
    margin: 0;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .user-actions {
    flex-shrink: 0;
  }

  .follow-btn {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.5rem 1.25rem;
    border-radius: 999px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
    font-size: 0.9rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    min-width: 100px;
    justify-content: center;
  }

  .follow-btn:hover:not(:disabled) {
    background: var(--accent-hover);
    transform: translateY(-1px);
  }

  .follow-btn.following {
    background: var(--bg-tertiary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
  }

  .follow-btn.following:hover:not(:disabled) {
    background: var(--danger-color);
    color: white;
    border-color: var(--danger-color);
  }

  .follow-btn.following:hover:not(:disabled) .btn-icon {
    content: "×";
  }

  .follow-btn.loading {
    opacity: 0.7;
    cursor: not-allowed;
    transform: none;
  }

  .follow-btn.login-required {
    background: var(--bg-tertiary);
    color: var(--text-secondary);
    border: 1px solid var(--border-color);
  }

  .follow-btn.login-required:hover {
    border-color: var(--accent-color);
    color: var(--accent-color);
  }

  .btn-icon {
    font-size: 1rem;
  }

  .btn-spinner {
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }

  .empty-state,
  .coming-soon {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 400px;
    text-align: center;
    color: var(--text-secondary);
    padding: 2rem;
  }

  .empty-icon,
  .coming-soon-icon {
    font-size: 4rem;
    margin-bottom: 1.5rem;
    opacity: 0.7;
  }

  .empty-title,
  .coming-soon h3 {
    font-size: 1.5rem;
    margin: 0 0 1rem 0;
    color: var(--text-primary);
    font-weight: 600;
  }

  .empty-description,
  .coming-soon p {
    font-size: 1.1rem;
    line-height: 1.6;
    margin: 0 0 1.5rem 0;
    max-width: 400px;
  }

  .empty-suggestions {
    text-align: left;
    color: var(--text-secondary);
  }

  .empty-suggestions p {
    margin: 0 0 0.5rem 0;
    font-weight: 600;
  }

  .empty-suggestions ul {
    margin: 0;
    padding-left: 1.5rem;
  }

  .empty-suggestions li {
    margin-bottom: 0.25rem;
  }

  /* ✅ Pagination Styles */
  .pagination-container {
    margin-top: 2rem;
    padding-top: 1.5rem;
    border-top: 1px solid var(--border-color);
  }

  .pagination {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 1rem;
    flex-wrap: wrap;
  }

  .pagination-numbers {
    display: flex;
    gap: 0.25rem;
    align-items: center;
  }

  .pagination-btn {
    background: var(--bg-secondary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    padding: 0.5rem 0.75rem;
    border-radius: 0.5rem;
    cursor: pointer;
    transition: all 0.2s;
    font-size: 0.9rem;
    font-weight: 500;
    min-width: 2.5rem;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.25rem;
  }

  .pagination-btn:hover:not(.disabled) {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
  }

  .pagination-btn.active {
    background: var(--accent-color);
    color: white;
    border-color: var(--accent-color);
  }

  .pagination-btn.disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .prev-btn,
  .next-btn {
    padding: 0.5rem 1rem;
    font-weight: 600;
  }

  .pagination-icon {
    font-size: 1rem;
  }

  .pagination-text {
    font-size: 0.9rem;
  }

  .pagination-ellipsis {
    color: var(--text-secondary);
    padding: 0.5rem;
    font-weight: bold;
  }

  .page-jump {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    font-size: 0.9rem;
    color: var(--text-secondary);
  }

  .page-input {
    background: var(--bg-secondary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    padding: 0.25rem 0.5rem;
    border-radius: 0.375rem;
    width: 4rem;
    text-align: center;
    font-size: 0.9rem;
  }

  .page-input:focus {
    outline: none;
    border-color: var(--accent-color);
  }

  @media (max-width: 768px) {
    .search-header {
      padding: 1rem;
    }

    .search-content {
      padding: 1rem;
    }

    .user-card {
      padding: 1rem;
      flex-direction: column;
      align-items: stretch;
      gap: 0.75rem;
    }

    .user-header {
      flex-direction: row;
      align-items: center;
    }

    .user-avatar {
      width: 40px;
      height: 40px;
    }

    .tab-btn {
      padding: 0.75rem 1rem;
      font-size: 0.85rem;
    }

    .tab-label {
      display: none;
    }

    .pagination {
      gap: 0.25rem;
    }

    .pagination-btn {
      padding: 0.4rem 0.6rem;
      font-size: 0.85rem;
      min-width: 2.25rem;
    }

    .prev-btn,
    .next-btn {
      padding: 0.4rem 0.75rem;
    }

    .pagination-text {
      display: none;
    }

    .page-jump {
      font-size: 0.8rem;
    }

    .page-input {
      width: 3.5rem;
    }
  }

  @media (max-width: 480px) {
    .search-title {
      font-size: 1.25rem;
    }

    .user-card {
      padding: 0.75rem;
    }

    .user-info {
      min-width: 0;
    }

    .user-name {
      font-size: 1rem;
    }

    .follow-btn {
      padding: 0.4rem 1rem;
      font-size: 0.85rem;
    }

    .empty-state,
    .coming-soon {
      min-height: 300px;
      padding: 1.5rem;
    }

    .empty-icon,
    .coming-soon-icon {
      font-size: 3rem;
    }
  }
</style>
