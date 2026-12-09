import { describe, expect, it } from "vitest";
import { EMAIL_CHANGED_PARAM, rememberLoginEmail, takeLoginEmail } from "./loginNotice";

function fakeStore() {
  const m = new Map<string, string>();
  return {
    getItem: (k: string) => m.get(k) ?? null,
    setItem: (k: string, v: string) => { m.set(k, v); },
    removeItem: (k: string) => { m.delete(k); },
  };
}

describe("login email hand-over", () => {
  it("returns the remembered email once, then forgets it", () => {
    const s = fakeStore();
    rememberLoginEmail("baru@sewagear.id", s);
    expect(takeLoginEmail(s)).toBe("baru@sewagear.id");
    expect(takeLoginEmail(s)).toBe("");
  });
  it("returns an empty string when nothing was remembered", () => {
    expect(takeLoginEmail(fakeStore())).toBe("");
  });
  it("never throws when storage is unavailable or blocked", () => {
    const blocked = {
      getItem: () => { throw new Error("blocked"); },
      setItem: () => { throw new Error("blocked"); },
      removeItem: () => { throw new Error("blocked"); },
    };
    rememberLoginEmail("x@y.id", blocked);
    expect(takeLoginEmail(blocked)).toBe("");
    rememberLoginEmail("x@y.id", undefined);
    expect(takeLoginEmail(undefined)).toBe("");
  });
  it("uses a stable query parameter name", () => {
    expect(EMAIL_CHANGED_PARAM).toBe("email_changed");
  });
});
