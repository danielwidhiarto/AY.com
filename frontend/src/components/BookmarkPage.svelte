<script lang="ts">
  import { onMount } from "svelte";
  import ThreadCard from "./ThreadCard.svelte";

  // Dummy data untuk bookmarked threads
  let bookmarkedThreads = [
    {
      id: "1",
      user_id: "user1",
      username: "john_doe",
      name: "John Doe",
      avatar: "/default-avatar.png",
      content:
        "This is an amazing thread about web development! 🚀 #coding #webdev",
      created_at: "2025-06-06T10:30:00Z",
      likes: 15,
      reposts: 5,
      replies: 3,
      bookmarked_at: "2025-06-06T12:00:00Z",
    },
    {
      id: "2",
      user_id: "user2",
      username: "jane_smith",
      name: "Jane Smith",
      avatar: "/default-avatar.png",
      content:
        "Just discovered this amazing JavaScript framework! Anyone else tried it? 💻",
      created_at: "2025-06-05T15:45:00Z",
      likes: 28,
      reposts: 12,
      replies: 8,
      bookmarked_at: "2025-06-05T16:00:00Z",
    },
    {
      id: "3",
      user_id: "user3",
      username: "tech_guru",
      name: "Tech Guru",
      avatar: "/default-avatar.png",
      content:
        "Important tip for all developers: Always backup your code! Here's why... 🔧",
      created_at: "2025-06-04T09:15:00Z",
      likes: 45,
      reposts: 20,
      replies: 15,
      bookmarked_at: "2025-06-04T10:30:00Z",
    },
  ];

  let searchQuery = "";
  let filteredThreads = bookmarkedThreads;
  let loading = false;

  // Filter threads based on search query
  $: {
    if (searchQuery.trim() === "") {
      filteredThreads = bookmarkedThreads;
    } else {
      filteredThreads = bookmarkedThreads.filter(
        (thread) =>
          thread.content.toLowerCase().includes(searchQuery.toLowerCase()) ||
          thread.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
          thread.username.toLowerCase().includes(searchQuery.toLowerCase())
      );
    }
  }

  onMount(async () => {
    await loadBookmarks();
  });

  async function loadBookmarks() {
    loading = true;
    try {
      // TODO: Fetch bookmarks from API
      // const response = await fetch('/api/bookmarks');
      // bookmarkedThreads = await response.json();

      // Simulate loading delay
      setTimeout(() => {
        loading = false;
      }, 500);
    } catch (error) {
      console.error("Failed to load bookmarks:", error);
      loading = false;
    }
  }

  function removeBookmark(threadId: string) {
    bookmarkedThreads = bookmarkedThreads.filter(
      (thread) => thread.id !== threadId
    );
    // TODO: Remove bookmark from API
    // await fetch(`/api/bookmarks/${threadId}`, { method: 'DELETE' });
  }

  function clearSearch() {
    searchQuery = "";
  }
</script>

