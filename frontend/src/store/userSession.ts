import { writable } from "svelte/store";

export const userSession = writable<{
  isLoggedIn: boolean;
  id: number | null;
  name: string;
  username: string;
  email: string;
  gender: string;
  date_of_birth: string;
  profile_picture_url: string;
  banner_url: string;
  security_question: string;
  subscribe_newsletter: boolean;
  bio: string;
  joined_at: string;
  role: string;
  is_banned: boolean;
  is_verified: boolean;
  is_private: boolean; // ✅ ADD THIS
}>({
  isLoggedIn: false,
  id: null,
  name: "",
  username: "",
  email: "",
  gender: "",
  date_of_birth: "",
  profile_picture_url: "",
  banner_url: "",
  security_question: "",
  subscribe_newsletter: false,
  bio: "",
  joined_at: "",
  role: "",
  is_banned: false,
  is_verified: false,
  is_private: false, // ✅ ADD THIS
});
