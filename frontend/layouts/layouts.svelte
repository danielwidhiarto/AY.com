<script lang="ts">
  import { location } from "svelte-spa-router";
  let theme = "light";

  const toggleTheme = () => {
    theme = theme === "light" ? "dark" : "light";
    document.documentElement.setAttribute("data-theme", theme);
  };

  $: isLanding = $location === "/";
</script>

<div class={isLanding ? "layout-centered" : "layout-full"}>
  <slot />
</div>

<style>
  .theme-toggle {
    position: fixed;
    top: 1rem;
    right: 1rem;
    cursor: pointer;
  }
</style>
