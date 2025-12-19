<script lang="ts">
  import { onMount } from "svelte";
  import { slide, fade } from "svelte/transition";
  import axios from "axios";
  import ThreadCard from "./ThreadCard.svelte";
  import { userSession } from "../store/userSession";

  let thread = "";
  let forYouThreads: any[] = [];
  let followingThreads: any[] = [];
  let loading = false;
  let error = "";
  let activeTab: "forYou" | "following" = "forYou";

  // Word count & limit
  let wordLimit = 280;
  $: wordCount =
    thread.trim().length === 0 ? 0 : thread.trim().split(/\s+/).length;
  $: progress = Math.min(1, wordCount / wordLimit);

  // Reactive statement untuk mendapatkan threads berdasarkan tab aktif
  $: currentThreads = activeTab === "forYou" ? forYouThreads : followingThreads;

  const user = JSON.parse(localStorage.getItem("user") || "{}");

  // Enhanced UI state
  let isPostBoxExpanded = false;
  let isDragging = false;
  let showAdvancedOptions = false;
  let isPosting = false;

  // State untuk fitur create thread
  let mediaFiles: File[] = [];
  let pollQuestion = "";
  let pollOptions: string[] = ["", ""];
  let showPoll = false;
  let replyPermission = "everyone";
  let participationPermission = "everyone";
  let categories: any[] = [];
  let selectedCategories: number[] = [];
  let communities: any[] = [];
  let selectedCommunity: number | null = null;
  let scheduledAt = "";

  onMount(async () => {
    await fetchThreads();
    // Fetch categories
    try {
      const catRes = await axios.get("http://localhost:8080/api/categories");
      categories = catRes.data.categories ?? [];
    } catch (e) {
      categories = [];
    }
    // Fetch communities
    try {
      const commRes = await axios.get(
        `http://localhost:8080/api/community/user/${user.id}`
      );
      communities = commRes.data.communities ?? [];
    } catch (e) {
      communities = [];
    }
  });

  async function fetchThreads() {
    loading = true;
    error = "";
    try {
      // Fetch For You threads (semua threads)
      const forYouRes = await axios.get(
        `http://localhost:8080/api/threads?user_id=${user.id}`
      );
      forYouThreads = forYouRes.data?.threads ?? [];

      // Fetch Following threads (dari users yang di-follow)
      try {
        const followingRes = await axios.get(
          `http://localhost:8080/api/threads/following?user_id=${user.id}`
        );
        followingThreads = followingRes.data?.threads ?? [];
      } catch (followingErr) {
        followingThreads = forYouThreads.slice(
          0,
          Math.ceil(forYouThreads.length / 2)
        );
      }
    } catch (err) {
      error = "Failed to load threads.";
      console.error(err);
    } finally {
      loading = false;
    }
  }

  function handleMediaChange(e: Event) {
    const files = (e.target as HTMLInputElement).files;
    if (files) mediaFiles = Array.from(files);
  }

  function handleDragEnter(e: DragEvent) {
    e.preventDefault();
    isDragging = true;
  }

  function handleDragLeave(e: DragEvent) {
    e.preventDefault();
    isDragging = false;
  }

  function handleDrop(e: DragEvent) {
    e.preventDefault();
    isDragging = false;
    const files = e.dataTransfer?.files;
    if (files) {
      mediaFiles = Array.from(files).filter(
        (file) =>
          file.type.startsWith("image/") || file.type.startsWith("video/")
      );
    }
  }

  function removeMediaFile(index: number) {
    mediaFiles = mediaFiles.filter((_, i) => i !== index);
  }

  function expandPostBox() {
    isPostBoxExpanded = true;
  }

  function collapsePostBox() {
    setTimeout(() => {
      if (!thread.trim() && mediaFiles.length === 0 && !showPoll) {
        isPostBoxExpanded = false;
      }
    }, 150);
  }

  function addPollOption() {
    if (pollOptions.length < 5) pollOptions = [...pollOptions, ""];
  }

  function removePollOption(idx: number) {
    if (pollOptions.length > 2)
      pollOptions = pollOptions.filter((_, i) => i !== idx);
  }

  function resetForm() {
    thread = "";
    mediaFiles = [];
    pollQuestion = "";
    pollOptions = ["", ""];
    showPoll = false;
    selectedCategories = [];
    selectedCommunity = null;
    scheduledAt = "";
    replyPermission = "everyone";
    participationPermission = "everyone";
    isPostBoxExpanded = false;
    showAdvancedOptions = false;
  }

  async function postThread() {
    const trimmed = thread.trim();
    if (!trimmed) {
      alert("Please write something.");
      return;
    }
    if (wordCount > wordLimit) {
      alert("Thread exceeds word limit.");
      return;
    }
    if (
      showPoll &&
      (!pollQuestion.trim() ||
        pollOptions.filter((opt) => opt.trim()).length < 2)
    ) {
      alert("Poll must have a question and at least 2 options.");
      return;
    }

    isPosting = true;
    try {
      const formData = new FormData();
      formData.append("user_id", user.id);
      formData.append("content", trimmed);
      formData.append("reply_permission", replyPermission);
      formData.append("is_posted", "true");
      if (selectedCommunity)
        formData.append("community_id", selectedCommunity.toString());
      if (scheduledAt) formData.append("scheduled_at", scheduledAt);
      selectedCategories.forEach((catId) =>
        formData.append("category_ids", catId.toString())
      );
      mediaFiles.forEach((file) => formData.append("media", file));
      // Poll
      if (
        showPoll &&
        pollQuestion.trim() &&
        pollOptions.filter((opt) => opt.trim()).length > 1
      ) {
        formData.append("poll_question", pollQuestion);
        pollOptions
          .filter((opt) => opt.trim())
          .forEach((opt) => formData.append("poll_options", opt));
        formData.append("participation_permission", participationPermission);
      }
      await axios.post("http://localhost:8080/api/threads", formData, {
        headers: { "Content-Type": "multipart/form-data" },
      });
      await fetchThreads();
      resetForm();
    } catch (err) {
      alert("❌ Failed to post thread");
      console.error(err);
    } finally {
      isPosting = false;
    }
  }

  function switchTab(tab: "forYou" | "following") {
    activeTab = tab;
  }