<div class="bookmark-container">
  <div class="bookmark-header">
    <h1>Bookmarks</h1>
    <p>Threads you've saved for later</p>
  </div>

  <!-- Search Bar -->
  <div class="search-container">
    <div class="search-bar">
      <input
        type="text"
        placeholder="Search bookmarks..."
        bind:value={searchQuery}
        class="search-input"
      />
      {#if searchQuery}
        <button class="clear-search" on:click={clearSearch}>×</button>
      {/if}
    </div>
  </div>

  <!-- Content -->
  {#if loading}
    <div class="loading-state">
      <div class="spinner"></div>
      <p>Loading your bookmarks...</p>
    </div>
  {:else if filteredThreads.length === 0}
    <div class="empty-state">
      {#if searchQuery}
        <div class="no-results">
          <h3>No bookmarks found</h3>
          <p>No bookmarks match your search for "{searchQuery}"</p>
          <button class="clear-btn" on:click={clearSearch}>Clear search</button>
        </div>
      {:else}
        <div class="no-bookmarks">
          <div class="bookmark-icon">🔖</div>
          <h3>No bookmarks yet</h3>
          <p>
            Bookmark threads to read them later. Click the bookmark icon on any
            thread to save it here.
          </p>
        </div>
      {/if}
    </div>
  {:else}
    <div class="bookmarks-list">
      <div class="results-count">
        {filteredThreads.length} bookmark{filteredThreads.length !== 1
          ? "s"
          : ""}
        {#if searchQuery}
          for "{searchQuery}"
        {/if}
      </div>

      {#each filteredThreads as thread}
        <div class="bookmark-item">
          <div class="bookmark-meta">
            <span class="bookmarked-date">
              Bookmarked on {new Date(
                thread.bookmarked_at
              ).toLocaleDateString()}
            </span>
            <button
              class="remove-bookmark"
              on:click={() => removeBookmark(thread.id)}
              title="Remove bookmark"
            >
              🗑️
            </button>
          </div>
          <ThreadCard
            user_id={thread.user_id}
            content={thread.content}
            created_at={thread.created_at}
          />
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .bookmark-container {
    max-width: 800px;
    margin: 0 auto;
    padding: 2rem;
    color: var(--text-primary);
    min-height: 100vh;
    background: var(--bg-primary);
  }

  .bookmark-header {
    margin-bottom: 2rem;
  }

  .bookmark-header h1 {
    font-size: 2rem;
    margin-bottom: 0.5rem;
    color: var(--text-primary);
  }

  .bookmark-header p {
    color: var(--text-secondary);
    margin: 0;
  }

  .search-container {
    margin-bottom: 2rem;
  }

  .search-bar {
    position: relative;
    max-width: 500px;
  }

  .search-input {
    width: 100%;
    padding: 0.75rem 2.5rem 0.75rem 1rem;
    border-radius: 999px;
    border: 1px solid var(--border-color);
    background: var(--bg-secondary);
    color: var(--text-primary);
    font-size: 1rem;
    transition:
      border-color 0.2s,
      background-color 0.2s;
  }

  .search-input:focus {
    outline: none;
    border-color: var(--accent-color);
    background: var(--bg-tertiary);
  }

  .search-input::placeholder {
    color: var(--text-secondary);
  }

  .clear-search {
    position: absolute;
    right: 0.75rem;
    top: 50%;
    transform: translateY(-50%);
    background: none;
    border: none;
    font-size: 1.25rem;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 0.25rem;
    border-radius: 50%;
    transition: background-color 0.2s;
  }

  .clear-search:hover {
    background: var(--bg-tertiary);
  }

  .loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 3rem;
    color: var(--text-secondary);
  }

  .spinner {
    width: 40px;
    height: 40px;
    border: 3px solid var(--border-color);
    border-top: 3px solid var(--accent-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 1rem;
  }

  @keyframes spin {
    0% {
      transform: rotate(0deg);
    }
    100% {
      transform: rotate(360deg);
    }
  }

  .empty-state {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: 400px;
    text-align: center;
  }

  .no-bookmarks,
  .no-results {
    color: var(--text-secondary);
  }

  .bookmark-icon {
    font-size: 4rem;
    margin-bottom: 1rem;
    opacity: 0.5;
  }

  .no-bookmarks h3,
  .no-results h3 {
    font-size: 1.5rem;
    margin-bottom: 1rem;
    color: var(--text-primary);
  }

  .no-bookmarks p,
  .no-results p {
    font-size: 1.1rem;
    line-height: 1.5;
    max-width: 400px;
    margin: 0 auto 1.5rem;
    color: var(--text-secondary);
  }

  .clear-btn {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: bold;
    transition: background 0.2s;
  }

  .clear-btn:hover {
    background: var(--accent-hover);
  }

  .results-count {
    color: var(--text-secondary);
    font-size: 0.9rem;
    margin-bottom: 1.5rem;
    padding: 0 1rem;
  }

  .bookmarks-list {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .bookmark-item {
    border: 1px solid var(--border-color);
    border-radius: 1rem;
    overflow: hidden;
    background: var(--bg-secondary);
    transition: border-color 0.2s;
  }

  .bookmark-item:hover {
    border-color: var(--accent-color);
  }

  .bookmark-meta {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.75rem 1rem;
    background: var(--bg-tertiary);
    border-bottom: 1px solid var(--border-color);
  }

  .bookmarked-date {
    font-size: 0.8rem;
    color: var(--text-secondary);
  }

  .remove-bookmark {
    background: none;
    border: none;
    font-size: 1rem;
    cursor: pointer;
    padding: 0.25rem;
    border-radius: 0.25rem;
    transition: background-color 0.2s;
    color: var(--text-secondary);
  }

  .remove-bookmark:hover {
    background: var(--danger-color);
    color: white;
  }

  @media (max-width: 768px) {
    .bookmark-container {
      padding: 1rem;
    }

    .bookmark-header h1 {
      font-size: 1.5rem;
    }

    .search-bar {
      max-width: none;
    }

    .bookmark-meta {
      flex-direction: column;
      gap: 0.5rem;
      align-items: flex-start;
    }
  }
</style>
