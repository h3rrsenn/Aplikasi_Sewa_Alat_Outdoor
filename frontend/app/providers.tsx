"use client";
import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { api } from "@/lib/api";
import type { Gear, User } from "@/lib/types";

interface AuthCtx { user: User | null; loading: boolean; setUser: (u: User | null) => void; logout: () => Promise<void> }
const Auth = createContext<AuthCtx>(null!);
export const useAuth = () => useContext(Auth);

export interface CartItem { gear: Gear; quantity: number }
interface CartCtx {
  items: CartItem[];
  add: (g: Gear, qty: number) => void;
  setQty: (id: number, qty: number) => void;
  remove: (id: number) => void;
  clear: () => void;
}
const Cart = createContext<CartCtx>(null!);
export const useCart = () => useContext(Cart);

export function Providers({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const [items, setItems] = useState<CartItem[]>([]);

  useEffect(() => {
    api<User>("/auth/me").then(setUser).catch(() => setUser(null)).finally(() => setLoading(false));
  }, []);

  const logout = useCallback(async () => {
    await api("/auth/logout", { method: "POST" }).catch(() => {});
    setUser(null);
    setItems([]);
  }, []);

  const cart = useMemo<CartCtx>(() => ({
    items,
    add: (gear, qty) =>
      setItems((cur) => {
        const found = cur.find((i) => i.gear.id === gear.id);
        const q = Math.min((found?.quantity ?? 0) + qty, Math.min(gear.stock, 20));
        return found ? cur.map((i) => (i.gear.id === gear.id ? { ...i, quantity: q } : i)) : [...cur, { gear, quantity: q }];
      }),
    setQty: (id, qty) => setItems((cur) => cur.map((i) => (i.gear.id === id ? { ...i, quantity: Math.max(1, Math.min(qty, 20)) } : i))),
    remove: (id) => setItems((cur) => cur.filter((i) => i.gear.id !== id)),
    clear: () => setItems([]),
  }), [items]);

  return (
    <Auth.Provider value={{ user, loading, setUser, logout }}>
      <Cart.Provider value={cart}>{children}</Cart.Provider>
    </Auth.Provider>
  );
}
