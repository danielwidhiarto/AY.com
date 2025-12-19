<script lang="ts">
  import { onMount } from "svelte";
  import { currentPage, currentViewedCommunityId } from "../store/currentPage";
  import { userSession } from "../store/userSession";
  import { get } from "svelte/store";
  import PaginationNav from "./PaginationNav.svelte";

  // Tab: 0 = Joined, 1 = Pending, 2 = Available
  let activeTab = 0;

  let userId: number | null = get(userSession).id;
  let joined: any[] = [];
  let pending: any[] = [];
  let available: any[] = [];
  let error = "";
  let search = "";

  // Pagination state
  let page = [1, 1, 1];
  let pageSize = [25, 25, 25];

  onMount(async () => {
    try {
      if (!userId) return;
      // Joined
      const resJoined = await fetch(
        `http://localhost:8080/api/community/user/${userId}`
      );
      joined = (await resJoined.json()).communities || [];
      // Pending
      const resPending = await fetch(
        `http://localhost:8080/api/community/user/${userId}/pending`
      );
      pending = (await resPending.json()).communities || [];
      // Available
      const resAvail = await fetch("http://localhost:8080/api/communities");
      const allAvail = (await resAvail.json()).communities || [];
      const joinedIds = new Set(joined.map((c) => c.id));
      const pendingIds = new Set(pending.map((c) => c.id));
      available = allAvail.filter(
        (c) => !joinedIds.has(c.id) && !pendingIds.has(c.id)
      );
    } catch (e) {
      error = e.message;
    }
  });

  function viewCommunity(id: number) {
    currentViewedCommunityId.set(id);
    currentPage.set("community-detail");
  }
  function goCreate() {
    currentPage.set("create-community");
  }

  async function requestToJoin(id: number) {
    if (!userId) return alert("Not logged in!");
    try {
      const res = await fetch(
        `http://localhost:8080/api/community/${id}/join`,
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ user_id: userId }),
        }
      );
      if (!res.ok) throw new Error("Request failed");
      alert("Join request sent!");
      // Update local state
      const moved = available.find((c) => c.id === id);
      available = available.filter((c) => c.id !== id);
      if (moved) pending = [moved, ...pending];
    } catch (err) {
      alert("Failed to send join request");
    }
  }

  function searchFilter(list: any[]) {
    if (!search) return list;
    return list.filter(
      (c) =>
        c.name?.toLowerCase().includes(search.toLowerCase()) ||
        c.description?.toLowerCase().includes(search.toLowerCase())
    );
  }
  function paginate(list: any[], tabIdx: number) {
    const start = (page[tabIdx] - 1) * pageSize[tabIdx];
    return list.slice(start, start + pageSize[tabIdx]);
  }
  function setPage(tabIdx: number, newPage: number) {
    page[tabIdx] = newPage;
  }
  function setPageSize(tabIdx: number, newSize: number) {
    pageSize[tabIdx] = newSize;
    page[tabIdx] = 1;
  }
</script>

