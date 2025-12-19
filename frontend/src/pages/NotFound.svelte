<script>
  import { push } from "svelte-spa-router";
</script>

<div class="notfound">
  <h1>🛸 404</h1>
  <p>This page got abducted by aliens 👽</p>
  <button on:click={() => push("/")}>Beam me home</button>
</div>

<style>
  .notfound {
    text-align: center;
    padding: 4rem;
    color: white;
  }
  .notfound h1 {
    font-size: 5rem;
    margin-bottom: 1rem;
  }
  .notfound p {
    margin-bottom: 2rem;
    font-size: 1.2rem;
    color: #aaa;
  }
  .notfound button {
    background: #1da1f2;
    color: white;
    padding: 0.75rem 1.5rem;
    border: none;
    border-radius: 999px;
    font-weight: bold;
    cursor: pointer;
  }
  .notfound button:hover {
    background: #0d8de3;
  }
</style>
