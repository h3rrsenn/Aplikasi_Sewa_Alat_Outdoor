// Thin fetch wrapper for the Go API. Server components call the API directly (API_URL);
// the browser goes through the Next.js /api rewrite so the HttpOnly cookie stays same-origin.
const BASE = typeof window === "undefined" ? (process.env.API_URL ?? "http://localhost:8080") : "";

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

export async function api<T>(path: string, init: Omit<RequestInit, "body"> & { json?: unknown; raw?: BodyInit } = {}): Promise<T> {
  const { json, raw, headers, ...rest } = init;
  const res = await fetch(`${BASE}/api/v1${path}`, {
    credentials: "include",
    cache: "no-store",
    ...rest,
    headers: { ...(json !== undefined ? { "Content-Type": "application/json" } : {}), ...headers },
    body: json !== undefined ? JSON.stringify(json) : raw,
  });
  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => null);
  if (res.status === 401 && typeof window !== "undefined" && !path.startsWith("/auth/")) {
    // Expired or missing session: send the user to the login page.
    if (!/^\/(login|register)/.test(window.location.pathname)) window.location.assign("/login?expired=1");
  }
  if (!res.ok) throw new ApiError(res.status, data?.error?.message ?? "Terjadi kesalahan, coba lagi.");
  return data as T;
}

export const errMsg = (e: unknown) => (e instanceof Error ? e.message : "Terjadi kesalahan.");
