import { writable } from "svelte/store";

// Default halaman saat buka /home pertama kali
export const currentPage = writable("home");

// Username yang sedang dilihat kalau view user lain
export const currentViewedUsername = writable<string | null>(null);

export const currentViewedCommunityId = writable<number | null>(null);
