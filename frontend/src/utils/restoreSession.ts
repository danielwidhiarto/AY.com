import { userSession } from "../store/userSession";
import { push } from "svelte-spa-router";

export async function restoreSession() {
  const token = localStorage.getItem("access_token");
  if (!token) return;

  try {
    const res = await fetch("http://localhost:8080/me", {
      method: "GET",
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });

    if (!res.ok) throw new Error("Unauthorized");

    const user = await res.json();

    // ✅ Lengkapi data
    userSession.set({
      isLoggedIn: true,
      id: parseInt(user.id, 10),
      name: user.name,
      username: user.username,
      email: user.email,
      gender: user.gender,
      date_of_birth: user.date_of_birth,
      profile_picture_url: user.profile_picture_url,
      banner_url: user.banner_url,
      security_question: user.security_question,
      subscribe_newsletter: user.subscribe_newsletter,
      bio: user.bio,
      joined_at: user.joined_at,
      role: user.role,
      is_banned: user.is_banned,
    });
  } catch (err) {
    console.error("❌ Failed to restore session:", err);

    // ❌ Bersihkan token dan reset state
    localStorage.removeItem("access_token");
    localStorage.removeItem("refresh_token");
    userSession.set({ isLoggedIn: false });
    push("/"); // ⛔ Redirect ke landing
  }
}
