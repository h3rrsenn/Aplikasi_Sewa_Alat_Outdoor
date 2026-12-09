import { expect, test } from "@playwright/test";
import { login, PASSWORD } from "./helpers";

test.describe("Autentikasi", () => {
  test("register, logout, lalu login kembali", async ({ page }) => {
    const email = `e2e+${Date.now()}@sewagear.id`;
    await page.goto("/register");
    await page.getByLabel("Nama").fill("Pengguna E2E");
    await page.getByLabel("Email").fill(email);
    await page.getByLabel(/Password/).fill(PASSWORD);
    await page.getByRole("button", { name: "Buat akun" }).click();
    await expect(page.getByRole("button", { name: "Menu akun" })).toBeVisible();

    await page.getByRole("button", { name: "Menu akun" }).click();
    await page.getByRole("button", { name: "Keluar" }).click();
    await expect(page).toHaveURL(/\/login/);
    await expect(page.getByRole("heading", { name: "Masuk" })).toBeVisible();

    await page.goto("/login");
    await page.getByLabel("Email").fill(email);
    await page.getByLabel("Password").fill(PASSWORD);
    await page.getByRole("button", { name: "Masuk" }).click();
    await expect(page.getByRole("button", { name: "Menu akun" })).toBeVisible();
  });

  test("menu avatar menampilkan identitas dan tautan akun", async ({ page }) => {
    await login(page, "customer");
    await page.getByRole("button", { name: "Menu akun" }).click();
    await expect(page.getByText("budi@sewagear.id")).toBeVisible();
    await page.getByRole("link", { name: "Profil saya" }).click();
    await expect(page).toHaveURL(/\/profile/);
    await page.getByRole("button", { name: "Menu akun" }).click();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("link", { name: "Profil saya" })).toHaveCount(0);
  });

  test("password salah menampilkan pesan error dari API", async ({ page }) => {
    await page.goto("/login");
    await page.getByLabel("Email").fill("budi@sewagear.id");
    await page.getByLabel("Password").fill("salah-total");
    await page.getByRole("button", { name: "Masuk" }).click();
    await expect(page.getByRole("alert")).toContainText(/invalid email or password/i);
  });

  test("form register memvalidasi di sisi klien", async ({ page }) => {
    await page.goto("/register");
    await page.getByRole("button", { name: "Buat akun" }).click();
    await expect(page.getByRole("alert")).toBeVisible();
  });

  test("halaman terproteksi mengarahkan ke login saat sesi tidak ada", async ({ page }) => {
    await page.goto("/rentals");
    await expect(page).toHaveURL(/\/login/);
    await expect(page.getByRole("heading", { name: "Masuk" })).toBeVisible();
  });

  test("beranda tanpa sesi menampilkan login, setelah masuk menampilkan katalog", async ({ page }) => {
    await page.goto("/");
    await expect(page).toHaveURL(/\/login/);
    await login(page, "customer");
    await page.goto("/");
    await expect(page.getByTestId("gear-grid")).toBeVisible();
  });

  test("setelah daftar langsung masuk ke katalog alat", async ({ page }) => {
    await page.goto("/register");
    await page.getByLabel("Nama").fill("Pengguna Baru");
    await page.getByLabel("Email").fill(`baru+${Date.now()}@sewagear.id`);
    await page.getByLabel(/Password/).fill(PASSWORD);
    await page.getByRole("button", { name: "Buat akun" }).click();
    await expect(page.getByTestId("gear-grid")).toBeVisible();
  });

  test("pengguna yang sudah masuk dialihkan dari halaman login ke katalog", async ({ page }) => {
    await login(page, "customer");
    await page.goto("/login");
    await expect(page.getByTestId("gear-grid")).toBeVisible();
  });

  test("customer tidak bisa membuka area kelola", async ({ page }) => {
    await login(page, "customer");
    await page.goto("/admin");
    await expect(page.getByText(/hanya untuk staf/i)).toBeVisible();
  });
});
