<script lang="ts">
  import { createEventDispatcher } from "svelte";

  export let show = false;
  export let chatId = "";

  const dispatch = createEventDispatcher();

  let searchQuery = "";
  let searchResults = [];
  let isLoading = false;
  let currentPage = 1;
  let totalPages = 0;
  let totalCount = 0;

  type SearchResult = {
    id: string;
    chat_id: string;
    sender_id: number;
    content: string;
    type: string;
    media: { url: string; type: string }[];
    sent_at: string;
  };

  async function searchMessages() {
    if (!searchQuery.trim() || !chatId) return;

    isLoading = true;
    try {
      const res = await fetch(
        `http://localhost:8080/api/chat/search?chat_id=${chatId}&q=${encodeURIComponent(searchQuery)}&page=${currentPage}&limit=10`
      );

      if (!res.ok) {
        throw new Error(`HTTP ${res.status}`);
      }

      const data = await res.json();
      searchResults = data.messages || [];
      totalPages = data.total_pages || 0;
      totalCount = data.total_count || 0;
    } catch (err) {
      console.error("❌ Search failed:", err);
      searchResults = [];
    } finally {
      isLoading = false;
    }
  }

  function handleSearch() {
    currentPage = 1;
    searchMessages();
  }

  function nextPage() {
    if (currentPage < totalPages) {
      currentPage++;
      searchMessages();
    }
  }

  function prevPage() {
    if (currentPage > 1) {
      currentPage--;
      searchMessages();
    }
  }

  function closeModal() {
    show = false;
    searchQuery = "";
    searchResults = [];
    currentPage = 1;
  }

  function selectMessage(message: SearchResult) {
    dispatch("messageSelected", message);
    closeModal();
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Escape") {
      closeModal();
    }
  }

  function formatDate(dateString: string) {
    const date = new Date(dateString);
    return (
      date.toLocaleDateString() +
      " " +
      date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
    );
  }

  function highlightText(text: string, query: string) {
    if (!query.trim()) return text;
    const regex = new RegExp(`(${query})`, "gi");
    return text.replace(regex, "<mark>$1</mark>");
  }
</script>

<svelte:window on:keydown={handleKeydown} />

