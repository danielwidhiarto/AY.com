<script lang="ts">
  import AdminNavbar from "../components/AdminNavbar.svelte";
  import { onMount } from "svelte";

  let subject = "";
  let content = "";
  let message = "";
  let subscribers = [];
  let loading = false;

  async function sendNewsletter() {
    loading = true;
    message = "";
    try {
      const res = await fetch("http://localhost:8080/admin/newsletter", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ subject, content }),
      });

      const data = await res.json();
      message = data.message || "Success!";
      subject = "";
      content = "";
    } catch (err) {
      console.error("❌ Failed to send newsletter:", err);
      message = "Gagal mengirim newsletter.";
    } finally {
      loading = false;
    }
  }

  async function fetchSubscribers() {
    const res = await fetch(
      "http://localhost:8080/admin/newsletter/subscribers"
    );
    subscribers = await res.json();
  }

  onMount(fetchSubscribers);
</script>

<AdminNavbar />

<h1>📧 Send Newsletter</h1>
<p>Send updates to users who have subscribed.</p>

<form on:submit|preventDefault={sendNewsletter}>
  <label>
    Subject:
    <input type="text" bind:value={subject} required />
  </label>
  <br />
  <label>
    Content:
    <textarea bind:value={content} required></textarea>
  </label>
  <br />
  <button type="submit" disabled={loading}>
    {loading ? "Sending..." : "Send Newsletter"}
  </button>
</form>

{#if message}
  <p style="margin-top: 1rem; font-weight: bold;">{message}</p>
{/if}

<h2>📋 Subscribers</h2>
{#if subscribers.length === 0}
  <p>No subscribers found.</p>
{:else}
  <table>
    <thead>
      <tr>
        <th>Name</th>
        <th>Email</th>
        <th>Username</th>
      </tr>
    </thead>
    <tbody>
      {#each subscribers as u}
        <tr>
          <td>{u.name}</td>
          <td>{u.email}</td>
          <td>@{u.username}</td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}

<style>
  form {
    margin-bottom: 2rem;
  }

  input,
  textarea {
    display: block;
    width: 100%;
    max-width: 600px;
    margin: 0.5rem 0 1rem;
    padding: 0.5rem;
    border: 1px solid #ccc;
    border-radius: 6px;
  }

  button {
    padding: 0.5rem 1rem;
    border-radius: 6px;
    background: #1da1f2;
    color: white;
    border: none;
    cursor: pointer;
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
</style>
