import { expect, test } from "@playwright/test";
import { login } from "./helpers";

test("staff menambah kategori dan alat baru", async ({ page }) => {
  const stamp = Date.now();
  await login(page, "staff");

  await page.goto("/admin/categories");
  await page.getByLabel("Nama kategori baru").fill(`Kategori ${stamp}`);
  await page.getByRole("button", { name: "Tambah" }).click();
  await expect(page.getByText("Kategori ditambahkan")).toBeVisible();

  await page.goto("/admin");
  await page.getByLabel("Kategori", { exact: true }).selectOption({ label: `Kategori ${stamp}` });
  await page.getByLabel("Nama alat baru").fill(`Gear E2E ${stamp}`);
  await page.getByPlaceholder("Harga/hari").fill("15000");
  await page.getByPlaceholder("Stok").fill("3");
  await page.getByRole("button", { name: "Tambah alat" }).click();
  await expect(page.getByText("Alat ditambahkan")).toBeVisible();
  await expect(page.getByRole("cell", { name: `Gear E2E ${stamp}` })).toBeVisible();
});

test("admin hanya bisa melihat role pengguna, staff tidak punya akses", async ({ browser }) => {
  const admin = await (await browser.newContext()).newPage();
  await login(admin, "admin");
  await admin.goto("/admin/users");
  await expect(admin.getByRole("table")).toBeVisible();
  await expect(admin.getByRole("table").getByRole("combobox")).toHaveCount(0);

  const staff = await (await browser.newContext()).newPage();
  await login(staff, "staff");
  await staff.goto("/admin/users");
  await expect(staff.getByText(/hanya untuk admin/i)).toBeVisible();
});

test("profil dapat diperbarui", async ({ page }) => {
  await login(page, "customer");
  await page.goto("/profile");
  await page.getByLabel("Nama").fill("Budi Pendaki");
  await page.getByRole("button", { name: "Simpan nama" }).click();
  await expect(page.getByText("Nama diperbarui.")).toBeVisible();
});

test("admin mengedit harga, mengarsipkan, lalu memulihkan alat", async ({ page }) => {
  const name = `Gear Arsip ${Date.now()}`;
  await login(page, "admin");
  await page.goto("/admin");

  // create
  await page.getByLabel("Kategori", { exact: true }).selectOption({ index: 1 });
  await page.getByLabel("Nama alat baru").fill(name);
  await page.getByLabel("Harga per hari baru").fill("15000");
  await page.getByLabel("Stok baru").fill("2");
  await page.getByRole("button", { name: "Tambah alat" }).click();
  const row = page.getByRole("row", { name: new RegExp(name) });
  await expect(row).toContainText("15.000");

  // edit price
  await page.getByRole("button", { name: `Edit ${name}` }).click();
  await page.getByLabel("Harga per hari (Rp)").fill("20000");
  await page.getByRole("button", { name: "Simpan perubahan" }).click();
  await expect(page.getByRole("row", { name: new RegExp(name) })).toContainText("20.000");

  // archive: leaves the active list, appears under "Diarsipkan"
  await page.getByRole("button", { name: `Arsipkan ${name}` }).click();
  await expect(page.getByRole("row", { name: new RegExp(name) })).toHaveCount(0);
  await page.getByRole("button", { name: "Diarsipkan", exact: true }).click();
  await expect(page.getByRole("row", { name: new RegExp(name) })).toContainText("Diarsipkan");

  // restore: back in the active list
  await page.getByRole("button", { name: `Pulihkan ${name}` }).click();
  await page.getByRole("button", { name: "Aktif", exact: true }).click();
  await expect(page.getByRole("row", { name: new RegExp(name) })).toContainText("Aktif");

  // leave the demo data clean
  await page.getByRole("button", { name: `Arsipkan ${name}` }).click();
});

test("staff boleh mengedit tetapi tidak melihat tombol arsip", async ({ page }) => {
  await login(page, "staff");
  await page.goto("/admin");
  await expect(page.getByRole("button", { name: /^Edit / }).first()).toBeVisible();
  await expect(page.getByRole("button", { name: /^Arsipkan / })).toHaveCount(0);
});

// 1x1 PNG; the browser downsizes and re-encodes it as JPEG before upload
const GEAR_PNG = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==", "base64");

test("staff menambah foto alat saat edit, foto tampil di katalog, lalu menghapusnya", async ({ page }) => {
  const name = `Foto Alat ${Date.now()}`;
  await login(page, "staff");
  await page.goto("/admin");

  await page.getByLabel("Kategori", { exact: true }).selectOption({ index: 1 });
  await page.getByLabel("Nama alat baru").fill(name);
  await page.getByLabel("Harga per hari baru").fill("25000");
  await page.getByLabel("Stok baru").fill("2");
  await page.getByRole("button", { name: "Tambah alat" }).click();
  await expect(page.getByRole("row", { name: new RegExp(name) })).toContainText("25.000");

  // belum ada foto: tombol "Unggah foto"
  await page.getByRole("button", { name: `Edit ${name}` }).click();
  await expect(page.getByRole("button", { name: "Unggah foto" })).toBeVisible();
  await page.getByTestId("gear-photo-input").setInputFiles({ name: "alat.png", mimeType: "image/png", buffer: GEAR_PNG });
  await expect(page.getByText("Foto alat diperbarui")).toBeVisible();
  await expect(page.getByRole("button", { name: "Ganti foto" })).toBeVisible();

  // foto tampil di katalog
  await page.goto(`/?q=${encodeURIComponent(name)}`);
  await expect(page.getByTestId("gear-grid").getByRole("img", { name })).toBeVisible();

  // hapus foto: kembali ke placeholder
  await page.goto("/admin");
  await page.getByRole("button", { name: `Edit ${name}` }).click();
  await page.getByRole("button", { name: "Hapus foto" }).click();
  await expect(page.getByText("Foto alat dihapus")).toBeVisible();
  await expect(page.getByRole("button", { name: "Unggah foto" })).toBeVisible();
});

test("file selain gambar ditolak saat mengunggah foto alat", async ({ page }) => {
  await login(page, "staff");
  await page.goto("/admin");
  await page.getByRole("button", { name: /^Edit / }).first().click();
  await page.getByTestId("gear-photo-input").setInputFiles({ name: "catatan.txt", mimeType: "text/plain", buffer: Buffer.from("bukan gambar") });
  await expect(page.getByRole("status").filter({ hasText: /JPG, PNG, atau WebP/ })).toBeVisible();
});