{#if show}
  <div class="modal-overlay" on:click={closeModal}>
    <div class="modal" on:click|stopPropagation>
      <div class="modal-header">
        <div class="header-content">
          <span class="search-icon">🔍</span>
          <h3>Search Messages</h3>
        </div>
        <button
          class="close-btn"
          on:click={closeModal}
          aria-label="Close search modal"
        >
          ×
        </button>
      </div>

      <div class="search-container">
        <div class="search-box">
          <span class="input-icon">🔍</span>
          <input
            bind:value={searchQuery}
            placeholder="Search messages in this chat..."
            on:keydown={(e) => e.key === "Enter" && handleSearch()}
            class="search-input"
            autofocus
          />
          {#if searchQuery}
            <button
              class="clear-btn"
              on:click={() => {
                searchQuery = "";
                searchResults = [];
              }}
              aria-label="Clear search"
            >
              ×
            </button>
          {/if}
        </div>
        <button
          class="search-btn"
          on:click={handleSearch}
          disabled={isLoading || !searchQuery.trim()}
        >
          {#if isLoading}
            <span class="loading-spinner"></span>
            Searching...
          {:else}
            Search
          {/if}
        </button>
      </div>

      <div class="search-results">
        {#if isLoading}
          <div class="loading-state">
            <div class="loading-spinner large"></div>
            <p>Searching through messages...</p>
          </div>
        {:else if searchResults.length > 0}
          <div class="results-header">
            <div class="results-info">
              <span class="results-count">{totalCount}</span>
              {totalCount === 1 ? "result" : "results"} found
            </div>
            {#if totalPages > 1}
              <div class="page-info">
                Page {currentPage} of {totalPages}
              </div>
            {/if}
          </div>

          <div class="results-list">
            {#each searchResults as message, index}
              <div
                class="result-item"
                on:click={() => selectMessage(message)}
                on:keydown={(e) => e.key === "Enter" && selectMessage(message)}
                tabindex="0"
                role="button"
                aria-label="Go to message"
              >
                <div class="message-preview">
                  <div class="message-content">
                    {@html highlightText(message.content, searchQuery)}
                  </div>
                  {#if message.media && message.media.length > 0}
                    <div class="media-indicator">
                      <span class="media-icon">📎</span>
                      <span class="media-count">
                        {message.media.length} media file{message.media.length >
                        1
                          ? "s"
                          : ""}
                      </span>
                    </div>
                  {/if}
                </div>
                <div class="message-meta">
                  <span class="message-date">
                    {formatDate(message.sent_at)}
                  </span>
                  <span class="go-icon">→</span>
                </div>
              </div>
            {/each}
          </div>

          {#if totalPages > 1}
            <div class="pagination">
              <button
                class="pagination-btn"
                on:click={prevPage}
                disabled={currentPage === 1}
                aria-label="Previous page"
              >
                ← Previous
              </button>

              <div class="pagination-info">
                <span class="current-page">{currentPage}</span>
                <span class="page-separator">of</span>
                <span class="total-pages">{totalPages}</span>
              </div>

              <button
                class="pagination-btn"
                on:click={nextPage}
                disabled={currentPage === totalPages}
                aria-label="Next page"
              >
                Next →
              </button>
            </div>
          {/if}
        {:else if searchQuery.trim()}
          <div class="empty-state">
            <div class="empty-icon">🔍</div>
            <h4>No messages found</h4>
            <p>No messages found for "<strong>{searchQuery}</strong>"</p>
            <small>Try different keywords or check your spelling</small>
          </div>
        {:else}
          <div class="initial-state">
            <div class="initial-icon">💬</div>
            <h4>Search Messages</h4>
            <p>Enter keywords to search through your message history</p>
            <small
              >Search is case-insensitive and supports partial matches</small
            >
          </div>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .modal-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.8);
    backdrop-filter: blur(4px);
    display: flex;
    justify-content: center;
    align-items: center;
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
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 1rem;
    width: 90%;
    max-width: 600px;
    max-height: 80vh;
    display: flex;
    flex-direction: column;
    color: var(--text-primary);
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
    animation: slideIn 0.3s ease-out;
    overflow: hidden;
  }

  @keyframes slideIn {
    from {
      transform: translateY(-20px) scale(0.95);
      opacity: 0;
    }
    to {
      transform: translateY(0) scale(1);
      opacity: 1;
    }
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.5rem;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-secondary);
  }

  .header-content {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }

  .search-icon {
    font-size: 1.25rem;
  }

  .modal-header h3 {
    margin: 0;
    font-size: 1.25rem;
    font-weight: 700;
    color: var(--text-primary);
  }

  .close-btn {
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 1.5rem;
    cursor: pointer;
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

  .search-container {
    display: flex;
    gap: 0.75rem;
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-secondary);
  }

  .search-box {
    flex: 1;
    position: relative;
    display: flex;
    align-items: center;
    background: var(--bg-tertiary);
    border: 1px solid var(--border-color);
    border-radius: 999px;
    transition: border-color 0.2s;
  }

  .search-box:focus-within {
    border-color: var(--accent-color);
  }

  .input-icon {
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

  .clear-btn:hover {
    background: var(--danger-color);
    color: white;
  }

  .search-btn {
    padding: 0.75rem 1.5rem;
    background: var(--accent-color);
    color: white;
    border: none;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    white-space: nowrap;
  }

  .search-btn:hover:not(:disabled) {
    background: var(--accent-hover);
  }

  .search-btn:disabled {
    background: var(--text-secondary);
    opacity: 0.5;
    cursor: not-allowed;
  }

  .loading-spinner {
    width: 16px;
    height: 16px;
    border: 2px solid transparent;
    border-top: 2px solid currentColor;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  .loading-spinner.large {
    width: 32px;
    height: 32px;
    border-width: 3px;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .search-results {
    flex: 1;
    overflow-y: auto;
    background: var(--bg-primary);
  }

  .loading-state {
    text-align: center;
    padding: 3rem 2rem;
    color: var(--text-secondary);
  }

  .loading-state p {
    margin: 1rem 0 0 0;
    font-size: 1rem;
  }

  .results-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-secondary);
  }

  .results-info {
    font-size: 0.9rem;
    color: var(--text-secondary);
  }

  .results-count {
    font-weight: 600;
    color: var(--accent-color);
  }

  .page-info {
    font-size: 0.85rem;
    color: var(--text-secondary);
  }

  .results-list {
    display: flex;
    flex-direction: column;
  }

  .result-item {
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--border-color);
    cursor: pointer;
    transition: all 0.2s;
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
  }

  .result-item:hover {
    background: var(--bg-secondary);
  }

  .result-item:focus {
    outline: none;
    background: var(--bg-secondary);
    box-shadow: inset 3px 0 0 var(--accent-color);
  }

  .result-item:last-child {
    border-bottom: none;
  }

  .message-preview {
    flex: 1;
    min-width: 0;
  }

  .message-content {
    color: var(--text-primary);
    line-height: 1.5;
    margin-bottom: 0.5rem;
    word-break: break-word;
  }

  .message-content :global(mark) {
    background: var(--accent-color);
    color: white;
    padding: 0.125rem 0.25rem;
    border-radius: 0.25rem;
    font-weight: 600;
  }

  .media-indicator {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-top: 0.5rem;
    padding: 0.25rem 0.5rem;
    background: var(--bg-tertiary);
    border-radius: 0.5rem;
    width: fit-content;
  }

  .media-icon {
    font-size: 0.9rem;
  }

  .media-count {
    font-size: 0.8rem;
    color: var(--text-secondary);
  }

  .message-meta {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 0.5rem;
    flex-shrink: 0;
  }

  .message-date {
    font-size: 0.8rem;
    color: var(--text-secondary);
    white-space: nowrap;
  }

  .go-icon {
    color: var(--accent-color);
    font-size: 1.2rem;
    opacity: 0.7;
    transition: opacity 0.2s;
  }

  .result-item:hover .go-icon {
    opacity: 1;
  }

  .pagination {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.5rem;
    border-top: 1px solid var(--border-color);
    background: var(--bg-secondary);
  }

  .pagination-btn {
    padding: 0.5rem 1rem;
    background: var(--accent-color);
    color: white;
    border: none;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
  }

  .pagination-btn:hover:not(:disabled) {
    background: var(--accent-hover);
  }

  .pagination-btn:disabled {
    background: var(--text-secondary);
    opacity: 0.5;
    cursor: not-allowed;
  }

  .pagination-info {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.9rem;
    color: var(--text-secondary);
  }

  .current-page {
    font-weight: 600;
    color: var(--accent-color);
  }

  .empty-state,
  .initial-state {
    text-align: center;
    padding: 3rem 2rem;
    color: var(--text-secondary);
  }

  .empty-icon,
  .initial-icon {
    font-size: 3rem;
    margin-bottom: 1rem;
    opacity: 0.7;
  }

  .empty-state h4,
  .initial-state h4 {
    margin: 0 0 0.5rem 0;
    color: var(--text-primary);
    font-size: 1.25rem;
  }

  .empty-state p,
  .initial-state p {
    margin: 0 0 0.5rem 0;
    font-size: 1rem;
    color: var(--text-primary);
  }

  .empty-state small,
  .initial-state small {
    font-size: 0.85rem;
    color: var(--text-secondary);
  }

  .empty-state strong {
    color: var(--accent-color);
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
      flex-direction: column;
      padding: 1rem;
    }

    .search-btn {
      width: 100%;
      justify-content: center;
    }

    .results-header {
      padding: 0.75rem 1rem;
      flex-direction: column;
      gap: 0.5rem;
      align-items: flex-start;
    }

    .result-item {
      padding: 1rem;
      flex-direction: column;
      align-items: stretch;
      gap: 0.75rem;
    }

    .message-meta {
      flex-direction: row;
      justify-content: space-between;
      align-items: center;
    }

    .pagination {
      padding: 1rem;
    }

    .pagination-btn {
      padding: 0.75rem 1rem;
      font-size: 0.9rem;
    }
  }
</style>
