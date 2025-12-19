import Home from "./pages/Home.svelte";
import Landing from "./pages/Landing.svelte";
import NotFound from "./pages/NotFound.svelte";

import Profile from "./components/Profile.svelte";
import AdminPage from "./pages/AdminPage.svelte";
import AdminUsers from "./pages/AdminUsers.svelte";
import AdminCommunities from "./pages/AdminCommunities.svelte";
import AdminThreads from "./pages/AdminThreads.svelte";
import AdminRequests from "./pages/AdminRequests.svelte";
import AdminNewsletter from "./pages/AdminNewsletter.svelte";

export default {
  "/": Landing,
  "/home": Home,
  "/profile": Profile,
  "/admin": AdminPage,
  "/admin/users": AdminUsers,
  "/admin/communities": AdminCommunities,
  "/admin/threads": AdminThreads,
  "/admin/requests": AdminRequests,
  "/admin/newsletter": AdminNewsletter,
  "*": NotFound,
};

export const protectedRoutes = [
  "/home",
  "/profile",
  "/admin",
  "/admin/users",
  "/admin/communities",
  "/admin/threads",
  "/admin/requests",
  "/admin/newsletter",
];
