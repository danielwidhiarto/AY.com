<script lang="ts">
  import AdminNavbar from "../components/AdminNavbar.svelte";
  import { onMount } from "svelte";

  let users = [];
  let isLoading = true;
  let error = "";

  async function fetchUsers() {
    isLoading = true;
    try {
      const res = await fetch("http://localhost:8080/admin/users");
      if (!res.ok) throw new Error("Gagal fetch users");
      const data = await res.json();

      users = []; // 🔁 reset total
      users = data; // ✅ assign ulang
    } catch (err) {
      console.error("❌ Load users error:", err);
      error = "Gagal memuat daftar pengguna.";
    } finally {
      isLoading = false;
    }
  }

  onMount(fetchUsers);

  async function toggleBan(id: string, currentStatus: boolean) {
    try {
      const res = await fetch(`http://localhost:8080/admin/users/${id}/ban`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ banned: !currentStatus }),
      });

      if (!res.ok) throw new Error("Failed to update ban");

      // ✅ Refresh with proper loading state
      await fetchUsers();
    } catch (err) {
      console.error("❌ Failed to toggle ban:", err);
      alert("Gagal memperbarui status.");
    }
  }
</script>

<AdminNavbar />

<h1>👥 Manage Users</h1>

{#if isLoading}
  <p>Loading users...</p>
{:else if error}
  <p class="error">{error}</p>
{:else}
  <table>
    <thead>
      <tr>
        <th>Name</th>
        <th>Email</th>
        <th>Username</th>
        <th>Status</th>
        <th>Action</th>
      </tr>
    </thead>
    <tbody>
      {#each users as u}
        <tr>
          <td>{u.name}</td>
          <td>{u.email}</td>
          <td>@{u.username}</td>
          <td>
            <span class={u.is_banned ? "badge banned" : "badge active"}>
              {u.is_banned ? "BANNED" : "Active"}
            </span>
          </td>
          <td>
            <button on:click={() => toggleBan(u.id, u.is_banned)}>
              {u.is_banned ? "Unban" : "Ban"}
            </button>
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}

<style>
  h1 {
    margin-top: 1rem;
  }

  .error {
    color: #e74c3c;
    font-weight: bold;
  }

  table {
    width: 100%;
    border-collapse: collapse;
    margin-top: 1rem;
  }

  th,
  td {
    padding: 0.75rem 1rem;
    border: 1px solid #333;
    text-align: left;
  }

  th {
    background: #222;
    color: #1da1f2;
  }

  button {
    padding: 0.5rem 1rem;
    border: none;
    border-radius: 6px;
    background: #1da1f2;
    color: black;
    cursor: pointer;
    transition: background 0.2s ease;
  }

  button:hover {
    background: #0d8cd2;
  }

  .badge {
    padding: 0.3rem 0.6rem;
    border-radius: 12px;
    font-size: 0.75rem;
    font-weight: bold;
  }

  .badge.active {
    background: #2ecc71;
    color: white;
  }

  .badge.banned {
    background: #e74c3c;
    color: white;
  }
</style>