</script>

<div class="feed-container">
  <!-- Tab Navigation -->
  <div class="tab-container">
    <button
      class="tab-button"
      class:active={activeTab === "forYou"}
      on:click={() => switchTab("forYou")}
    >
      For You
    </button>
    <button
      class="tab-button"
      class:active={activeTab === "following"}
      on:click={() => switchTab("following")}
    >
      Following
    </button>
  </div>

  <!-- Enhanced Post Box -->
  <div
    class="post-box"
    class:expanded={isPostBoxExpanded}
    class:dragging={isDragging}
    on:dragenter={handleDragEnter}
    on:dragover|preventDefault
    on:dragleave={handleDragLeave}
    on:drop={handleDrop}
  >
    <!-- Main Input Area -->
    <div class="post-header">
      <img
        src={$userSession.profile_picture_url || "/default-avatar.png"}
        alt="avatar"
        class="avatar"
      />
      <div class="input-section">
        <textarea
          bind:value={thread}
          placeholder="What's happening?"
          class="post-input"
          class:focused={isPostBoxExpanded}
          rows={isPostBoxExpanded ? "4" : "2"}
          on:focus={expandPostBox}
          on:blur={collapsePostBox}
        />

        <!-- Word Counter -->
        {#if thread.length > 0 || isPostBoxExpanded}
          <div class="word-counter-container">
            <div class="word-counter">
              <svg viewBox="0 0 40 40" width="32" height="32">
                <circle
                  class="track"
                  cx="20"
                  cy="20"
                  r="16"
                  fill="none"
                  stroke="var(--border-color)"
                  stroke-width="3"
                />
                <circle
                  class="progress"
                  cx="20"
                  cy="20"
                  r="16"
                  fill="none"
                  stroke={wordCount > wordLimit
                    ? "var(--danger-color)"
                    : progress > 0.8
                      ? "var(--warning-color)"
                      : "var(--accent-color)"}
                  stroke-width="3"
                  stroke-dasharray={2 * Math.PI * 16}
                  stroke-dashoffset={(1 - progress) * 2 * Math.PI * 16}
                  stroke-linecap="round"
                  style="transition: all 0.3s ease;"
                />
              </svg>
              {#if wordCount > wordLimit * 0.8}
                <span
                  class="word-count"
                  class:over-limit={wordCount > wordLimit}
                >
                  {wordLimit - wordCount}
                </span>
              {/if}
            </div>
          </div>
        {/if}
      </div>
    </div>

    <!-- Drag & Drop Overlay -->
    {#if isDragging}
      <div class="drag-overlay" transition:fade={{ duration: 200 }}>
        <div class="drag-content">
          <span class="drag-icon">📁</span>
          <span>Drop media files here</span>
        </div>
      </div>
    {/if}

    <!-- Media Preview -->
    {#if mediaFiles.length > 0}
      <div class="media-preview" transition:slide>
        {#each mediaFiles as file, index}
          <div class="media-item">
            <img
              src={URL.createObjectURL(file)}
              alt="Preview"
              class="media-thumb"
            />
            <button
              class="remove-media"
              on:click={() => removeMediaFile(index)}
              aria-label="Remove media"
            >
              ✕
            </button>
          </div>
        {/each}
      </div>
    {/if}

    <!-- Poll Section -->
    {#if showPoll}
      <div class="poll-section" transition:slide>
        <div class="poll-header">
          <span class="poll-title">📊 Create a poll</span>
          <button class="remove-poll" on:click={() => (showPoll = false)}
            >✕</button
          >
        </div>
        <input
          type="text"
          placeholder="Ask a question..."
          bind:value={pollQuestion}
          class="poll-question"
        />
        <div class="poll-options">
          {#each pollOptions as opt, idx}
            <div class="poll-option">
              <input
                type="text"
                placeholder={`Option ${idx + 1}`}
                bind:value={pollOptions[idx]}
                class="poll-option-input"
              />
              {#if pollOptions.length > 2}
                <button
                  class="remove-option"
                  on:click={() => removePollOption(idx)}
                  aria-label="Remove option"
                >
                  ✕
                </button>
              {/if}
            </div>
          {/each}
        </div>
        {#if pollOptions.length < 5}
          <button class="add-option" on:click={addPollOption}>
            + Add option
          </button>
        {/if}
        <div class="poll-permission">
          <label class="permission-label">Who can participate:</label>
          <select
            bind:value={participationPermission}
            class="permission-select"
          >
            <option value="everyone">Everyone</option>
            <option value="following">Accounts You Follow</option>
            <option value="verified">Verified Accounts</option>
          </select>
        </div>
      </div>
    {/if}

    <!-- Advanced Options Panel -->
    {#if showAdvancedOptions}
      <div class="advanced-options" transition:slide>
        <div class="advanced-grid">
          <div class="option-group">
            <label class="option-label">Categories</label>
            <select
              multiple
              bind:value={selectedCategories}
              class="select-input"
            >
              {#each categories as cat}
                <option value={cat.id}>{cat.name}</option>
              {/each}
            </select>
          </div>

          <div class="option-group">
            <label class="option-label">Post to</label>
            <select bind:value={selectedCommunity} class="select-input">
              <option value="">Personal</option>
              {#each communities as comm}
                <option value={comm.id}>{comm.name}</option>
              {/each}
            </select>
          </div>

          <div class="option-group">
            <label class="option-label">Schedule</label>
            <input
              type="datetime-local"
              bind:value={scheduledAt}
              class="select-input"
            />
          </div>

          <div class="option-group">
            <label class="option-label">Who can reply</label>
            <select bind:value={replyPermission} class="select-input">
              <option value="everyone">Everyone</option>
              <option value="following">Accounts you follow</option>
              <option value="verified">Verified accounts</option>
            </select>
          </div>
        </div>
      </div>
    {/if}

    <!-- Action Bar -->
    <div class="action-bar">
      <div class="action-icons">
        <!-- Media Upload -->
        <label class="action-icon" title="Add photos or video">
          <span class="icon">🖼️</span>
          <input
            type="file"
            multiple
            accept="image/*,video/*,.gif"
            on:change={handleMediaChange}
            style="display:none"
          />
        </label>

        <!-- Poll -->
        <button
          class="action-icon"
          class:active={showPoll}
          on:click={() => (showPoll = !showPoll)}
          title="Create a poll"
        >
          <span class="icon">📊</span>
        </button>

        <!-- Advanced Options -->
        <button
          class="action-icon"
          class:active={showAdvancedOptions}
          on:click={() => (showAdvancedOptions = !showAdvancedOptions)}
          title="More options"
        >
          <span class="icon">⚙️</span>
        </button>
      </div>

      <button
        class="post-btn"
        on:click={postThread}
        disabled={isPosting || !thread.trim() || wordCount > wordLimit}
        class:posting={isPosting}
      >
        {#if isPosting}
          <span class="spinner"></span>
          Posting...
        {:else}
          Post
        {/if}
      </button>
    </div>
  </div>

  <!-- Content based on active tab -->
  {#if loading}
    <div class="loading-state">
      <div class="loading-spinner"></div>
      <p>Loading threads...</p>
    </div>
  {:else if error}
    <div class="error-state">
      <p>❌ {error}</p>
    </div>
  {:else}
    <div class="threads">
      {#if currentThreads.length === 0}
        <div class="empty-state">
          {#if activeTab === "forYou"}
            <div class="empty-icon">💭</div>
            <p>No threads yet. Be the first to post!</p>
          {:else}
            <div class="empty-icon">👥</div>
            <p>No threads from people you follow. Try following some users!</p>
          {/if}
        </div>
      {:else}
        {#each currentThreads as t}
          <ThreadCard
            user_id={t.user_id}
            content={t.content}
            created_at={t.created_at}
          />
        {/each}
      {/if}
    </div>
  {/if}
</div>

<style>
  *,
  *::before,
  *::after {
    box-sizing: border-box;
  }

  :root {
    --bg-primary: #111;
    --bg-secondary: #1da1f2;
    --text-primary: #fff;
    --text-secondary: #666;
    --border-color: #333;
    --accent-color: #1da1f2;
    --danger-color: #e74c3c;
    --warning-color: #f39c12;
    --bg-tertiary: rgba(255, 255, 255, 0.02);
    --danger-hover: #c0392b;
  }

  .feed-container {
    width: 100%;
    max-width: 600px;
    margin: 0 auto;
    padding: 1.5rem 1rem;
    background: var(--bg-primary);
    color: var(--text-primary);
    border-left: 1px solid var(--border-color);
    border-right: 1px solid var(--border-color);
  }

  .tab-container {
    display: flex;
    border-bottom: 1px solid var(--border-color);
    margin-bottom: 1rem;
    position: sticky;
    top: 0;
    background: var(--bg-primary);
    z-index: 10;
    backdrop-filter: blur(10px);
  }

  .tab-button {
    flex: 1;
    background: transparent;
    border: none;
    color: var(--text-secondary);
    padding: 1rem;
    font-size: 1rem;
    font-weight: 600;
    cursor: pointer;
    position: relative;
    transition: all 0.2s ease;
  }

  .tab-button:hover {
    color: var(--text-primary);
    background: var(--bg-secondary);
  }

  .tab-button.active {
    color: var(--text-primary);
  }

  .tab-button.active::after {
    content: "";
    position: absolute;
    bottom: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 60px;
    height: 4px;
    background: var(--accent-color);
    border-radius: 2px;
  }

  .post-box {
    width: 100%;
    background: var(--bg-secondary);
    padding: 1.5rem;
    border-radius: 1rem;
    margin-bottom: 2rem;
    border: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
    gap: 1rem;
    position: relative;
    transition: all 0.3s ease;
  }

  .post-box.expanded {
    border-color: var(--accent-color);
    box-shadow: 0 0 0 1px rgba(29, 161, 242, 0.2);
  }

  .post-box.dragging {
    border-color: var(--accent-color);
    background: rgba(29, 161, 242, 0.05);
  }

  .post-header {
    display: flex;
    gap: 1rem;
    align-items: flex-start;
  }

  .input-section {
    flex: 1;
    position: relative;
  }

  .avatar {
    flex-shrink: 0;
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid var(--border-color);
  }

  .post-input {
    background: transparent;
    border: none;
    resize: none;
    color: var(--text-primary);
    font-size: 1.1rem;
    padding: 0;
    outline: none;
    width: 100%;
    line-height: 1.5;
    font-family: inherit;
    transition: all 0.2s ease;
  }

  .post-input::placeholder {
    color: var(--text-secondary);
    font-size: 1.1rem;
  }

  .post-input.focused {
    font-size: 1rem;
  }

  .word-counter-container {
    position: absolute;
    top: 0;
    right: 0;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .word-counter {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .word-count {
    position: absolute;
    font-size: 11px;
    font-weight: 600;
    color: var(--text-secondary);
  }

  .word-count.over-limit {
    color: var(--danger-color);
  }

  .drag-overlay {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(29, 161, 242, 0.1);
    border: 2px dashed var(--accent-color);
    border-radius: 1rem;
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 10;
  }

  .drag-content {
    text-align: center;
    color: var(--accent-color);
  }

  .drag-icon {
    font-size: 2rem;
    display: block;
    margin-bottom: 0.5rem;
  }

  .media-preview {
    display: flex;
    gap: 0.5rem;
    flex-wrap: wrap;
    padding: 0.5rem;
    background: var(--bg-tertiary);
    border-radius: 0.5rem;
  }

  .media-item {
    position: relative;
    width: 80px;
    height: 80px;
  }

  .media-thumb {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 0.5rem;
    border: 1px solid var(--border-color);
  }

  .remove-media {
    position: absolute;
    top: -5px;
    right: -5px;
    width: 20px;
    height: 20px;
    background: var(--danger-color);
    color: white;
    border: none;
    border-radius: 50%;
    font-size: 12px;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background 0.2s;
  }

  .remove-media:hover {
    background: var(--danger-hover);
  }

  .poll-section {
    background: var(--bg-tertiary);
    padding: 1rem;
    border-radius: 0.75rem;
    border: 1px solid var(--border-color);
  }

  .poll-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1rem;
  }

  .poll-title {
    font-weight: 600;
    color: var(--accent-color);
  }

  .remove-poll {
    background: transparent;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    font-size: 1.2rem;
    padding: 0.25rem;
    border-radius: 0.25rem;
    transition: all 0.2s;
  }

  .remove-poll:hover {
    background: var(--bg-primary);
    color: var(--text-primary);
  }

  .poll-question {
    width: 100%;
    background: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    padding: 0.75rem;
    color: var(--text-primary);
    margin-bottom: 1rem;
    font-size: 1rem;
    transition: border-color 0.2s;
  }

  .poll-question:focus {
    outline: none;
    border-color: var(--accent-color);
  }

  .poll-question::placeholder {
    color: var(--text-secondary);
  }

  .poll-options {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    margin-bottom: 1rem;
  }

  .poll-option {
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }

  .poll-option-input {
    flex: 1;
    background: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    padding: 0.5rem;
    color: var(--text-primary);
    transition: border-color 0.2s;
  }

  .poll-option-input:focus {
    outline: none;
    border-color: var(--accent-color);
  }

  .poll-option-input::placeholder {
    color: var(--text-secondary);
  }

  .remove-option {
    background: transparent;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 0.25rem;
    border-radius: 0.25rem;
    transition: all 0.2s;
  }

  .remove-option:hover {
    background: var(--bg-primary);
    color: var(--text-primary);
  }

  .add-option {
    background: transparent;
    border: 1px solid var(--border-color);
    color: var(--accent-color);
    padding: 0.5rem;
    border-radius: 0.5rem;
    cursor: pointer;
    transition: all 0.2s ease;
  }

  .add-option:hover {
    background: rgba(29, 161, 242, 0.1);
    border-color: var(--accent-color);
  }

  .poll-permission {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .permission-label {
    font-size: 0.9rem;
    color: var(--text-secondary);
  }

  .permission-select {
    background: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 0.25rem;
    padding: 0.25rem;
    color: var(--text-primary);
    font-size: 0.9rem;
  }

  .advanced-options {
    background: var(--bg-tertiary);
    padding: 1rem;
    border-radius: 0.75rem;
    border: 1px solid var(--border-color);
  }

  .advanced-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 1rem;
  }

  .option-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .option-label {
    font-size: 0.9rem;
    color: var(--text-secondary);
    font-weight: 600;
  }

  .select-input {
    background: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    padding: 0.5rem;
    color: var(--text-primary);
    font-size: 0.9rem;
    transition: border-color 0.2s;
  }

  .select-input:focus {
    outline: none;
    border-color: var(--accent-color);
  }

  .action-bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding-top: 0.5rem;
    border-top: 1px solid var(--border-color);
  }

  .action-icons {
    display: flex;
    gap: 0.5rem;
  }

  .action-icon {
    background: transparent;
    border: none;
    padding: 0.5rem;
    border-radius: 0.5rem;
    cursor: pointer;
    transition: all 0.2s ease;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .action-icon:hover {
    background: var(--bg-tertiary);
  }

  .action-icon.active {
    background: rgba(29, 161, 242, 0.2);
    color: var(--accent-color);
  }

  .icon {
    font-size: 1.2rem;
    color: var(--accent-color);
  }

  .post-btn {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 0.95rem;
    transition: all 0.2s ease;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .post-btn:hover:not(:disabled) {
    background: var(--accent-hover);
    transform: translateY(-1px);
  }

  .post-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
    transform: none;
    background: var(--text-secondary);
  }

  .post-btn.posting {
    pointer-events: none;
  }

  .spinner {
    width: 16px;
    height: 16px;
    border: 2px solid transparent;
    border-top: 2px solid currentColor;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .threads {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    width: 100%;
  }

  .empty-state {
    text-align: center;
    padding: 4rem 2rem;
    color: var(--text-secondary);
    background: var(--bg-secondary);
    border-radius: 1rem;
    border: 1px solid var(--border-color);
  }

  .empty-icon {
    font-size: 3rem;
    margin-bottom: 1rem;
    opacity: 0.7;
  }

  .empty-state p {
    font-size: 1.1rem;
    margin: 0;
  }

  .loading-state {
    text-align: center;
    padding: 2rem;
    color: var(--text-secondary);
    background: var(--bg-secondary);
    border-radius: 1rem;
    border: 1px solid var(--border-color);
  }

  .loading-spinner {
    width: 40px;
    height: 40px;
    border: 3px solid var(--border-color);
    border-top: 3px solid var(--accent-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin: 0 auto 1rem;
  }

  .error-state {
    text-align: center;
    padding: 2rem;
    color: var(--danger-color);
    background: var(--bg-secondary);
    border-radius: 1rem;
    border: 1px solid var(--danger-color);
  }

  @media (max-width: 600px) {
    .feed-container {
      padding: 1rem;
    }

    .post-box {
      margin-bottom: 1.5rem;
      padding: 1rem;
    }

    .post-header {
      gap: 0.75rem;
    }

    .avatar {
      width: 40px;
      height: 40px;
    }

    .advanced-grid {
      grid-template-columns: 1fr;
    }

    .action-bar {
      flex-direction: column;
      gap: 1rem;
      align-items: stretch;
    }

    .post-btn {
      width: 100%;
      justify-content: center;
    }

    .tab-button {
      font-size: 0.9rem;
      padding: 0.75rem;
    }
  }
</style>
