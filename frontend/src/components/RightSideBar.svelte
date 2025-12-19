<script lang="ts">
  import { currentPage, currentViewedUsername } from "../store/currentPage";
  import { userSession } from "../store/userSession";
  import SearchResult from "./SearchResult.svelte";

  const trends = [
    { topic: "Politics", tag: "Trump", posts: "1.96M posts" },
    { topic: "NCT Dream - Trending", tag: "#NCT", posts: "120K posts" },
    { topic: "Indonesia - Trending", tag: "Pagi", posts: "9,874 posts" },
    { topic: "Inspiration", tag: "#teddysosokInspirasi", posts: "8,420 posts" },
  ];

  const whoToFollow = [
    { name: "Brawlhalla", username: "@Brawlhalla" },
    { name: "Peach 🍑 VTuber", username: "@peachmallo" },
    { name: "Zypontesting", username: "@zypon" },
  ];

  type PersonResult = {
    id: string;
    name: string;
    username: string;
    avatar: string;
    bio: string;
  };

  type SearchResults = {
    top?: any[];
    people?: PersonResult[];
    latest?: any[];
    media?: any[];
    lists?: any[];
  };

  function goToPremium() {
    currentPage.set("premium");
  }

  function goToUser(username: string) {
    currentViewedUsername.set(username);
    currentPage.set("view-user");
  }

  // Reactive statement untuk mengecek status verifikasi
  $: isVerified = $userSession.is_verified;

  // Search functionality
  let query = "";
  let showSuggestions = false;
  let showResults = false;
  let debounceTimer: ReturnType<typeof setTimeout>;
  let loading = false;
  let results: SearchResults = {};
  let liveSuggestions: PersonResult[] = [];
  let recentSearches: string[] = [];
  let showRecentSearches = false;

  // Load recent searches from localStorage
  function loadRecentSearches() {
    try {
      const saved = localStorage.getItem("recent_searches");
      if (saved) {
        recentSearches = JSON.parse(saved);
      }
    } catch (err) {
      console.error("Failed to load recent searches:", err);
      recentSearches = [];
    }
  }

  // Save recent searches to localStorage
  function saveRecentSearches() {
    try {
      localStorage.setItem("recent_searches", JSON.stringify(recentSearches));
    } catch (err) {
      console.error("Failed to save recent searches:", err);
    }
  }

  // Add to recent searches
  function addToRecentSearches(searchQuery: string) {
    if (!searchQuery.trim()) return;

    // Remove if already exists
    recentSearches = recentSearches.filter((s) => s !== searchQuery);
    // Add to beginning
    recentSearches = [searchQuery, ...recentSearches];
    // Keep only 3 most recent
    recentSearches = recentSearches.slice(0, 3);
    saveRecentSearches();
  }

  // Clear all recent searches
  function clearRecentSearches() {
    recentSearches = [];
    saveRecentSearches();
  }

  // Load recent searches on component mount
  loadRecentSearches();

  // Helper function untuk filter blocked users
  async function filterBlockedUsers(users: PersonResult[]) {
    if (!$userSession?.id || !users.length) return users;

    try {
      const filteredUsers = await Promise.all(
        users.map(async (user) => {
          if (user.id === $userSession.id) return user; // Don't filter self

          // Check block status
          const blockResponse = await fetch(
            `http://localhost:8080/api/auth/check-block-status`,
            {
              method: "POST",
              headers: {
                "Content-Type": "application/json",
                Authorization: `Bearer ${localStorage.getItem("token")}`,
              },
              body: JSON.stringify({
                user_id_1: $userSession.id,
                user_id_2: user.id,
              }),
            }
          );

          if (blockResponse.ok) {
            const blockData = await blockResponse.json();
            // If blocked, return null to filter out
            return blockData.is_blocked ? null : user;
          }

          return user; // If error checking, include user
        })
      );

      // Filter out null values (blocked users)
      return filteredUsers.filter((user) => user !== null);
    } catch (error) {
      console.error("Error filtering blocked users:", error);
      return users; // Return original users if error
    }
  }

  async function onInput(e: InputEvent) {
    query = (e.target as HTMLInputElement).value;
    clearTimeout(debounceTimer);

    if (query.length === 0) {
      showSuggestions = false;
      showRecentSearches = false;
      liveSuggestions = [];
      return;
    }

    showSuggestions = true;
    showRecentSearches = false;
    loading = true;

    debounceTimer = setTimeout(async () => {
      try {
        const res = await fetch(
          `http://localhost:8080/api/search/people?search=${encodeURIComponent(query)}`
        );
        const people = await res.json();

        // 🚫 Filter blocked users
        const filteredPeople = await filterBlockedUsers(people);
        liveSuggestions = filteredPeople;
      } catch (err) {
        console.error("Live search error:", err);
        liveSuggestions = [];
      } finally {
        loading = false;
      }
    }, 300);
  }

  async function executeSearch() {
    if (!query.trim()) return;

    showSuggestions = false;
    showRecentSearches = false;
    showResults = true;
    loading = true;

    // Add to recent searches
    addToRecentSearches(query);

    try {
      const res = await fetch(
        `http://localhost:8080/api/search/people?search=${encodeURIComponent(query)}`
      );
      const people = await res.json();

      // 🚫 Filter blocked users
      const filteredPeople = await filterBlockedUsers(people);

      results = {
        people: filteredPeople,
        top: [],
        latest: [],
        media: [],
        lists: [],
      };
    } catch (err) {
      console.error("Search failed:", err);
      results = { people: [] };
    } finally {
      loading = false;
    }
  }

  function selectSuggestion(username: string) {
    query = username;
    executeSearch();
  }

  function selectRecentSearch(searchQuery: string) {
    query = searchQuery;
    executeSearch();
  }

  function clearSearch() {
    showResults = false;
    showSuggestions = false;
    showRecentSearches = false;
    query = "";
    liveSuggestions = [];
  }

  function onSearchFocus() {
    if (!query && recentSearches.length > 0) {
      showRecentSearches = true;
    }
  }

  function redirectToExplore() {
    currentPage.set("explore");
  }
