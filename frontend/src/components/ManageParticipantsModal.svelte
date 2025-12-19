<script lang="ts">
  type User = {
    id: string;
    name: string;
    username: string;
    avatar: string;
  };

  import { createEventDispatcher } from "svelte";
  const dispatch = createEventDispatcher();

  export let show: boolean;
  export let title: string; // "Add People" atau "Remove People"
  export let participants: User[] = []; // Daftar peserta saat ini (untuk Remove)
  export let isAddMode: boolean = true; // true untuk Add, false untuk Remove

  let query = "";
  let users: User[] = [];
  let selected: User[] = [];
  let isLoading = false;

  async function searchUsers() {
    if (query.length < 2) {
      users = [];
      return;
    }

    isLoading = true;
    try {
      const res = await fetch(
        "http://localhost:8080/api/users?search=" + encodeURIComponent(query)
      );
      if (!res.ok) throw new Error("Failed to fetch");
      users = await res.json();
    } catch (err) {
      console.error("❌ Error search:", err);
      users = [];
    } finally {
      isLoading = false;
    }
  }

  function toggle(u: User) {
    if (selected.find((x) => x.id === u.id)) {
      selected = selected.filter((x) => x.id !== u.id);
    } else {
      selected = [...selected, u];
    }
  }

  function close() {
    show = false;
    // Reset state when closing
    selected = [];
    query = "";
    users = [];
  }

  function confirm() {
    dispatch(
      "confirm",
      selected.map((u) => ({ ...u, id: parseInt(u.id) }))
    );
    // Reset state
    selected = [];
    query = "";
    users = [];
    show = false;
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Escape") {
      close();
    }
  }

  // Clear search when switching modes
  $: if (show) {
    query = "";
    users = [];
    selected = [];
  }
</script>

<svelte:window on:keydown={handleKeydown} />

