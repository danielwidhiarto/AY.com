<script lang="ts">
  import { onMount } from "svelte";
  import { get } from "svelte/store";
  import { userSession } from "../store/userSession";
  import { push } from "svelte-spa-router";
  import AdminNavbar from "../components/AdminNavbar.svelte";

  onMount(() => {
    const user = get(userSession);
    if (!user.isLoggedIn || user.role !== "admin") {
      push("/");
    }
  });
</script>

<AdminNavbar />

<div class="admin-container">
  <div class="admin-header">
    <h1>🔐 Admin Dashboard</h1>
    <p class="welcome-message">Selamat datang, admin!</p>
  </div>

  <div class="dashboard-grid">
    <div class="dashboard-card">
      <div class="card-icon">👥</div>
      <h2>Users</h2>
      <p>Manage user accounts and permissions</p>
      <button on:click={() => push("/admin/users")}>Manage Users</button>
    </div>

    <div class="dashboard-card">
      <div class="card-icon">🌐</div>
      <h2>Communities</h2>
      <p>Oversee community activities and settings</p>
      <button on:click={() => push("/admin/communities")}
        >Manage Communities</button
      >
    </div>

    <div class="dashboard-card">
      <div class="card-icon">💬</div>
      <h2>Threads</h2>
      <p>Monitor and moderate discussion threads</p>
      <button on:click={() => push("/admin/threads")}>Manage Threads</button>
    </div>

    <div class="dashboard-card">
      <div class="card-icon">📝</div>
      <h2>Requests</h2>
      <p>Review pending user and community requests</p>
      <button on:click={() => push("/admin/requests")}>View Requests</button>
    </div>

    <div class="dashboard-card">
      <div class="card-icon">📧</div>
      <h2>Newsletter</h2>
      <p>Create and send newsletters to users</p>
      <button on:click={() => push("/admin/newsletter")}
        >Manage Newsletter</button
      >
    </div>
  </div>
</div>

<style>
  .admin-container {
    max-width: 1400px;
    margin: 0 auto;
    padding: 2rem;
  }

  .admin-header {
    margin-bottom: 2rem;
    text-align: center;
  }

  h1 {
    font-size: 2.5rem;
    font-weight: 700;
    margin-bottom: 0.5rem;
    background: linear-gradient(135deg, #1da1f2, #9333ea);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
  }

  .welcome-message {
    font-size: 1.2rem;
    color: #888;
  }

  .dashboard-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 1.5rem;
  }

  .dashboard-card {
    background: #222;
    border-radius: 12px;
    padding: 1.5rem;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
    transition:
      transform 0.3s ease,
      box-shadow 0.3s ease;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
  }

  .dashboard-card:hover {
    transform: translateY(-5px);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.3);
  }

  .card-icon {
    font-size: 2.5rem;
    margin-bottom: 1rem;
  }

  .dashboard-card h2 {
    margin-bottom: 0.75rem;
    font-weight: 600;
    font-size: 1.3rem;
  }

  .dashboard-card p {
    color: #aaa;
    margin-bottom: 1.5rem;
    flex-grow: 1;
  }

  .dashboard-card button {
    background: #1da1f2;
    color: white;
    border: none;
    padding: 0.75rem 1.5rem;
    border-radius: 8px;
    font-weight: 600;
    cursor: pointer;
    transition: background 0.2s ease;
    width: 100%;
  }

  .dashboard-card button:hover {
    background: #0d8ecf;
  }

  /* Responsive adjustments */
  @media (max-width: 768px) {
    .admin-container {
      padding: 1.5rem 1rem;
    }

    h1 {
      font-size: 2rem;
    }

    .welcome-message {
      font-size: 1rem;
    }

    .dashboard-grid {
      grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
      gap: 1rem;
    }
  }

  @media (max-width: 480px) {
    .admin-container {
      padding: 1rem 0.75rem;
    }

    h1 {
      font-size: 1.75rem;
    }

    .dashboard-grid {
      grid-template-columns: 1fr;
    }

    .dashboard-card {
      padding: 1.25rem;
    }
  }
</style>
