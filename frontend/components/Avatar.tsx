import type { User } from "@/lib/types";

export const initials = (name: string) =>
  name.trim().split(/\s+/).slice(0, 2).map((p) => p[0]?.toUpperCase() ?? "").join("") || "?";

/** Profile picture, or the user's initials when none has been uploaded. */
export default function Avatar({ user, className = "h-8 w-8 text-sm", label }: {
  user: Pick<User, "name" | "avatar_url">; className?: string; label?: string;
}) {
  const base = `grid shrink-0 place-items-center overflow-hidden rounded-full bg-amber-300 font-extrabold text-forest-900 ${className}`;
  if (user.avatar_url) {
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={user.avatar_url} alt={label ?? ""} className={`${base} object-cover`} />;
  }
  return <span {...(label ? { role: "img", "aria-label": label } : { "aria-hidden": true })} className={base}>{initials(user.name)}</span>;
}