{#if show}
  <div class="backdrop" on:click={close} />

  <div class="modal">
    <header class="modal-header">
      <button class="close-btn" on:click={close} aria-label="Close modal">
        ×
      </button>
      <h2 class="modal-title">{title}</h2>
      <button
        class="confirm-btn"
        on:click={confirm}
        disabled={selected.length === 0}
        aria-label="Confirm selection"
      >
        {#if isAddMode}
          Add ({selected.length})
        {:else}
          Remove ({selected.length})
        {/if}
      </button>
    </header>

    <div class="search-container">
      <div class="search-input-wrapper">
        <span class="search-icon">🔍</span>
        <input
          type="text"
          placeholder={isAddMode
            ? "Search people to add..."
            : "Search current participants..."}
          bind:value={query}
          on:input={searchUsers}
          class="search-input"
          autofocus
        />
        {#if query}
          <button
            class="clear-search"
            on:click={() => {
              query = "";
              users = [];
            }}
            aria-label="Clear search"
          >
            ×
          </button>
        {/if}
      </div>
    </div>

    <div class="results-container">
      {#if selected.length > 0}
        <div class="selected-section">
          <h3 class="section-title">
            Selected ({selected.length})
          </h3>
          <div class="selected-chips">
            {#each selected as user}
              <div class="user-chip">
                <img src={user.avatar} alt={user.name} class="chip-avatar" />
                <span class="chip-name">{user.name}</span>
                <button
                  class="remove-chip"
                  on:click={() => toggle(user)}
                  aria-label="Remove {user.name}"
                >
                  ×
                </button>
              </div>
            {/each}
          </div>
        </div>
      {/if}

      <div class="search-results">
        {#if isAddMode}
          {#if isLoading}
            <div class="loading-state">
              <div class="loading-spinner"></div>
              <p>Searching users...</p>
            </div>
          {:else if query.length >= 2}
            {#if users.length > 0}
              <h3 class="section-title">Search Results</h3>
              <ul class="results-list">
                {#each users as user}
                  <li
                    class="user-item"
                    class:selected={selected.find((x) => x.id === user.id)}
                    on:click={() => toggle(user)}
                    on:keydown={(e) => e.key === "Enter" && toggle(user)}
                    tabindex="0"
                    role="button"
                    aria-pressed={!!selected.find((x) => x.id === user.id)}
                  >
                    <img
                      src={user.avatar}
                      alt={user.name}
                      class="user-avatar"
                    />
                    <div class="user-info">
                      <span class="user-name">{user.name}</span>
                      <span class="user-username">@{user.username}</span>
                    </div>
                    {#if selected.find((x) => x.id === user.id)}
                      <span class="check-icon">✓</span>
                    {:else}
                      <span class="add-icon">+</span>
                    {/if}
                  </li>
                {/each}
              </ul>
            {:else}
              <div class="empty-state">
                <span class="empty-icon">👤</span>
                <p>No users found for "{query}"</p>
                <small>Try searching with a different term</small>
              </div>
            {/if}
          {:else if query.length > 0}
            <div class="hint-state">
              <p>Type at least 2 characters to search</p>
            </div>
          {:else}
            <div class="hint-state">
              <span class="hint-icon">🔍</span>
              <p>Search for people to add</p>
              <small>Enter a name or username to get started</small>
            </div>
          {/if}
        {:else if participants.length > 0}
          <h3 class="section-title">Current Participants</h3>
          <ul class="results-list">
            {#each participants as user}
              <li
                class="user-item"
                class:selected={selected.find((x) => x.id === user.id)}
                on:click={() => toggle(user)}
                on:keydown={(e) => e.key === "Enter" && toggle(user)}
                tabindex="0"
                role="button"
                aria-pressed={!!selected.find((x) => x.id === user.id)}
              >
                <img src={user.avatar} alt={user.name} class="user-avatar" />
                <div class="user-info">
                  <span class="user-name">{user.name}</span>
                  <span class="user-username">@{user.username}</span>
                </div>
                {#if selected.find((x) => x.id === user.id)}
                  <span class="check-icon">✓</span>
                {:else}
                  <span class="remove-icon">−</span>
                {/if}
              </li>
            {/each}
          </ul>
        {:else}
          <div class="empty-state">
            <span class="empty-icon">👥</span>
            <p>No participants to remove</p>
          </div>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.7);
    backdrop-filter: blur(4px);
    z-index: 1000;
    animation: fadeIn 0.2s ease-out;
  }

  @keyframes fadeIn {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }

  .modal {
    position: fixed;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 90%;
    max-width: 480px;
    max-height: 80vh;
    background: var(--bg-secondary);
    color: var(--text-primary);
    border-radius: 1rem;
    border: 1px solid var(--border-color);
    z-index: 1001;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
    animation: slideIn 0.3s ease-out;
  }

  @keyframes slideIn {
    from {
      transform: translate(-50%, -50%) scale(0.95);
      opacity: 0;
    }
    to {
      transform: translate(-50%, -50%) scale(1);
      opacity: 1;
    }
  }

  .modal-header {
    display: flex;
    align-items: center;
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--border-color);
    flex-shrink: 0;
    background: var(--bg-secondary);
  }

  .modal-title {
    flex: 1;
    text-align: center;
    margin: 0;
    font-size: 1.2rem;
    font-weight: 700;
    color: var(--text-primary);
  }

  .close-btn {
    background: none;
    border: none;
    font-size: 1.5rem;
    cursor: pointer;
    color: var(--text-secondary);
    padding: 0.5rem;
    border-radius: 50%;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
  }

  .close-btn:hover {
    background: var(--bg-tertiary);
    color: var(--text-primary);
  }

  .confirm-btn {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.5rem 1rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 0.9rem;
    transition: all 0.2s;
  }

  .confirm-btn:hover:not(:disabled) {
    background: var(--accent-hover);
  }

  .confirm-btn:disabled {
    background: var(--text-secondary);
    opacity: 0.5;
    cursor: not-allowed;
  }

  .search-container {
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--border-color);
    flex-shrink: 0;
  }

  .search-input-wrapper {
    position: relative;
    display: flex;
    align-items: center;
    background: var(--bg-tertiary);
    border: 1px solid var(--border-color);
    border-radius: 999px;
    transition: border-color 0.2s;
  }

  .search-input-wrapper:focus-within {
    border-color: var(--accent-color);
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

  .clear-search {
    position: absolute;
    right: 0.5rem;
    background: var(--bg-primary);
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

  .clear-search:hover {
    background: var(--danger-color);
    color: white;
  }

  .results-container {
    flex: 1;
    overflow-y: auto;
    padding: 0.5rem 0;
  }

  .selected-section {
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-tertiary);
  }

  .section-title {
    font-size: 0.9rem;
    font-weight: 600;
    color: var(--text-secondary);
    margin: 0 0 0.75rem 0;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .selected-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }

  .user-chip {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    background: var(--accent-color);
    color: white;
    padding: 0.25rem 0.5rem 0.25rem 0.25rem;
    border-radius: 999px;
    font-size: 0.85rem;
  }

  .chip-avatar {
    width: 20px;
    height: 20px;
    border-radius: 50%;
    object-fit: cover;
  }

  .chip-name {
    font-weight: 500;
  }

  .remove-chip {
    background: none;
    border: none;
    color: white;
    cursor: pointer;
    font-size: 1rem;
    padding: 0.25rem;
    border-radius: 50%;
    transition: background 0.2s;
    width: 20px;
    height: 20px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .remove-chip:hover {
    background: rgba(255, 255, 255, 0.2);
  }

  .search-results {
    padding: 0 1.5rem 1rem;
  }

  .results-list {
    list-style: none;
    margin: 0;
    padding: 0;
  }

  .user-item {
    display: flex;
    align-items: center;
    padding: 0.75rem;
    cursor: pointer;
    border-radius: 0.5rem;
    transition: all 0.2s;
    position: relative;
    margin-bottom: 0.25rem;
  }

  .user-item:hover {
    background: var(--bg-tertiary);
  }

  .user-item.selected {
    background: rgba(29, 161, 242, 0.1);
    border: 1px solid var(--accent-color);
  }

  .user-item:focus {
    outline: none;
    background: var(--bg-tertiary);
    box-shadow: 0 0 0 2px var(--accent-color);
  }

  .user-avatar {
    flex-shrink: 0;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
    margin-right: 0.75rem;
    border: 1px solid var(--border-color);
  }

  .user-info {
    flex: 1;
    min-width: 0;
  }

  .user-name {
    display: block;
    font-weight: 600;
    color: var(--text-primary);
    margin-bottom: 0.25rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user-username {
    display: block;
    color: var(--text-secondary);
    font-size: 0.9rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .check-icon {
    background: var(--accent-color);
    color: white;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 0.8rem;
    font-weight: bold;
    flex-shrink: 0;
  }

  .add-icon {
    background: var(--bg-tertiary);
    color: var(--accent-color);
    width: 24px;
    height: 24px;
    border-radius: 50%;
    border: 1px solid var(--accent-color);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1rem;
    font-weight: bold;
    flex-shrink: 0;
  }

  .remove-icon {
    background: var(--bg-tertiary);
    color: var(--danger-color);
    width: 24px;
    height: 24px;
    border-radius: 50%;
    border: 1px solid var(--danger-color);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1rem;
    font-weight: bold;
    flex-shrink: 0;
  }

  .loading-state {
    text-align: center;
    padding: 2rem;
    color: var(--text-secondary);
  }

  .loading-spinner {
    width: 32px;
    height: 32px;
    border: 3px solid var(--border-color);
    border-top: 3px solid var(--accent-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin: 0 auto 1rem;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .empty-state {
    text-align: center;
    padding: 2rem;
    color: var(--text-secondary);
  }

  .empty-icon {
    font-size: 2.5rem;
    display: block;
    margin-bottom: 1rem;
    opacity: 0.7;
  }

  .empty-state p {
    margin: 0 0 0.5rem 0;
    font-size: 1rem;
    color: var(--text-primary);
  }

  .empty-state small {
    font-size: 0.85rem;
    color: var(--text-secondary);
  }

  .hint-state {
    text-align: center;
    padding: 2rem;
    color: var(--text-secondary);
  }

  .hint-icon {
    font-size: 2rem;
    display: block;
    margin-bottom: 1rem;
    opacity: 0.7;
  }

  .hint-state p {
    margin: 0 0 0.5rem 0;
    font-size: 1rem;
    color: var(--text-primary);
  }

  .hint-state small {
    font-size: 0.85rem;
    color: var(--text-secondary);
  }

  @media (max-width: 600px) {
    .modal {
      width: 95%;
      max-height: 85vh;
    }

    .modal-header {
      padding: 1rem;
    }

    .search-container {
      padding: 1rem;
    }

    .search-results {
      padding: 0 1rem 1rem;
    }

    .selected-section {
      padding: 1rem;
    }

    .user-item {
      padding: 1rem 0.5rem;
    }

    .user-avatar {
      width: 36px;
      height: 36px;
    }

    .modal-title {
      font-size: 1.1rem;
    }
  }
</style>
