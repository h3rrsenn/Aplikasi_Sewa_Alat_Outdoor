import { expect, test, type Page } from "@playwright/test";
import { PASSWORD } from "./helpers";

// 1x1 transparent PNG
const PNG = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==", "base64");

async function registerFresh(page: Page) {
  const email = `profil+${Date.now()}${Math.floor(Math.random() * 1000)}@sewagear.id`;
  await page.goto("/register");
  await page.getByLabel("Nama").fill("Penguji Profil");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel(/Password/).fill(PASSWORD);
  await page.getByRole("button", { name: "Buat akun" }).click();
  await expect(page.getByRole("button", { name: "Menu akun" })).toBeVisible();
  await page.goto("/profile");
  return email;
}

async function logout(page: Page) {
  await page.getByRole("button", { name: "Menu akun" }).click();
  await page.getByRole("button", { name: "Keluar" }).click();
  await expect(page).toHaveURL(/\/login/);
  await expect(page.getByRole("heading", { name: "Masuk" })).toBeVisible();
}

async function loginWith(page: Page, email: string, password: string) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Masuk" }).click();
}

test.describe("Profil", () => {
  test("unggah dan hapus foto profil", async ({ page }) => {
    await registerFresh(page);
    const img = page.locator("img[src*='/users/me/avatar']");
    await expect(img).toHaveCount(0);

    await page.getByTestId("avatar-input").setInputFiles({ name: "foto.png", mimeType: "image/png", buffer: PNG });
    await expect(page.getByText("Foto profil diperbarui.")).toBeVisible();
    await expect(img.first()).toBeVisible();

    await page.reload(); // persisted in the database
    await expect(img.first()).toBeVisible();

    await page.getByRole("button", { name: "Hapus foto" }).click();
    await expect(page.getByText("Foto profil dihapus.")).toBeVisible();
    await expect(img).toHaveCount(0);
  });

  test("foto dengan format salah ditolak", async ({ page }) => {
    await registerFresh(page);
    await page.getByTestId("avatar-input").setInputFiles({ name: "catatan.txt", mimeType: "text/plain", buffer: Buffer.from("halo") });
    await expect(page.getByRole("alert")).toContainText(/JPG, PNG, atau WebP/);
  });

  test("ganti email lalu masuk dengan email baru", async ({ page }) => {
    const oldEmail = await registerFresh(page);
    const newEmail = oldEmail.replace("profil+", "baru+");
    await page.getByLabel("Email", { exact: true }).fill(newEmail);
    await page.getByLabel("Konfirmasi dengan password").fill("salah-banget");
    await page.getByRole("button", { name: "Simpan email" }).click();
    await expect(page.getByRole("alert")).toContainText(/current password is incorrect/i);

    await page.getByLabel("Konfirmasi dengan password").fill(PASSWORD);
    await page.getByRole("button", { name: "Simpan email" }).click();

    // signed out everywhere: straight to the login page, with the new email filled in
    await expect(page).toHaveURL(/\/login/);
    await expect(page.getByText(/Email berhasil diganti/)).toBeVisible();
    await expect(page.getByLabel("Email")).toHaveValue(newEmail);
    await page.goto("/profile");
    await expect(page).toHaveURL(/\/login/); // the session really ended

    await loginWith(page, oldEmail, PASSWORD);
    await expect(page.getByRole("alert")).toBeVisible();
    await loginWith(page, newEmail, PASSWORD);
    await expect(page.getByRole("button", { name: "Menu akun" })).toBeVisible();
  });

  test("ganti password lalu masuk dengan password baru", async ({ page }) => {
    const email = await registerFresh(page);
    const next = "PasswordBaru456!";
    await page.getByLabel("Password saat ini").fill(PASSWORD);
    await page.getByLabel(/Password baru/).fill(next);
    await page.getByLabel("Ulangi password baru").fill("beda-sekali");
    await page.getByRole("button", { name: "Simpan password" }).click();
    await expect(page.getByRole("alert")).toContainText(/Konfirmasi password tidak sama/);

    await page.getByLabel("Ulangi password baru").fill(next);
    await page.getByRole("button", { name: "Simpan password" }).click();
    await expect(page.getByText(/Password diubah/)).toBeVisible();

    await logout(page);
    await loginWith(page, email, PASSWORD);
    await expect(page.getByRole("alert")).toBeVisible();
    await loginWith(page, email, next);
    await expect(page.getByRole("button", { name: "Menu akun" })).toBeVisible();
  });
});
