<script lang="ts">
  import { currentPage, currentViewedUsername } from "../store/currentPage";
  import { userSession } from "../store/userSession";
  import SearchResult from "../components/SearchResult.svelte";

  function goToUser(username: string) {
    currentViewedUsername.set(username);
    currentPage.set("view-user");
  }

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

  let query = "";
  let showSuggestions = false;
  let showResults = false;
  let debounceTimer: ReturnType<typeof setTimeout>;
  let loading = false;
  let results: SearchResults = {};
  let liveSuggestions: PersonResult[] = [];
  let recentSearches: string[] = [];
  let showRecentSearches = false;

  let section: "forYou" | "trending" | "news" | "sports" | "entertainment" =
    "forYou";
  const tabs = [
    "forYou",
    "trending",
    "news",
    "sports",
    "entertainment",
  ] as const;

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
      showResults = false; // ✅ Hide results juga
      liveSuggestions = [];
      // ✅ Reset pagination
      pagination = {
        currentPage: 1,
        totalPages: 1,
        totalResults: 0,
        hasNext: false,
        hasPrevious: false,
        resultsPerPage: 10,
      };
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

  // ✅ Tambahkan pagination state
  let pagination = {
    currentPage: 1,
    totalPages: 1,
    totalResults: 0,
    hasNext: false,
    hasPrevious: false,
    resultsPerPage: 10,
  };

  // ✅ TAMBAH INI - Items per page state
  let itemsPerPage = 5; // Default 5 items per page
  const itemsPerPageOptions = [5, 10, 15, 20]; // Options yang bisa dipilih

  async function executeSearch(page: number = 1) {
    if (!query.trim()) return;

    showSuggestions = false;
    showRecentSearches = false;
    showResults = true;
    loading = true;

    if (page === 1) {
      addToRecentSearches(query);
    }

    try {
      const res = await fetch(
        `http://localhost:8080/api/search/people?search=${encodeURIComponent(query)}`
      );

      const data = await res.json();
      const filteredPeople = await filterBlockedUsers(data);

      // ✅ TAMBAH INI - Real pagination dengan itemsPerPage
      const totalItems = filteredPeople.length;
      const totalPages = Math.ceil(totalItems / itemsPerPage);

      const startIndex = (page - 1) * itemsPerPage;
      const endIndex = startIndex + itemsPerPage;
      const paginatedData = filteredPeople.slice(startIndex, endIndex);

      results = {
        people: paginatedData,
        top: [],
        latest: [],
        media: [],
        lists: [],
      };

      pagination = {
        currentPage: page,
        totalPages: totalPages,
        totalResults: totalItems,
        hasNext: page < totalPages,
        hasPrevious: page > 1,
        resultsPerPage: itemsPerPage,
      };
    } catch (err) {
      console.error("Search failed:", err);
      results = { people: [] };
      pagination = {
        currentPage: 1,
        totalPages: 1,
        totalResults: 0,
        hasNext: false,
        hasPrevious: false,
        resultsPerPage: 10,
      };
    } finally {
      loading = false;
    }
  }

  // ✅ TAMBAH INI - Function untuk change items per page
  function changeItemsPerPage(newItemsPerPage: number) {
    itemsPerPage = newItemsPerPage;
    executeSearch(1); // Reset ke page 1
  }

  // ✅ Tambahkan function untuk handle page change dari SearchResult
  function handlePageChange(event: CustomEvent) {
    const { page, tab, query: searchQuery } = event.detail;

    // Update query jika berbeda
    if (searchQuery !== query) {
      query = searchQuery;
    }

    // Execute search dengan page baru
    executeSearch(page);
  }

  // Update fungsi yang memanggil executeSearch
  function selectSuggestion(username: string) {
    query = username;
    executeSearch(1); // Reset ke page 1
  }

  function selectRecentSearch(searchQuery: string) {
    query = searchQuery;
    executeSearch(1); // Reset ke page 1
  }

  function clearSearch() {
    showResults = false;
    showSuggestions = false;
    showRecentSearches = false;
    query = "";
    liveSuggestions = [];
    // ✅ Reset pagination
    pagination = {
      currentPage: 1,
      totalPages: 1,
      totalResults: 0,
      hasNext: false,
      hasPrevious: false,
      resultsPerPage: 10,
    };
  }

  function onSearchFocus() {
    if (!query && recentSearches.length > 0) {
      showRecentSearches = true;
    }
  }
