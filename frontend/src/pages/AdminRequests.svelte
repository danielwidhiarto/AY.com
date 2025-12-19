<script lang="ts">
  import AdminNavbar from "../components/AdminNavbar.svelte";
  import { onMount } from "svelte";
  import axios from "axios";
  type PendingCommunity = {
    id: number;
    name: string;
    description: string;
    logo_url: string;
    banner_url: string;
    rules: string;
    categories: string[];
    creator_id: number;
    created_at: string;
    is_approved: boolean;
  };

  let pendingCommunities: PendingCommunity[] = [];

  async function fetchPendingCommunities() {
    try {
      const res = await axios.get(
        "http://localhost:8080/admin/pending-communities"
      );
      pendingCommunities = res.data.communities || [];
    } catch (err) {
      console.error("❌ Failed to fetch pending communities:", err);
    }
  }

  async function approveCommunity(id: number) {
    try {
      await axios.post(`http://localhost:8080/admin/community/${id}/approve`);
      pendingCommunities = pendingCommunities.filter((c) => c.id !== id);
    } catch (err) {
      console.error("❌ Failed to approve community:", err);
      alert("Failed to approve");
    }
  }

  async function rejectCommunity(id: number) {
    const reason = prompt("Enter rejection reason:");
    if (!reason) return;

    try {
      await axios.post(`http://localhost:8080/admin/community/${id}/reject`, {
        reason,
      });
      pendingCommunities = pendingCommunities.filter((c) => c.id !== id);
    } catch (err) {
      console.error("❌ Failed to reject community:", err);
      alert("Failed to reject");
    }
  }

  type PremiumRequest = {
    id: string;
    user_id: number;
    user_name: string;
    user_email: string;
    national_id: string;
    reason: string;
    photo_url: string;
    status: "PENDING" | "APPROVED" | "REJECTED";
    created_at: string;
  };

  type UserReport = {
    id: string;
    reporter_user_id: number;
    reporter_username: string;
    reported_user_id: number;
    reported_username: string;
    reason: string;
    status: "REPORT_PENDING" | "REPORT_APPROVED" | "REPORT_REJECTED";
    created_at: string;
  };

  let premiumRequests: PremiumRequest[] = [];
  let userReports: UserReport[] = [];
  let error = "";

  onMount(async () => {
    await fetchPendingCommunities();
    try {
      const res1 = await axios.get(
        "http://localhost:8080/admin/premium-requests"
      );
      premiumRequests = res1.data;

      const res2 = await axios.get("http://localhost:8080/admin/user-reports");
      userReports = res2.data;
    } catch (err) {
      error = "Failed to load requests";
      console.error(err);
    }
  });

  async function updatePremiumStatus(
    id: string,
    status: "APPROVED" | "REJECTED"
  ) {
    try {
      await axios.patch(
        `http://localhost:8080/admin/premium-requests/${id}/status`,
        { status }
      );
      premiumRequests = premiumRequests.map((req) =>
        req.id === id ? { ...req, status } : req
      );
    } catch (err) {
      console.error("❌ Failed to update premium status:", err);
      alert("Update failed");
    }
  }

  async function updateReportStatus(
    id: string,
    status: "REPORT_APPROVED" | "REPORT_REJECTED"
  ) {
    try {
      await axios.patch(
        `http://localhost:8080/admin/user-reports/${id}/status`,
        { status }
      );
      userReports = userReports.map((r) =>
        r.id === id ? { ...r, status } : r
      );
    } catch (err) {
      console.error("❌ Failed to update report status:", err);
      alert("Update failed");
    }
  }
</script>

<AdminNavbar />
<h1>📥 All Requests Dashboard</h1>
<p>Manage all incoming requests below.</p>

<h2>💎 Premium Requests</h2>
{#if premiumRequests.length === 0}
  <p>No premium requests found.</p>
{:else}
  <table>
    <thead>
      <tr>
        <th>User</th>
        <th>National ID</th>
        <th>Reason</th>
        <th>Photo</th>
        <th>Status</th>
        <th>Actions</th>
      </tr>
    </thead>
    <tbody>
      {#each premiumRequests as r}
        <tr>
          <td>{r.user_name} ({r.user_email})</td>
          <td>{r.national_id}</td>
          <td>{r.reason}</td>
          <td><a href={r.photo_url} target="_blank">View</a></td>
          <td>{r.status}</td>
          <td>
            {#if r.status === "PENDING"}
              <button on:click={() => updatePremiumStatus(r.id, "APPROVED")}
                >✅ Approve</button
              >
              <button on:click={() => updatePremiumStatus(r.id, "REJECTED")}
                >❌ Reject</button
              >
            {:else}
              <span>—</span>
            {/if}
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}

<hr />

<h2>🚨 User Reports</h2>
{#if userReports.length === 0}
  <p>No user reports found.</p>
{:else}
  <table>
    <thead>
      <tr>
        <th>Reporter</th>
        <th>Reported</th>
        <th>Reason</th>
        <th>Status</th>
        <th>Actions</th>
      </tr>
    </thead>
    <tbody>
      {#each userReports as r}
        <tr>
          <td>{r.reporter_username}</td>
          <td>{r.reported_username}</td>
          <td>{r.reason}</td>
          <td>{r.status}</td>
          <td>
            {#if r.status === "REPORT_PENDING"}
              <button
                on:click={() => updateReportStatus(r.id, "REPORT_APPROVED")}
                >✅ Approve</button
              >
              <button
                on:click={() => updateReportStatus(r.id, "REPORT_REJECTED")}
                >❌ Reject</button
              >
            {:else}
              <span>—</span>
            {/if}
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}

<h2>🌐 Community Approvals</h2>
{#if pendingCommunities.length === 0}
  <p>No pending communities.</p>
{:else}
  <table>
    <thead>
      <tr>
        <th>Name</th>
        <th>Creator ID</th>
        <th>Description</th>
        <th>Categories</th>
        <th>Logo</th>
        <th>Banner</th>
        <th>Actions</th>
      </tr>
    </thead>
    <tbody>
      {#each pendingCommunities as c}
        <tr>
          <td>{c.name}</td>
          <td>{c.creator_id}</td>
          <td>{c.description}</td>
          <td>{c.categories?.join(", ") || "—"}</td>
          <td>
            <a href={c.logo_url} target="_blank">Logo</a>
          </td>
          <td>
            <a href={c.banner_url} target="_blank">Banner</a>
          </td>
          <td>
            <button on:click={() => approveCommunity(c.id)}>✅ Approve</button>
            <button on:click={() => rejectCommunity(c.id)}>❌ Reject</button>
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}

<style>
  table {
    width: 100%;
    border-collapse: collapse;
    margin-top: 1.5rem;
  }
  th,
  td {
    padding: 0.75rem;
    border: 1px solid #333;
    text-align: left;
  }
  th {
    background: #111;
  }
  td {
    background: #000;
  }
  button {
    margin-right: 0.5rem;
    padding: 0.4rem 0.8rem;
    border-radius: 6px;
    font-weight: bold;
    cursor: pointer;
  }
  h2 {
    margin-top: 2rem;
    color: #1da1f2;
  }
</style>