</script>

<div class="rightbar">
  {#if showResults}
    <SearchResult {query} {results} on:back={clearSearch} />
  {:else}
    <div class="search-container">
      <div class="search-bar">
        <input
          type="text"
          class="search"
          placeholder="Search..."
          bind:value={query}
          on:input={onInput}
          on:focus={onSearchFocus}
          on:keydown={(e) => e.key === "Enter" && executeSearch()}
        />
        {#if query}
          <button class="clear-search" on:click={clearSearch}>×</button>
        {/if}
      </div>

      {#if showSuggestions}
        <div class="suggestions">
          {#if loading}
            <div class="suggestion-item skeleton">Loading...</div>
          {:else if liveSuggestions.length > 0}
            {#each liveSuggestions as s}
              <div
                class="suggestion-item user-suggestion"
                on:click={() => goToUser(s.username)}
              >
                <img class="suggest-avatar" src={s.avatar} alt={s.name} />
                <div class="suggest-info">
                  <strong>{s.name}</strong><br />
                  <small>@{s.username}</small>
                </div>
              </div>
            {/each}
          {:else}
            <div class="suggestion-item">No matches found</div>
          {/if}
        </div>
      {/if}

      {#if showRecentSearches}
        <div class="recent-searches">
          <div class="recent-header">
            <h4>Recent searches</h4>
            <button class="clear-recent" on:click={clearRecentSearches}
              >Clear all</button
            >
          </div>
          {#each recentSearches as recent}
            <div
              class="recent-item"
              on:click={() => selectRecentSearch(recent)}
            >
              <span class="recent-icon">🕒</span>
              <span class="recent-text">{recent}</span>
            </div>
          {/each}
        </div>
      {/if}
    </div>

    <!-- Hanya tampilkan card Premium jika user belum verified -->
    {#if !isVerified}
      <div class="card">
        <h3>Subscribe to Premium</h3>
        <p>
          Subscribe to unlock new features and if eligible, receive a share of
          revenue.
        </p>
        <button class="subscribe" on:click={goToPremium}>Subscribe</button>
      </div>
    {/if}

    <div class="card">
      <h3>What's happening</h3>
      {#each trends as trend}
        <div class="trend">
          <div class="topic">{trend.topic}</div>
          <div class="tag">{trend.tag}</div>
          <div class="posts">{trend.posts}</div>
        </div>
      {/each}
      <button class="show-more" on:click={redirectToExplore}>Show more</button>
    </div>

    <div class="card">
      <h3>Who to follow</h3>
      {#each whoToFollow as user}
        <div class="follow-row">
          <div class="user">
            <div class="name">{user.name}</div>
            <div class="username">{user.username}</div>
          </div>
          <button class="follow">Follow</button>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  *,
  *::before,
  *::after {
    box-sizing: border-box;
  }

  .rightbar {
    width: 300px;
    max-width: 100%;
    flex-shrink: 0;
    height: 100vh;
    position: sticky;
    top: 0;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 1rem;
    padding: 1rem;
    background: var(--bg-primary);
    color: var(--text-primary);
  }

  .search-container {
    position: relative;
  }

  .search-bar {
    position: relative;
  }

  .search {
    width: 100%;
    padding: 0.75rem;
    border-radius: 999px;
    border: none;
    background: var(--bg-secondary);
    color: var(--text-primary);
    font-size: 0.95rem;
  }

  .search:focus {
    outline: none;
    background: var(--bg-tertiary);
    border: 1px solid var(--accent-color);
  }

  .search::placeholder {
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

  .suggestions {
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    background: var(--bg-secondary);
    border-radius: 0.5rem;
    margin-top: 0.5rem;
    max-height: 300px;
    overflow-y: auto;
    z-index: 1000;
    border: 1px solid var(--border-color);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
  }

  .suggestion-item {
    padding: 0.75rem;
    cursor: pointer;
    border-bottom: 1px solid var(--border-color);
    transition: background-color 0.2s;
    color: var(--text-primary);
  }

  .suggestion-item:hover {
    background: var(--bg-tertiary);
  }

  .suggestion-item:last-child {
    border-bottom: none;
  }

  .user-suggestion {
    display: flex;
    gap: 0.75rem;
    align-items: center;
  }

  .suggest-avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    object-fit: cover;
    flex-shrink: 0;
  }

  .suggest-info {
    flex: 1;
    min-width: 0;
  }

  .suggest-info strong {
    font-size: 0.9rem;
    display: block;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--text-primary);
  }

  .suggest-info small {
    color: var(--text-secondary);
    font-size: 0.8rem;
  }

  .skeleton {
    color: var(--text-muted);
    font-style: italic;
    text-align: center;
  }

  .recent-searches {
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    background: var(--bg-secondary);
    border-radius: 0.5rem;
    margin-top: 0.5rem;
    z-index: 1000;
    border: 1px solid var(--border-color);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
  }

  .recent-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.75rem;
    border-bottom: 1px solid var(--border-color);
  }

  .recent-header h4 {
    margin: 0;
    font-size: 0.9rem;
    font-weight: 600;
    color: var(--text-primary);
  }

  .clear-recent {
    background: none;
    border: none;
    color: var(--accent-color);
    cursor: pointer;
    font-size: 0.8rem;
    padding: 0.25rem;
    border-radius: 4px;
    transition: background-color 0.2s;
  }

  .clear-recent:hover {
    background: var(--bg-tertiary);
  }

  .recent-item {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem;
    cursor: pointer;
    transition: background-color 0.2s;
    border-bottom: 1px solid var(--border-color);
    color: var(--text-primary);
  }

  .recent-item:hover {
    background: var(--bg-tertiary);
  }

  .recent-item:last-child {
    border-bottom: none;
  }

  .recent-icon {
    font-size: 0.9rem;
    opacity: 0.7;
    color: var(--text-secondary);
  }

  .recent-text {
    flex: 1;
    font-size: 0.9rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--text-primary);
  }

  .card {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 1rem;
    padding: 1rem;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    width: 100%;
  }

  .card h3 {
    font-size: 1.1rem;
    margin-bottom: 0.5rem;
    color: var(--text-primary);
  }

  .subscribe,
  .show-more {
    width: 100%;
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.6rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: bold;
    font-size: 0.85rem;
    text-align: center;
    transition: background 0.2s;
  }

  .subscribe:hover,
  .show-more:hover {
    background: var(--accent-hover);
  }

  .trend {
    border-bottom: 1px solid var(--border-color);
    padding: 0.5rem 0;
  }

  .trend .topic,
  .trend .tag,
  .trend .posts {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .trend .topic {
    font-size: 0.75rem;
    color: var(--text-secondary);
  }

  .trend .tag {
    font-weight: bold;
    color: var(--text-primary);
  }

  .trend .posts {
    font-size: 0.75rem;
    color: var(--text-secondary);
  }

  .follow-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-bottom: 1px solid var(--border-color);
    padding: 0.5rem 0;
  }

  .user .name,
  .user .username {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user .name {
    font-weight: 600;
    color: var(--text-primary);
  }

  .user .username {
    font-size: 0.8rem;
    color: var(--text-secondary);
  }

  .follow {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.4rem 1rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: bold;
    font-size: 0.8rem;
    transition: background 0.2s;
  }

  .follow:hover {
    background: var(--accent-hover);
  }

  @media (max-width: 1024px) {
    .rightbar {
      display: none;
    }
  }
</style>