</script>

<div class="explore-page">
  <div class="search-container">
    <div class="search-bar">
      <div class="search-input-wrapper">
        <span class="search-icon">🔍</span>
        <input
          type="text"
          placeholder="Search users..."
          bind:value={query}
          on:input={onInput}
          on:focus={onSearchFocus}
          on:keydown={(e) => e.key === "Enter" && executeSearch()}
          class="search-input"
        />
        {#if query}
          <button
            class="clear-btn"
            on:click={clearSearch}
            aria-label="Clear search">×</button
          >
        {/if}
      </div>
    </div>

    {#if showSuggestions}
      <div class="dropdown suggestions">
        {#if loading}
          <div class="skeleton">
            <div class="skeleton-avatar"></div>
            <div class="skeleton-text">
              <div class="skeleton-line"></div>
              <div class="skeleton-line short"></div>
            </div>
          </div>
        {:else if liveSuggestions.length > 0}
          {#each liveSuggestions as s}
            <div class="user-card" on:click={() => goToUser(s.username)}>
              <img class="suggest-avatar" src={s.avatar} alt={s.name} />
              <div class="user-info">
                <div class="user-name">{s.name}</div>
                <div class="user-username">@{s.username}</div>
                {#if s.bio}
                  <div class="user-bio">{s.bio}</div>
                {/if}
              </div>
            </div>
          {/each}
        {:else}
          <div class="no-results">
            <span class="no-results-icon">🔍</span>
            <p>No users found for "{query}"</p>
          </div>
        {/if}
      </div>
    {/if}

    {#if showRecentSearches}
      <div class="dropdown recent-searches">
        <div class="recent-header">
          <h4>Recent searches</h4>
          <button class="clear-recent" on:click={clearRecentSearches}
            >Clear all</button
          >
        </div>
        {#each recentSearches as recent}
          <div class="recent-item" on:click={() => selectRecentSearch(recent)}>
            <span class="recent-icon">🕒</span>
            <span class="recent-text">{recent}</span>
          </div>
        {/each}
      </div>
    {/if}
  </div>

  <!-- ✅ TAMBAH INI - Sebelum SearchResult component -->
  {#if showResults}
    <div class="pagination-controls">
      <div class="items-per-page">
        <span class="items-label">Show:</span>
        {#each itemsPerPageOptions as option}
          <button
            class="items-btn"
            class:active={itemsPerPage === option}
            on:click={() => changeItemsPerPage(option)}
          >
            {option}
          </button>
        {/each}
        <span class="items-label">items per page</span>
      </div>
    </div>

    <SearchResult
      {query}
      {results}
      {pagination}
      on:pageChange={handlePageChange}
      on:back={clearSearch}
    />
  {:else}
    <nav class="explore-tabs">
      {#each tabs as t}
        <button
          class="tab-btn"
          class:active={section === t}
          on:click={() => (section = t)}
        >
          {t === "forYou" ? "For You" : t.charAt(0).toUpperCase() + t.slice(1)}
        </button>
      {/each}
    </nav>

    <div class="explore-content">
      {#if section === "forYou"}
        <div class="content-section">
          <h2>Today's News</h2>
          <div class="news-card">
            <ul class="news-list">
              <li class="news-item">
                <div class="news-content">
                  <h3>
                    Trump's Tariff on Foreign Films Creates Industry Controversy
                  </h3>
                  <p class="news-meta">Trending in Politics • 2.5k posts</p>
                </div>
              </li>
              <li class="news-item">
                <div class="news-content">
                  <h3>Jets Clinch Playoff Series Against Patriots</h3>
                  <p class="news-meta">Trending in Sports • 1.8k posts</p>
                </div>
              </li>
              <li class="news-item">
                <div class="news-content">
                  <h3>Warriors and Timberwolves Clash in Epic Finals</h3>
                  <p class="news-meta">Trending in Sports • 3.2k posts</p>
                </div>
              </li>
            </ul>
          </div>
        </div>

        <div class="content-section">
          <h3>Trending in Indonesia</h3>
          <div class="trend-card">
            <ul class="trend-list">
              <li class="trend-item">
                <div class="trend-content">
                  <span class="trend-name">Melani</span>
                  <span class="trend-posts">42.5k posts</span>
                </div>
              </li>
              <li class="trend-item">
                <div class="trend-content">
                  <span class="trend-name">#InfinityMedicalClinicxEST</span>
                  <span class="trend-posts">18.2k posts</span>
                </div>
              </li>
              <li class="trend-item">
                <div class="trend-content">
                  <span class="trend-name">Mecima</span>
                  <span class="trend-posts">12.1k posts</span>
                </div>
              </li>
            </ul>
          </div>
        </div>
      {:else}
        <div class="content-section">
          <div class="coming-soon">
            <h3>
              {section.charAt(0).toUpperCase() + section.slice(1)} content coming
              soon...
            </h3>
            <p>We're working hard to bring you the best {section} content.</p>
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .explore-page {
    color: var(--text-primary);
    padding: 1rem;
    background: var(--bg-primary);
    min-height: 100vh;
  }

  .search-container {
    position: relative;
    margin-bottom: 1.5rem;
  }

  .search-bar {
    width: 100%;
  }

  .search-input-wrapper {
    position: relative;
    display: flex;
    align-items: center;
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 999px;
    transition: all 0.2s;
  }

  .search-input-wrapper:focus-within {
    border-color: var(--accent-color);
    box-shadow: 0 0 0 3px rgba(29, 161, 242, 0.1);
  }

  .search-icon {
    padding-left: 1rem;
    color: var(--text-secondary);
    font-size: 1rem;
  }

  .search-input {
    flex: 1;
    padding: 0.75rem 1rem;
    border: none;
    background: transparent;
    color: var(--text-primary);
    font-size: 1rem;
    outline: none;
  }

  .search-input::placeholder {
    color: var(--text-secondary);
  }

  .clear-btn {
    position: absolute;
    right: 0.75rem;
    background: var(--bg-tertiary);
    border: none;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    color: var(--text-secondary);
    cursor: pointer;
    font-size: 1rem;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.2s;
  }

  .clear-btn:hover {
    background: var(--danger-color);
    color: white;
  }

  .dropdown {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 1rem;
    margin-top: 0.5rem;
    max-height: 400px;
    overflow-y: auto;
    position: absolute;
    left: 0;
    right: 0;
    z-index: 1000;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
  }

  .suggestions {
    padding: 0.5rem 0;
  }

  .skeleton {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem;
    animation: pulse 1.5s ease-in-out infinite;
  }

  .skeleton-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background: var(--bg-tertiary);
  }

  .skeleton-text {
    flex: 1;
  }

  .skeleton-line {
    height: 12px;
    background: var(--bg-tertiary);
    border-radius: 6px;
    margin-bottom: 0.5rem;
  }

  .skeleton-line.short {
    width: 60%;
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

  .user-card {
    display: flex;
    align-items: flex-start;
    gap: 0.75rem;
    padding: 0.75rem 1rem;
    cursor: pointer;
    transition: background 0.2s;
    border-bottom: 1px solid var(--border-color);
  }

  .user-card:hover {
    background: var(--bg-tertiary);
  }

  .user-card:last-child {
    border-bottom: none;
  }

  .suggest-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
    flex-shrink: 0;
    border: 1px solid var(--border-color);
  }

  .user-info {
    flex: 1;
    min-width: 0;
  }

  .user-name {
    font-weight: 600;
    color: var(--text-primary);
    margin-bottom: 0.25rem;
  }

  .user-username {
    color: var(--text-secondary);
    font-size: 0.9rem;
    margin-bottom: 0.25rem;
  }

  .user-bio {
    color: var(--text-secondary);
    font-size: 0.85rem;
    line-height: 1.3;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .no-results {
    text-align: center;
    padding: 2rem 1rem;
    color: var(--text-secondary);
  }

  .no-results-icon {
    font-size: 2rem;
    margin-bottom: 0.5rem;
    display: block;
    opacity: 0.5;
  }

  .recent-searches {
    padding: 0;
  }

  .recent-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem;
    border-bottom: 1px solid var(--border-color);
  }

  .recent-header h4 {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    color: var(--text-primary);
  }

  .clear-recent {
    background: none;
    border: none;
    color: var(--accent-color);
    cursor: pointer;
    font-size: 0.9rem;
    padding: 0.25rem 0.5rem;
    border-radius: 4px;
    transition: background 0.2s;
  }

  .clear-recent:hover {
    background: rgba(29, 161, 242, 0.1);
  }

  .recent-item {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem 1rem;
    cursor: pointer;
    transition: background 0.2s;
    border-bottom: 1px solid var(--border-color);
  }

  .recent-item:hover {
    background: var(--bg-tertiary);
  }

  .recent-item:last-child {
    border-bottom: none;
  }

  .recent-icon {
    font-size: 1rem;
    opacity: 0.7;
  }

  .recent-text {
    flex: 1;
    font-size: 0.95rem;
    color: var(--text-primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .explore-tabs {
    display: flex;
    gap: 0;
    margin-bottom: 1.5rem;
    overflow-x: auto;
    border-bottom: 1px solid var(--border-color);
  }

  .tab-btn {
    background: none;
    border: none;
    padding: 1rem 1.5rem;
    color: var(--text-secondary);
    cursor: pointer;
    position: relative;
    transition: color 0.2s;
    font-weight: 500;
    white-space: nowrap;
  }

  .tab-btn:hover {
    color: var(--text-primary);
    background: var(--bg-secondary);
  }

  .tab-btn.active {
    color: var(--accent-color);
  }

  .tab-btn.active::after {
    content: "";
    position: absolute;
    bottom: -1px;
    left: 0;
    right: 0;
    height: 3px;
    background: var(--accent-color);
    border-radius: 2px 2px 0 0;
  }

  .explore-content {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .content-section h2,
  .content-section h3 {
    margin: 0 0 1rem 0;
    color: var(--text-primary);
    font-weight: 700;
  }

  .content-section h2 {
    font-size: 1.5rem;
  }

  .content-section h3 {
    font-size: 1.25rem;
  }

  .news-card,
  .trend-card {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 1rem;
    overflow: hidden;
  }

  .news-list,
  .trend-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .news-item,
  .trend-item {
    border-bottom: 1px solid var(--border-color);
    transition: background 0.2s;
  }

  .news-item:hover,
  .trend-item:hover {
    background: var(--bg-tertiary);
  }

  .news-item:last-child,
  .trend-item:last-child {
    border-bottom: none;
  }

  .news-content,
  .trend-content {
    padding: 1rem;
    cursor: pointer;
  }

  .news-content h3 {
    margin: 0 0 0.5rem 0;
    font-size: 1rem;
    color: var(--text-primary);
    line-height: 1.4;
  }

  .news-meta {
    color: var(--text-secondary);
    font-size: 0.85rem;
    margin: 0;
  }

  .trend-name {
    color: var(--text-primary);
    font-weight: 600;
    display: block;
    margin-bottom: 0.25rem;
  }

  .trend-posts {
    color: var(--text-secondary);
    font-size: 0.85rem;
  }

  .coming-soon {
    text-align: center;
    padding: 3rem 1rem;
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 1rem;
  }

  .coming-soon h3 {
    color: var(--text-primary);
    margin-bottom: 0.5rem;
  }

  .coming-soon p {
    color: var(--text-secondary);
    margin: 0;
  }

  /* ✅ TAMBAH INI - Pagination controls styles */
  .pagination-controls {
    display: flex;
    justify-content: center;
    align-items: center;
    margin-bottom: 1rem;
    padding: 1rem;
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 0.75rem;
  }

  .items-per-page {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .items-label {
    color: var(--text-secondary);
    font-size: 0.9rem;
    font-weight: 500;
  }

  .items-btn {
    background: var(--bg-tertiary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    padding: 0.4rem 0.8rem;
    border-radius: 0.5rem;
    cursor: pointer;
    transition: all 0.2s;
    font-size: 0.9rem;
    font-weight: 500;
  }

  .items-btn:hover {
    background: var(--bg-primary);
    border-color: var(--accent-color);
  }

  .items-btn.active {
    background: var(--accent-color);
    color: white;
    border-color: var(--accent-color);
  }

  @media (max-width: 768px) {
    .explore-page {
      padding: 0.5rem;
    }

    .explore-tabs {
      margin: 0 -0.5rem 1.5rem -0.5rem;
    }

    .tab-btn {
      padding: 1rem;
      font-size: 0.9rem;
    }

    .user-card {
      padding: 1rem;
    }

    .suggest-avatar {
      width: 36px;
      height: 36px;
    }

    .news-content,
    .trend-content {
      padding: 0.75rem;
    }
  }
</style>
