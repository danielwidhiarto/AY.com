<script lang="ts">
  import { createEventDispatcher } from "svelte";
  const dispatch = createEventDispatcher();

  export let total = 0;
  export let page = 1;
  export let pageSize = 25;
  export let pageSizeOptions = [25, 30, 35];

  $: totalPages = Math.ceil(total / pageSize);
  $: startItem = (page - 1) * pageSize + 1;
  $: endItem = Math.min(page * pageSize, total);

  function changePage(newPage: number) {
    if (newPage < 1 || newPage > totalPages) return;
    dispatch("pageChange", newPage);
  }

  function changePageSize(e) {
    dispatch("pageSizeChange", +e.target.value);
  }

  function goToFirstPage() {
    changePage(1);
  }

  function goToLastPage() {
    changePage(totalPages);
  }

  // Generate page numbers for pagination
  $: visiblePages = (() => {
    const pages = [];
    const maxVisible = 5;
    let start = Math.max(1, page - Math.floor(maxVisible / 2));
    let end = Math.min(totalPages, start + maxVisible - 1);

    if (end - start + 1 < maxVisible) {
      start = Math.max(1, end - maxVisible + 1);
    }

    for (let i = start; i <= end; i++) {
      pages.push(i);
    }
    return pages;
  })();
</script>

<div class="pagination-container">
  {#if total > 0}
    <div class="pagination-info">
      <span class="item-count">
        Showing {startItem}-{endItem} of {total} items
      </span>
    </div>

    <div class="pagination-controls">
      <!-- First page button -->
      <button
        class="nav-btn first-btn"
        on:click={goToFirstPage}
        disabled={page <= 1}
        aria-label="Go to first page"
        title="First page"
      >
        <span class="btn-icon">⟨⟨</span>
      </button>

      <!-- Previous page button -->
      <button
        class="nav-btn prev-btn"
        on:click={() => changePage(page - 1)}
        disabled={page <= 1}
        aria-label="Go to previous page"
        title="Previous page"
      >
        <span class="btn-icon">⟨</span>
      </button>

      <!-- Page numbers -->
      <div class="page-numbers">
        {#each visiblePages as pageNum}
          <button
            class="page-btn"
            class:active={pageNum === page}
            on:click={() => changePage(pageNum)}
            aria-label="Go to page {pageNum}"
            aria-current={pageNum === page ? "page" : undefined}
          >
            {pageNum}
          </button>
        {/each}
      </div>

      <!-- Next page button -->
      <button
        class="nav-btn next-btn"
        on:click={() => changePage(page + 1)}
        disabled={page >= totalPages}
        aria-label="Go to next page"
        title="Next page"
      >
        <span class="btn-icon">⟩</span>
      </button>

      <!-- Last page button -->
      <button
        class="nav-btn last-btn"
        on:click={goToLastPage}
        disabled={page >= totalPages}
        aria-label="Go to last page"
        title="Last page"
      >
        <span class="btn-icon">⟩⟩</span>
      </button>
    </div>

    <div class="page-size-selector">
      <label for="page-size-select" class="page-size-label">
        Items per page:
      </label>
      <select
        id="page-size-select"
        class="page-size-select"
        on:change={changePageSize}
        bind:value={pageSize}
        aria-label="Select items per page"
      >
        {#each pageSizeOptions as opt}
          <option value={opt}>{opt}</option>
        {/each}
      </select>
    </div>
  {:else}
    <div class="no-data">
      <span class="no-data-text">No items to display</span>
    </div>
  {/if}
</div>

<style>
  .pagination-container {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 1rem 0;
    border-top: 1px solid var(--border-color);
    margin-top: 1rem;
  }

  .pagination-info {
    display: flex;
    align-items: center;
  }

  .item-count {
    font-size: 0.9rem;
    color: var(--text-secondary);
    font-weight: 500;
  }

  .pagination-controls {
    display: flex;
    align-items: center;
    gap: 0.25rem;
  }

  .nav-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    background: var(--bg-secondary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    cursor: pointer;
    transition: all 0.2s;
    font-size: 0.9rem;
  }

  .nav-btn:hover:not(:disabled) {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
    color: var(--accent-color);
  }

  .nav-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
    color: var(--text-secondary);
  }

  .btn-icon {
    font-weight: bold;
  }

  .page-numbers {
    display: flex;
    gap: 0.25rem;
    margin: 0 0.5rem;
  }

  .page-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    min-width: 36px;
    height: 36px;
    padding: 0 0.5rem;
    background: var(--bg-secondary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    cursor: pointer;
    transition: all 0.2s;
    font-size: 0.9rem;
    font-weight: 500;
  }

  .page-btn:hover {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
    color: var(--accent-color);
  }

  .page-btn.active {
    background: var(--accent-color);
    color: white;
    border-color: var(--accent-color);
    font-weight: 600;
  }

  .page-btn.active:hover {
    background: var(--accent-hover);
    border-color: var(--accent-hover);
  }

  .page-size-selector {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .page-size-label {
    font-size: 0.9rem;
    color: var(--text-secondary);
    font-weight: 500;
  }

  .page-size-select {
    padding: 0.5rem 0.75rem;
    border-radius: 0.5rem;
    background: var(--bg-secondary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    cursor: pointer;
    transition: all 0.2s;
    font-size: 0.9rem;
    min-width: 80px;
  }

  .page-size-select:hover {
    border-color: var(--accent-color);
  }

  .page-size-select:focus {
    outline: none;
    border-color: var(--accent-color);
    box-shadow: 0 0 0 2px rgba(29, 161, 242, 0.2);
  }

  .no-data {
    width: 100%;
    text-align: center;
    padding: 1rem;
  }

  .no-data-text {
    color: var(--text-secondary);
    font-style: italic;
  }

  @media (max-width: 768px) {
    .pagination-container {
      flex-direction: column;
      gap: 1rem;
      align-items: stretch;
    }

    .pagination-info {
      justify-content: center;
    }

    .pagination-controls {
      justify-content: center;
      flex-wrap: wrap;
    }

    .page-numbers {
      order: -1;
      margin: 0 0 0.5rem 0;
    }

    .page-size-selector {
      justify-content: center;
    }

    .nav-btn,
    .page-btn {
      width: 32px;
      height: 32px;
      font-size: 0.85rem;
    }
  }

  @media (max-width: 480px) {
    .pagination-container {
      padding: 0.75rem 0;
    }

    .page-numbers {
      gap: 0.125rem;
    }

    .pagination-controls {
      gap: 0.125rem;
    }

    .nav-btn,
    .page-btn {
      width: 28px;
      height: 28px;
      font-size: 0.8rem;
    }

    .page-size-label {
      display: none;
    }

    .page-size-select {
      font-size: 0.85rem;
      padding: 0.4rem 0.6rem;
    }
  }
</style>
