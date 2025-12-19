import { writable } from "svelte/store";

// Load saved theme or default to dark
const savedTheme =
  typeof window !== "undefined" ? localStorage.getItem("theme") : null;
const initialTheme = savedTheme || "dark";

export const theme = writable(initialTheme);

// Subscribe to theme changes and update DOM and localStorage
theme.subscribe((value) => {
  if (typeof window !== "undefined") {
    document.documentElement.setAttribute("data-theme", value);
    localStorage.setItem("theme", value);
  }
});

export const toggleTheme = () => {
  theme.update((current) => (current === "dark" ? "light" : "dark"));
};
