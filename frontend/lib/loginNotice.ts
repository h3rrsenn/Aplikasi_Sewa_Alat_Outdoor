/** Hands the new login email from the profile page to the login page after an email change. */
export const EMAIL_CHANGED_PARAM = "email_changed";
const KEY = "sg_login_email";

type Store = Pick<Storage, "getItem" | "setItem" | "removeItem">;

function browserStore(): Store | undefined {
  try {
    return typeof window === "undefined" ? undefined : window.sessionStorage;
  } catch {
    return undefined; // storage blocked: the login page simply starts empty
  }
}

/** Remembers the email for the next login page visit (kept per tab, never in the URL). */
export function rememberLoginEmail(email: string, store: Store | undefined = browserStore()): void {
  try { store?.setItem(KEY, email); } catch { /* ignore */ }
}

/** Returns the remembered email once and forgets it ("" when there is none). */
export function takeLoginEmail(store: Store | undefined = browserStore()): string {
  try {
    const email = store?.getItem(KEY) ?? "";
    store?.removeItem(KEY);
    return email;
  } catch {
    return "";
  }
}