<div class="communities">
  <div class="header">
    <h2>Communities</h2>
    <button class="create-btn" on:click={goCreate}>+ Create Community</button>
  </div>

  <div class="search-container">
    <input
      type="text"
      placeholder="Search communities..."
      bind:value={search}
      class="search-input"
    />
  </div>

  <div class="tabs">
    <button
      class="tab-btn"
      class:active={activeTab === 0}
      on:click={() => (activeTab = 0)}
    >
      Joined ({joined.length})
    </button>
    <button
      class="tab-btn"
      class:active={activeTab === 1}
      on:click={() => (activeTab = 1)}
    >
      Pending ({pending.length})
    </button>
    <button
      class="tab-btn"
      class:active={activeTab === 2}
      on:click={() => (activeTab = 2)}
    >
      Available ({available.length})
    </button>
  </div>

  {#if error}
    <div class="error-message">
      <span class="error-icon">⚠️</span>
      <p>{error}</p>
    </div>
  {/if}

  <!-- JOINED -->
  {#if activeTab === 0}
    {#if joined.length === 0}
      <div class="empty-state">
        <div class="empty-icon">👥</div>
        <h3>No communities joined yet</h3>
        <p>
          You haven't joined any communities. Browse available communities to
          get started!
        </p>
      </div>
    {:else}
      <PaginationNav
        total={searchFilter(joined).length}
        page={page[0]}
        pageSize={pageSize[0]}
        on:pageChange={(e) => setPage(0, e.detail)}
        on:pageSizeChange={(e) => setPageSize(0, e.detail)}
      />
      <div class="list">
        {#each paginate(searchFilter(joined), 0) as c}
          <div class="card joined" on:click={() => viewCommunity(c.id)}>
            <img
              src={c.logo_url || "/default-community.png"}
              alt="logo"
              class="community-logo"
            />
            <div class="card-content">
              <h3>{c.name}</h3>
              <p class="description">{c.description}</p>
              <div class="categories">{c.categories?.join(", ")}</div>
            </div>
            <span class="badge badge-joined">JOINED</span>
          </div>
        {/each}
      </div>
    {/if}
  {/if}

  <!-- PENDING -->
  {#if activeTab === 1}
    {#if pending.length === 0}
      <div class="empty-state">
        <div class="empty-icon">⏳</div>
        <h3>No pending requests</h3>
        <p>You don't have any pending join requests at the moment.</p>
      </div>
    {:else}
      <PaginationNav
        total={searchFilter(pending).length}
        page={page[1]}
        pageSize={pageSize[1]}
        on:pageChange={(e) => setPage(1, e.detail)}
        on:pageSizeChange={(e) => setPageSize(1, e.detail)}
      />
      <div class="list">
        {#each paginate(searchFilter(pending), 1) as c}
          <div class="card pending" on:click={() => viewCommunity(c.id)}>
            <img
              src={c.logo_url || "/default-community.png"}
              alt="logo"
              class="community-logo"
            />
            <div class="card-content">
              <h3>{c.name}</h3>
              <p class="description">{c.description}</p>
              <div class="categories">{c.categories?.join(", ")}</div>
            </div>
            <span class="badge badge-pending">PENDING</span>
          </div>
        {/each}
      </div>
    {/if}
  {/if}

  <!-- AVAILABLE -->
  {#if activeTab === 2}
    {#if available.length === 0}
      <div class="empty-state">
        <div class="empty-icon">🔍</div>
        <h3>No more communities available</h3>
        <p>
          You've already joined or requested to join all available communities.
        </p>
      </div>
    {:else}
      <PaginationNav
        total={searchFilter(available).length}
        page={page[2]}
        pageSize={pageSize[2]}
        on:pageChange={(e) => setPage(2, e.detail)}
        on:pageSizeChange={(e) => setPageSize(2, e.detail)}
      />
      <div class="list">
        {#each paginate(searchFilter(available), 2) as c}
          <div class="card available" on:click={() => viewCommunity(c.id)}>
            <img
              src={c.logo_url || "/default-community.png"}
              alt="logo"
              class="community-logo"
            />
            <div class="card-content">
              <h3>{c.name}</h3>
              <p class="description">{c.description}</p>
              <div class="categories">{c.categories?.join(", ")}</div>
            </div>
            <button
              class="join-btn"
              on:click|stopPropagation={() => requestToJoin(c.id)}
            >
              Request to Join
            </button>
          </div>
        {/each}
      </div>
    {/if}
  {/if}
</div>

<style>
  .communities {
    padding: 2rem;
    max-width: 900px;
    margin: 0 auto;
    background: var(--bg-primary);
    color: var(--text-primary);
    min-height: 100vh;
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 2rem;
  }

  .header h2 {
    margin: 0;
    font-size: 2rem;
    color: var(--text-primary);
  }

  .create-btn {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: bold;
    font-size: 0.9rem;
    transition: background 0.2s;
  }

  .create-btn:hover {
    background: var(--accent-hover);
  }

  .search-container {
    margin-bottom: 2rem;
  }

  .search-input {
    width: 100%;
    padding: 0.75rem 1rem;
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

  .tabs {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 2rem;
    border-bottom: 1px solid var(--border-color);
  }

  .tab-btn {
    background: transparent;
    border: none;
    color: var(--text-secondary);
    font-size: 1rem;
    font-weight: 600;
    padding: 1rem 1.5rem;
    border-bottom: 3px solid transparent;
    cursor: pointer;
    transition: all 0.2s;
    border-radius: 0;
  }

  .tab-btn:hover {
    color: var(--text-primary);
    background: var(--bg-secondary);
  }

  .tab-btn.active {
    color: var(--accent-color);
    border-bottom-color: var(--accent-color);
    background: var(--bg-secondary);
  }

  .error-message {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    background: var(--danger-color);
    color: white;
    padding: 1rem;
    border-radius: 0.5rem;
    margin-bottom: 2rem;
  }

  .error-icon {
    font-size: 1.25rem;
  }

  .error-message p {
    margin: 0;
    font-weight: 500;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    padding: 4rem 2rem;
    color: var(--text-secondary);
  }

  .empty-icon {
    font-size: 4rem;
    margin-bottom: 1rem;
    opacity: 0.5;
  }

  .empty-state h3 {
    font-size: 1.5rem;
    margin-bottom: 0.5rem;
    color: var(--text-primary);
  }

  .empty-state p {
    font-size: 1rem;
    max-width: 400px;
    line-height: 1.5;
    margin: 0;
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    margin-bottom: 2rem;
  }

  .card {
    display: flex;
    align-items: center;
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    padding: 1.5rem;
    border-radius: 1rem;
    cursor: pointer;
    transition: all 0.2s;
    position: relative;
  }

  .card:hover {
    border-color: var(--accent-color);
    background: var(--bg-tertiary);
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }

  .card.joined {
    border-left: 4px solid var(--accent-color);
  }

  .card.pending {
    border-left: 4px solid var(--warning-color);
  }

  .card.available {
    border-left: 4px solid var(--success-color);
  }

  .community-logo {
    width: 64px;
    height: 64px;
    object-fit: cover;
    margin-right: 1.5rem;
    border-radius: 0.75rem;
    background: var(--bg-tertiary);
    border: 1px solid var(--border-color);
    flex-shrink: 0;
  }

  .card-content {
    flex: 1;
    min-width: 0;
  }

  .card-content h3 {
    margin: 0 0 0.5rem 0;
    font-size: 1.25rem;
    color: var(--text-primary);
    font-weight: 600;
  }

  .description {
    margin: 0 0 0.75rem 0;
    color: var(--text-secondary);
    line-height: 1.4;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .categories {
    color: var(--accent-color);
    font-size: 0.9rem;
    font-weight: 500;
  }

  .badge {
    margin-left: auto;
    padding: 0.5rem 1rem;
    border-radius: 999px;
    font-size: 0.8rem;
    font-weight: bold;
    text-transform: uppercase;
    letter-spacing: 0.5px;
    flex-shrink: 0;
  }

  .badge-joined {
    background: var(--accent-color);
    color: white;
  }

  .badge-pending {
    background: var(--warning-color);
    color: white;
  }

  .join-btn {
    margin-left: auto;
    background: var(--success-color);
    color: white;
    border: none;
    font-weight: bold;
    border-radius: 999px;
    padding: 0.75rem 1.5rem;
    cursor: pointer;
    transition: background 0.2s;
    flex-shrink: 0;
  }

  .join-btn:hover {
    background: var(--success-hover, #218838);
  }

  @media (max-width: 768px) {
    .communities {
      padding: 1rem;
    }

    .header {
      flex-direction: column;
      gap: 1rem;
      align-items: stretch;
    }

    .tabs {
      flex-direction: column;
      gap: 0;
    }

    .tab-btn {
      border-bottom: 1px solid var(--border-color);
      border-radius: 0;
    }

    .tab-btn.active {
      border-bottom-color: var(--accent-color);
    }

    .card {
      flex-direction: column;
      align-items: flex-start;
      text-align: left;
    }

    .community-logo {
      margin-right: 0;
      margin-bottom: 1rem;
      align-self: center;
    }

    .card-content {
      width: 100%;
      margin-bottom: 1rem;
    }

    .badge,
    .join-btn {
      margin-left: 0;
      align-self: stretch;
      text-align: center;
    }
  }
</style>
