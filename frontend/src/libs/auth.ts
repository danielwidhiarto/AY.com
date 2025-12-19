export function isAuthenticated(): boolean {
  const token = localStorage.getItem("access_token");
  return !!token; // true kalau ada token, false kalau kosong
}
