<script lang="ts">
  import { onMount } from "svelte";
  import { userSession } from "../store/userSession";
  import { currentPage, currentViewedCommunityId } from "../store/currentPage";
  import { get } from "svelte/store";
  const API_URL = "http://localhost:8080";

  // Ambil ID dari store, bukan params
  let communityId: number | null = get(currentViewedCommunityId);

  // Biar reactive kalau store berubah
  $: communityId = $currentViewedCommunityId;
  $: user = $userSession || {};
  $: isLoggedIn = !!user.id;

  // Data komunitas
  let detail: any = {};
  let members: any[] = [];
  let moderators: any[] = [];
  let joinRequested = false;
  let isMember = false;
  let isModerator = false;
  let isOwner = false;
  let error = "";
  let isLoading = false;

  $: allMembers = [...members, ...moderators];

  $: owner = allMembers.find(
    (u) => u.role === "owner" || u.role === "creator"
  ) || { name: "Unknown" };

  $: realModerators = allMembers.filter((u) => u.role === "moderator");

  // UI state
  let tab: "top" | "latest" | "media" | "about" | "manage" = "top";
  let showMemberModal = false;
  let memberTab: "members" | "moderators" = "members";
  let memberSearch = "";
  let memberPage = 1;
  let memberPageSize = 25;

  $: if (tab === "manage" && (isModerator || isOwner) && communityId) {
    fetchJoinRequests();
  }

  // List untuk modal
  $: filteredMembers = members.filter(
    (u) =>
      u.name?.toLowerCase().includes(memberSearch.toLowerCase()) ||
      u.username?.toLowerCase().includes(memberSearch.toLowerCase())
  );
  $: filteredModerators = moderators.filter(
    (u) =>
      u.name?.toLowerCase().includes(memberSearch.toLowerCase()) ||
      u.username?.toLowerCase().includes(memberSearch.toLowerCase())
  );
  $: pagedMembers = filteredMembers.slice(
    (memberPage - 1) * memberPageSize,
    memberPage * memberPageSize
  );
  $: pagedModerators = filteredModerators.slice(
    (memberPage - 1) * memberPageSize,
    memberPage * memberPageSize
  );

  function debug(...args: any[]) {
    if (true) console.log("[CommunityDetail]", ...args);
  }

  // Fetch data ketika communityId dan user valid
  $: if (isLoggedIn && communityId) {
    fetchAll();
  }

  let joinRequests: any[] = [];

  async function fetchJoinRequests() {
    if (!communityId) return;
    try {
      const res = await fetch(
        `${API_URL}/api/community/${communityId}/requests`
      );
      const data = await res.json();
      joinRequests = data.requests || [];
    } catch (e) {
      joinRequests = [];
    }
  }

  async function handleAcceptJoin(uid: number) {
    await fetch(
      `${API_URL}/api/community/${communityId}/requests/${uid}/accept`,
      { method: "POST" }
    );
    await fetchJoinRequests();
    await fetchAll(); // Refresh anggota
  }

  async function handleRejectJoin(uid: number) {
    await fetch(
      `${API_URL}/api/community/${communityId}/requests/${uid}/reject`,
      { method: "POST" }
    );
    await fetchJoinRequests();
    await fetchAll(); // Refresh anggota
  }

  async function fetchAll() {
    if (!communityId) return;
    isLoading = true;
    try {
      // Fetch detail komunitas
      debug("Fetch detail", communityId);
      const res = await fetch(`${API_URL}/api/community/${communityId}`);
      const json = await res.json();
      debug("DATA FROM API", json);
      detail = json.community || {};

      // Fetch members & moderators (hanya id saja dari backend community)
      const res2 = await fetch(
        `${API_URL}/api/community/${communityId}/members`
      );
      const data = await res2.json();
      const rawMembers = data.members || [];
      const rawModerators = data.moderators || [];

      // Gabungkan user_id yang unik dari member & moderator
      const allIds = [
        ...new Set([
          ...rawMembers.map((u) => u.user_id),
          ...rawModerators.map((u) => u.user_id),
        ]),
      ];
      // Ambil detail user untuk semua ID sekaligus (API batch)
      let userDetails = [];
      if (allIds.length > 0) {
        const resp = await fetch(`${API_URL}/api/users/batch`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ user_ids: allIds }),
        });
        userDetails = await resp.json();
        console.log("[DEBUG userDetails]", userDetails); // ← CEK INI DI CONSOLE!
      }
      // Buat map user_id → detail user
      const userMap = {};
      for (const u of userDetails) {
        userMap[u.id] = u;
      }

      const ownerList = [...rawMembers, ...rawModerators].filter(
        (m) => m.role === "owner" || m.role === "creator"
      );
      const owner =
        ownerList.length > 0
          ? { ...ownerList[0], ...userMap[ownerList[0].user_id] }
          : null;

      members = rawMembers
        .filter((m) => m.role === "member") // HANYA ambil yang role-nya 'member'
        .map((m) => ({ ...m, ...userMap[m.user_id] }))
        .filter((m) => m.username);

      moderators = [...rawMembers, ...rawModerators]
        .filter((m) => m.role === "moderator")
        .map((m) => ({ ...m, ...userMap[m.user_id] }))
        .filter((m) => m.username);

      if (owner) {
        moderators = [owner, ...moderators];
      }

      // Status keanggotaan
      isOwner = user.id === detail.creator_id;
      isMember = [...members, ...moderators].some((u) => u.user_id === user.id);
      isModerator = moderators.some((u) => u.user_id === user.id);

      // Cek join requested (pending)
      const pendingRes = await fetch(
        `${API_URL}/api/community/user/${user.id}/pending`
      );
      const pendingList = (await pendingRes.json()).communities || [];
      joinRequested = pendingList.some((c) => c.id == communityId);
      error = "";
    } catch (e: any) {
      error = e.message || "Gagal load data komunitas.";
      debug("ERROR:", error);
    }
    isLoading = false;
  }

  // --- Request Join ---
  async function requestToJoin() {
    if (!communityId || !user.id) return;
    try {
      await fetch(`${API_URL}/api/community/${communityId}/join`, {
        method: "POST",
        body: JSON.stringify({ user_id: user.id }),
        headers: { "Content-Type": "application/json" },
      });
      joinRequested = true;
    } catch {
      alert("Failed to send join request");
    }
  }

  // --- Promote/Demote Handler ---
  async function promoteToMod(uid: number) {
    if (!communityId) return;
    await fetch(`${API_URL}/api/community/${communityId}/promote/${uid}`, {
      method: "POST",
    });
    const moved = members.find((u) => u.user_id === uid);
    if (moved) {
      moderators = [...moderators, moved];
      members = members.filter((u) => u.user_id !== uid);
    }
  }
  async function demoteMod(uid: number) {
    if (!communityId) return;
    await fetch(`${API_URL}/api/community/${communityId}/demote/${uid}`, {
      method: "POST",
    });
    const moved = moderators.find((u) => u.user_id === uid);
    if (moved) {
      members = [...members, moved];
      moderators = moderators.filter((u) => u.user_id !== uid);
    }
  }

  // --- Navigate to User Profile ---
  function viewProfile(username: string) {
    currentPage.set("profile");
    window.location.hash = `/profile/${username}`;
  }
