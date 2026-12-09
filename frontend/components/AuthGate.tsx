"use client";
import { usePathname, useRouter } from "next/navigation";
import { useEffect } from "react";
import { useAuth } from "@/app/providers";

/** Pages that can be opened without being signed in. Everything else needs a session. */
const PUBLIC_PATHS = ["/login", "/register"];

/**
 * App entry flow: visitors without a session always land on the login page (or register);
 * once signed in or registered they go to the gear catalog. Signed-in users who open /login
 * or /register are sent on to the catalog. The Go API still enforces authorization on every request.
 */
export default function AuthGate({ children }: { children: React.ReactNode }) {
  const { user, loading } = useAuth();
  const pathname = usePathname();
  const router = useRouter();
  const isPublic = PUBLIC_PATHS.includes(pathname);

  useEffect(() => {
    if (loading) return;
    if (!user && !isPublic) router.replace("/login");
    else if (user && isPublic) router.replace("/");
  }, [user, loading, isPublic, router]);

  // Show the form straight away on login/register while the session check is still running.
  if (loading && isPublic) return <>{children}</>;
  if (loading || (!user && !isPublic) || (user && isPublic)) return <p role="status">Memuat…</p>;
  return <>{children}</>;
}
