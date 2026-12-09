import { expect, type Page } from "@playwright/test";

export const ACCOUNTS = {
  customer: { email: "budi@sewagear.id", name: "Budi Pendaki" },
  staff: { email: "staff@sewagear.id", name: "Petugas Gudang" },
  admin: { email: "admin@sewagear.id", name: "Admin SewaGear" },
};
export const PASSWORD = "Password123!";

export async function login(page: Page, who: keyof typeof ACCOUNTS) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(ACCOUNTS[who].email);
  await page.getByLabel("Password").fill(PASSWORD);
  await page.getByRole("button", { name: "Masuk" }).click();
  await expect(page.getByRole("button", { name: "Menu akun" })).toBeVisible();
}