</script>

{#if !communityId}
  <div class="error">Community ID not found!</div>
{:else if !isLoggedIn}
  <div class="error">You must be logged in to view this page.</div>
{:else}
  <div class="community-header">
    <img class="banner" src={detail.banner_url} alt="Community Banner" />
    <div class="meta">
      <img class="logo" src={detail.logo_url} alt="Community Logo" />
      <div>
        <h2>{detail.name}</h2>
        <div class="categories">{detail.categories?.join(", ")}</div>
        <div class="desc">{detail.description}</div>
      </div>
      <div class="actions">
        <span class="member-count" on:click={() => (showMemberModal = true)}>
          {members.length + moderators.length} members
        </span>
        {#if !isMember && !joinRequested}
          <button class="join-btn" on:click={requestToJoin}
            >Request to Join</button
          >
        {:else if joinRequested}
          <span class="pending">Pending...</span>
        {/if}
      </div>
    </div>
  </div>

  <!-- Tab navigation -->
  <div class="tab-bar">
    <button on:click={() => (tab = "top")} class:selected={tab === "top"}
      >Top</button
    >
    <button on:click={() => (tab = "latest")} class:selected={tab === "latest"}
      >Latest</button
    >
    <button on:click={() => (tab = "media")} class:selected={tab === "media"}
      >Media</button
    >
    <button on:click={() => (tab = "about")} class:selected={tab === "about"}
      >About</button
    >
    {#if isModerator || isOwner}
      <button
        on:click={() => (tab = "manage")}
        class:selected={tab === "manage"}>Manage Members</button
      >
    {/if}
  </div>

  <div class="tab-content">
    {#if isLoading}
      <div class="placeholder">Loading...</div>
    {/if}
    {#if error}
      <div class="error">{error}</div>
    {/if}
    {#if tab === "top"}
      <div class="top-members">
        <h3>Top Members</h3>
        {#if allMembers.length > 0}
          <ol>
            {#each allMembers
              .sort((a, b) => (b.follower_count || 0) - (a.follower_count || 0))
              .slice(0, 3) as u, i}
              <li class="top-member-row">
                <span class="rank">{i + 1}</span>
                <img src={u.avatar || u.profile_picture_url} alt="Profile" />
                <span
                  class="top-member-name"
                  on:click={() => viewProfile(u.username)}
                >
                  {u.name} <span class="user-username">@{u.username}</span>
                  {#if u.role === "owner" || u.role === "creator"}
                    <span class="owner-badge">Owner</span>
                  {/if}
                  {#if u.user_id === user.id}
                    <span class="badge">(You)</span>
                  {/if}
                </span>
                <span class="followers">{u.follower_count || 0} followers</span>
              </li>
            {/each}
          </ol>
        {:else}
          <div class="info-empty">No members yet.</div>
        {/if}
      </div>
    {:else if tab === "latest"}
      <div class="info-empty">
        Coming soon: Latest threads in this community!
      </div>
    {:else if tab === "media"}
      <div class="info-empty">Coming soon: Community media gallery!</div>
    {:else if tab === "about"}
      <div class="about-section">
        <p><b>Creator:</b> {owner.name}</p>
        <p><b>Created at:</b> {detail.created_at}</p>
        <p><b>Rules:</b> {detail.rules}</p>
        <div>
          <b>Moderators:</b>
          {#if realModerators.length > 0}
            {realModerators.map((u) => u.name).join(", ")}
          {:else}
            <i>No moderators yet</i>
          {/if}
        </div>
      </div>
    {:else if tab === "manage"}
      {#if isModerator || isOwner}
        <h3>Join Requests</h3>
        {#if joinRequests.length === 0}
          <div class="empty">No join requests at this time.</div>
        {:else}
          <ul class="join-requests-list">
            {#each joinRequests as req}
              <li class="join-request-row">
                <span>
                  {req.name}
                  <span class="user-username">@{req.username}</span>
                </span>
                <button
                  class="accept-btn"
                  on:click={() => handleAcceptJoin(req.user_id)}>Accept</button
                >
                <button
                  class="reject-btn"
                  on:click={() => handleRejectJoin(req.user_id)}>Reject</button
                >
              </li>
            {/each}
          </ul>
        {/if}
      {:else}
        <div class="empty">You are not allowed to manage members.</div>
      {/if}
    {/if}
  </div>

  <!-- Member Modal (with tabs) -->
  {#if showMemberModal}
    <div class="modal-bg" on:click={() => (showMemberModal = false)}></div>
    <div class="modal">
      <div class="modal-tabs">
        <button
          on:click={() => (memberTab = "members")}
          class:selected={memberTab === "members"}>Members</button
        >
        <button
          on:click={() => (memberTab = "moderators")}
          class:selected={memberTab === "moderators"}>Moderators</button
        >
      </div>
      <div class="modal-content">
        <input
          placeholder="Search member..."
          bind:value={memberSearch}
          class="modal-search"
        />
        {#each memberTab === "members" ? pagedMembers : pagedModerators as u}
          <div class="user-row">
            <img src={u.avatar || u.profile_picture_url} alt="Profile" />
            <span class="user-name" on:click={() => viewProfile(u.username)}>
              {u.name} <span class="user-username">@{u.username}</span>
              {#if u.role === "owner" || u.role === "creator"}
                <span class="owner-badge">Owner</span>
              {/if}
              {#if u.user_id === user.id}
                <span class="badge">(You)</span>
              {/if}
            </span>

            {#if isOwner && memberTab === "members"}
              <button class="action" on:click={() => promoteToMod(u.user_id)}
                >Promote</button
              >
            {/if}
            {#if isOwner && memberTab === "moderators" && u.user_id !== detail.creator_id}
              <button class="action" on:click={() => demoteMod(u.user_id)}
                >Demote</button
              >
            {/if}
          </div>
        {/each}
        <div class="modal-pagination">
          <button
            on:click={() => (memberPage = Math.max(1, memberPage - 1))}
            disabled={memberPage === 1}>Prev</button
          >
          <span>Page {memberPage}</span>
          <button on:click={() => (memberPage = memberPage + 1)}>Next</button>
          <select bind:value={memberPageSize}>
            <option value="25">25</option>
            <option value="30">30</option>
            <option value="35">35</option>
          </select>
        </div>
      </div>
    </div>
  {/if}
{/if}

<style>
  :root {
    --bg-primary: #121212;
    --bg-secondary: #18191a;
    --bg-tertiary: #23272f;
    --text-primary: #e0e0e0;
    --text-secondary: #b0b0b0;
    --accent-color: #00b894;
    --accent-hover: #019172;
    --success-color: #00b894;
    --success-hover: #019172;
    --warning-color: #ff9800;
    --danger-color: #ff3b30;
    --border-color: #2d3436;
  }

  .community-header {
    background: var(--bg-secondary);
    border-radius: 15px;
    box-shadow: 0 2px 16px rgba(0, 0, 0, 0.1);
    padding: 0;
    margin: 2rem auto 1rem;
    max-width: 900px;
    overflow: hidden;
    border: 1px solid var(--border-color);
  }

  .community-header .banner {
    width: 100%;
    height: 170px;
    object-fit: cover;
    display: block;
    background: var(--bg-tertiary);
  }

  .community-header .meta {
    display: flex;
    gap: 2rem;
    align-items: center;
    padding: 1.2rem 2.2rem 1.2rem 1.2rem;
  }

  .community-header .logo {
    width: 92px;
    height: 92px;
    border-radius: 15px;
    border: 2px solid var(--border-color);
    background: var(--bg-tertiary);
    object-fit: cover;
  }

  .community-header h2 {
    margin: 0;
    color: var(--text-primary);
    font-size: 1.5rem;
    font-weight: 700;
  }

  .community-header .desc {
    color: var(--text-secondary);
    margin: 0.5em 0 0.2em;
    line-height: 1.4;
  }

  .community-header .categories {
    color: var(--accent-color);
    font-size: 0.98em;
    margin: 0.2em 0;
    font-weight: 500;
  }

  .community-header .actions {
    margin-left: auto;
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 1rem;
  }

  .member-count {
    color: var(--accent-color);
    font-weight: bold;
    cursor: pointer;
    transition: color 0.2s;
  }

  .member-count:hover {
    color: var(--accent-hover);
  }

  .join-btn {
    background: var(--success-color);
    color: white;
    border: none;
    font-weight: bold;
    border-radius: 999px;
    padding: 0.75rem 1.5rem;
    cursor: pointer;
    font-size: 1em;
    transition: background 0.2s;
  }

  .join-btn:hover {
    background: var(--success-hover, #219a52);
  }

  .pending {
    color: var(--warning-color);
    font-weight: bold;
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    background: var(--bg-tertiary);
    border: 1px solid var(--warning-color);
  }

  .owner-badge {
    display: inline-block;
    margin-left: 8px;
    background: var(--danger-color);
    color: white;
    font-weight: bold;
    font-size: 0.8em;
    padding: 2px 8px;
    border-radius: 999px;
    letter-spacing: 0.5px;
    vertical-align: middle;
  }

  .badge {
    display: inline-block;
    margin-left: 8px;
    background: var(--accent-color);
    color: white;
    font-weight: bold;
    font-size: 0.8em;
    padding: 2px 8px;
    border-radius: 999px;
    letter-spacing: 0.5px;
    vertical-align: middle;
  }

  .tab-bar {
    display: flex;
    gap: 1.2rem;
    background: var(--bg-secondary);
    border-radius: 0 0 12px 12px;
    margin: 0 auto 2rem;
    max-width: 900px;
    padding: 0.8em 1.6em;
    border: 1px solid var(--border-color);
    border-top: none;
  }

  .tab-bar button {
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 1.06em;
    font-weight: bold;
    padding: 0.6em 1.2em;
    border-radius: 999px;
    cursor: pointer;
    transition: all 0.2s;
  }

  .tab-bar button:hover {
    background: var(--bg-tertiary);
    color: var(--text-primary);
  }

  .tab-bar button.selected {
    background: var(--accent-color);
    color: white;
  }

  .top-members {
    margin-bottom: 2em;
  }

  .top-member-row {
    display: flex;
    align-items: center;
    gap: 1em;
    margin: 0.35em 0;
    background: var(--bg-tertiary);
    border-radius: 12px;
    padding: 0.75em 1em;
    transition: background 0.2s;
  }

  .top-member-row:hover {
    background: var(--bg-primary);
  }

  .rank {
    width: 1.7em;
    font-size: 1.1em;
    font-weight: bold;
    color: var(--accent-color);
  }

  .top-member-row img {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
    background: var(--bg-primary);
    border: 1px solid var(--border-color);
  }

  .top-member-name {
    flex: 1;
    cursor: pointer;
    color: var(--text-primary);
    font-weight: 600;
  }

  .user-username {
    color: var(--text-secondary);
    font-weight: normal;
    font-size: 0.9em;
  }

  .followers {
    margin-left: auto;
    color: var(--text-secondary);
    font-size: 0.9em;
  }

  .about-section p {
    margin: 0.5rem 0;
    color: var(--text-primary);
  }

  .about-section b {
    color: var(--text-primary);
  }

  .join-requests-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .join-request-row {
    display: flex;
    align-items: center;
    gap: 1em;
    background: var(--bg-tertiary);
    margin-bottom: 8px;
    border-radius: 8px;
    padding: 0.75rem 1rem;
    color: var(--text-primary);
  }

  .accept-btn {
    background: var(--success-color);
    color: white;
    border: none;
    border-radius: 999px;
    padding: 0.5rem 1rem;
    margin-right: 0.5rem;
    font-weight: bold;
    cursor: pointer;
    transition: background 0.2s;
  }

  .accept-btn:hover {
    background: var(--success-hover, #219a52);
  }

  .reject-btn {
    background: var(--danger-color);
    color: white;
    border: none;
    border-radius: 999px;
    padding: 0.5rem 1rem;
    font-weight: bold;
    cursor: pointer;
    transition: background 0.2s;
  }

  .reject-btn:hover {
    background: var(--danger-hover);
  }

  .action {
    margin-left: auto;
    background: var(--accent-color);
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 0.9em;
    padding: 0.5rem 1rem;
    cursor: pointer;
    transition: background 0.2s;
  }

  .action:hover {
    background: var(--accent-hover);
  }

  /* Modal Styles */
  .modal-bg {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.7);
    z-index: 99;
  }

  .modal {
    position: fixed;
    top: 8vh;
    left: 50%;
    transform: translateX(-50%);
    max-width: 480px;
    width: 90vw;
    background: var(--bg-secondary);
    border-radius: 18px;
    box-shadow: 0 6px 32px rgba(0, 0, 0, 0.3);
    z-index: 100;
    padding-bottom: 1.2em;
    animation: modalFadeIn 0.22s ease-out;
    border: 1px solid var(--border-color);
  }

  @keyframes modalFadeIn {
    from {
      opacity: 0;
      transform: translateX(-50%) scale(0.96);
    }
    to {
      opacity: 1;
      transform: translateX(-50%) scale(1);
    }
  }

  .modal-tabs {
    display: flex;
    gap: 1.5em;
    padding: 1.1em 2em 0.4em 2em;
    border-bottom: 1px solid var(--border-color);
  }

  .modal-tabs button {
    background: none;
    border: none;
    color: var(--text-secondary);
    font-weight: bold;
    font-size: 1em;
    padding-bottom: 0.5em;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    transition: all 0.2s;
  }

  .modal-tabs button:hover {
    color: var(--text-primary);
  }

  .modal-tabs button.selected {
    border-bottom: 2px solid var(--accent-color);
    color: var(--accent-color);
  }

  .modal-search {
    display: block;
    width: calc(100% - 2rem);
    margin: 1.1em 1rem 0.6em 1rem;
    padding: 0.75em 1em;
    border-radius: 999px;
    border: 1px solid var(--border-color);
    background: var(--bg-tertiary);
    color: var(--text-primary);
    transition: border-color 0.2s;
  }

  .modal-search:focus {
    outline: none;
    border-color: var(--accent-color);
  }

  .modal-search::placeholder {
    color: var(--text-secondary);
  }

  .modal-content {
    padding: 0.2em 1.7em;
    max-height: 400px;
    overflow-y: auto;
  }

  .user-row {
    display: flex;
    align-items: center;
    gap: 1.1em;
    margin: 0.33em 0;
    background: var(--bg-tertiary);
    border-radius: 12px;
    padding: 0.75em 1em;
    cursor: pointer;
    transition: background 0.2s;
  }

  .user-row:hover {
    background: var(--bg-primary);
  }

  .user-row img {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
    background: var(--bg-primary);
    border: 1px solid var(--border-color);
  }

  .user-name {
    flex: 1;
    color: var(--text-primary);
    font-weight: 600;
  }

  .modal-pagination {
    display: flex;
    align-items: center;
    gap: 0.7em;
    justify-content: center;
    margin: 1.1em 0 0.1em 0;
    padding-top: 1rem;
    border-top: 1px solid var(--border-color);
  }

  .modal-pagination select {
    border-radius: 8px;
    border: 1px solid var(--border-color);
    background: var(--bg-tertiary);
    color: var(--text-primary);
    padding: 0.5em 0.7em;
  }

  .modal-pagination button {
    border: none;
    background: var(--accent-color);
    color: white;
    border-radius: 8px;
    padding: 0.5em 1em;
    cursor: pointer;
    font-size: 0.9em;
    transition: background 0.2s;
  }

  .modal-pagination button:hover:not(:disabled) {
    background: var(--accent-hover);
  }

  .modal-pagination button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
    background: var(--text-secondary);
  }

  .modal-pagination span {
    color: var(--text-primary);
    font-weight: 500;
  }

  @media (max-width: 768px) {
    .community-header,
    .tab-content,
    .tab-bar {
      max-width: 100vw;
      border-radius: 0;
      margin-left: 0;
      margin-right: 0;
    }

    .community-header .meta {
      flex-direction: column;
      gap: 1.3em;
      align-items: flex-start;
      padding: 1.2em;
    }

    .community-header .actions {
      align-items: flex-start;
      width: 100%;
    }

    .modal {
      width: 95vw;
      max-width: none;
    }

    .modal-tabs {
      flex-direction: column;
      gap: 0;
    }

    .modal-tabs button {
      padding: 1em;
      border-bottom: 1px solid var(--border-color);
      border-radius: 0;
    }

    .top-member-row {
      flex-direction: column;
      align-items: flex-start;
      gap: 0.5em;
    }

    .rank {
      align-self: flex-start;
    }

    .followers {
      margin-left: 0;
      align-self: flex-end;
    }
  }
</style>
