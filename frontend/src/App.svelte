<script lang="ts">
  import Router from "svelte-spa-router";
  import { onMount } from "svelte";
  import { theme } from "./store/theme";
  import routes, { protectedRoutes } from "./routes";
  import Layout from "../layouts/layouts.svelte";
  import { restoreSession } from "./utils/restoreSession";
  import { userSession } from "./store/userSession";
  import { get } from "svelte/store";
  import navigate from "svelte-spa-router"; // ✅ FIXED

  restoreSession();

  $: {
    const currentRoute = window.location.pathname;
    const session = get(userSession);

    if (protectedRoutes.includes(currentRoute) && !session.isLoggedIn) {
      navigate("/");
    }

    if (currentRoute === "/" && session.isLoggedIn) {
      if (session.role === "admin") {
        navigate("/admin");
      } else {
        navigate("/home");
      }
    }
  }

  onMount(() => {
    // Initialize theme on app mount
    const savedTheme = localStorage.getItem("theme") || "dark";
    theme.set(savedTheme);
    document.documentElement.setAttribute("data-theme", savedTheme);
  });
</script>

<Layout>
  <Router {routes} />
</Layout>

<style>
  /* Use CSS variables for all global styles */
  :global(body) {
    background-color: var(--bg-primary);
    color: var(--text-primary);
  }
</style>
