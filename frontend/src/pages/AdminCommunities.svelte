<script lang="ts">
  import AdminNavbar from "../components/AdminNavbar.svelte";
  import { onMount } from "svelte";

  type Category = {
    id: string;
    name: string;
    description: string;
  };

  let categories: Category[] = [];
  let name = "";
  let description = "";
  let editMode: string | null = null;
  let isLoading = false;

  async function fetchCategories() {
    const res = await fetch("http://localhost:8080/admin/community-categories");
    categories = await res.json();
  }

  async function submitCategory() {
    isLoading = true;
    const payload = { name, description };
    const url = editMode
      ? `http://localhost:8080/admin/community-categories/${editMode}`
      : "http://localhost:8080/admin/community-categories";

    const method = editMode ? "PUT" : "POST";
    await fetch(url, {
      method,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });

    name = "";
    description = "";
    editMode = null;
    await fetchCategories();
    isLoading = false;
  }

  async function deleteCategory(id: string) {
    if (!confirm("Are you sure you want to delete this category?")) return;
    await fetch(`http://localhost:8080/admin/community-categories/${id}`, {
      method: "DELETE",
    });
    await fetchCategories();
  }

  function editCategory(cat: Category) {
    name = cat.name;
    description = cat.description;
    editMode = cat.id;
  }

  onMount(fetchCategories);
</script>

<AdminNavbar />
<h1>🌐 Manage Community Categories</h1>

<form on:submit|preventDefault={submitCategory} class="form">
  <input placeholder="Name" bind:value={name} required />
  <textarea placeholder="Description" bind:value={description} rows="3" required
  ></textarea>
  <button type="submit" disabled={isLoading}>
    {editMode ? "Update" : "Create"}
  </button>
</form>

<table>
  <thead>
    <tr>
      <th>Name</th>
      <th>Description</th>
      <th>Actions</th>
    </tr>
  </thead>
  <tbody>
    {#each categories as cat}
      <tr>
        <td>{cat.name}</td>
        <td>{cat.description}</td>
        <td>
          <button on:click={() => editCategory(cat)}>Edit</button>
          <button on:click={() => deleteCategory(cat.id)}>Delete</button>
        </td>
      </tr>
    {/each}
  </tbody>
</table>

<style>
  .form {
    margin-bottom: 1.5rem;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    max-width: 600px;
  }

  input,
  textarea {
    padding: 0.6rem;
    border-radius: 6px;
    border: 1px solid #333;
    background: #111;
    color: white;
    font-size: 1rem;
  }

  textarea {
    resize: vertical;
    min-height: 80px;
  }

  button {
    align-self: flex-start;
    padding: 0.5rem 1.2rem;
    border-radius: 6px;
    border: none;
    background: #1da1f2;
    color: black;
    font-weight: bold;
    cursor: pointer;
  }

  button:hover {
    background: #0d8cd2;
  }

  table {
    width: 100%;
    border-collapse: collapse;
  }

  th,
  td {
    padding: 0.75rem;
    border: 1px solid #444;
  }

  th {
    background: #222;
    color: #1da1f2;
  }
</style>
