import { expect, test } from "@playwright/test";
import { login } from "./helpers";

// 1x1 PNG used as a review photo
const PNG = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==", "base64");

test("alur penyewaan lengkap: pesan → setujui → bayar → serahkan → kembali → ulas", async ({ browser }) => {
  const customer = await (await browser.newContext()).newPage();
  const staff = await (await browser.newContext()).newPage();

  // customer books a sleeping mat
  await login(customer, "customer");
  await customer.goto("/?q=Matras");
  await customer.getByTestId("gear-grid").getByRole("link").first().click();
  await customer.getByRole("button", { name: "Tambah ke keranjang" }).click();
  await customer.getByRole("link", { name: "Lihat keranjang" }).click();
  await customer.getByRole("button", { name: "Ajukan penyewaan" }).click();
  await expect(customer.getByText("Menunggu persetujuan")).toBeVisible();
  const url = customer.url();

  // staff approves
  await login(staff, "staff");
  await staff.goto(url);
  await staff.getByRole("button", { name: "Setujui" }).click();
  await expect(staff.getByText("Disetujui").first()).toBeVisible();

  // customer pays (sandbox)
  await customer.reload();
  await customer.getByRole("button", { name: /Bayar/ }).click();
  await expect(customer.getByText(/Pembayaran: paid/)).toBeVisible();

  // staff hands over and receives the gear back
  await staff.reload();
  await staff.getByRole("button", { name: "Serahkan alat" }).click();
  await expect(staff.getByText("Sedang dipinjam").first()).toBeVisible();
  await staff.getByRole("button", { name: "Terima pengembalian" }).click();
  await expect(staff.getByText("Dikembalikan").first()).toBeVisible();

  // customer can now review the gear
  await customer.goto("/?q=Matras");
  await customer.getByTestId("gear-grid").getByRole("link").first().click();
  await customer.getByLabel("Rating").selectOption("5");
  await customer.getByPlaceholder("Bagaimana pengalamanmu?").fill("Matras nyaman, sangat membantu.");
  await customer.getByTestId("review-photo-input").setInputFiles({ name: "matras.png", mimeType: "image/png", buffer: PNG });
  await expect(customer.getByAltText("Pratinjau foto 1")).toBeVisible();
  await customer.getByRole("button", { name: "Kirim ulasan" }).click();
  await expect(customer.getByText("Terima kasih atas ulasanmu!")).toBeVisible();

  // the photo is saved with the review, shown to everyone, and can be opened and removed by the author
  const photo = customer.locator("img[src*='/reviews/'][src*='/images/']");
  await expect(photo.first()).toBeVisible();
  await customer.reload();
  await expect(photo.first()).toBeVisible();
  await customer.getByRole("button", { name: /Lihat foto 1/ }).click();
  await expect(customer.getByRole("dialog", { name: "Foto ulasan" })).toBeVisible();
  await customer.keyboard.press("Escape");
  await expect(customer.getByRole("dialog", { name: "Foto ulasan" })).toBeHidden();
  await customer.getByRole("button", { name: "Hapus foto 1" }).click();
  await expect(photo).toHaveCount(0);
});

test("foto ulasan dengan format salah ditolak", async ({ page }) => {
  await login(page, "customer");
  await page.goto("/?q=Matras");
  await page.getByTestId("gear-grid").getByRole("link").first().click();
  await page.getByTestId("review-photo-input").setInputFiles({ name: "catatan.txt", mimeType: "text/plain", buffer: Buffer.from("halo") });
  await expect(page.getByRole("alert")).toContainText(/JPG, PNG, atau WebP/);
  await expect(page.getByAltText("Pratinjau foto 1")).toHaveCount(0);
});

test("customer dapat membatalkan sewa yang masih menunggu", async ({ page }) => {
  await login(page, "customer");
  await page.goto("/?q=Headlamp");
  await page.getByTestId("gear-grid").getByRole("link").first().click();
  await page.getByRole("button", { name: "Tambah ke keranjang" }).click();
  await page.getByRole("link", { name: "Lihat keranjang" }).click();
  await page.getByRole("button", { name: "Ajukan penyewaan" }).click();
  await page.getByRole("button", { name: "Batalkan" }).click();
  await expect(page.getByText("Dibatalkan").first()).toBeVisible();
});

test("reservasi dengan jam ambil dan catatan, bayar QRIS, lalu dikonfirmasi petugas", async ({ browser }) => {
  const customer = await (await browser.newContext()).newPage();
  const staff = await (await browser.newContext()).newPage();

  await login(customer, "customer");
  await customer.goto("/?q=Hammock");
  await customer.getByTestId("gear-grid").getByRole("link").first().click();
  await customer.getByRole("button", { name: "Tambah ke keranjang" }).click();
  await customer.getByRole("link", { name: "Lihat keranjang" }).click();
  await customer.getByLabel("Jam ambil di gudang").selectOption("10:30");
  await customer.getByLabel(/Catatan untuk petugas/).fill("Tolong siapkan strap tambahan");
  await customer.getByRole("button", { name: "Ajukan penyewaan" }).click();
  await expect(customer.getByText("Menunggu persetujuan")).toBeVisible();
  await expect(customer.getByText("Tolong siapkan strap tambahan")).toBeVisible();
  await expect(customer.getByText("10:30").first()).toBeVisible();
  const url = customer.url();

  await login(staff, "staff");
  await staff.goto(url);
  await staff.getByRole("button", { name: "Setujui" }).click();
  await expect(staff.getByText("Disetujui").first()).toBeVisible();

  // customer pays with QRIS: a QR code appears and the payment stays pending
  await customer.reload();
  await expect(customer.getByText(/Bayar sebelum/)).toBeVisible();
  await customer.getByLabel("Metode pembayaran").selectOption("qris");
  await customer.getByRole("button", { name: "Bayar dengan QRIS" }).click();
  await expect(customer.getByTestId("qris-qr")).toBeVisible();
  await expect(customer.getByText(/Pembayaran: pending via qris/)).toBeVisible();

  // staff confirms the money arrived; only then can the gear be handed over
  await staff.reload();
  await staff.getByRole("button", { name: "Konfirmasi pembayaran QRIS" }).click();
  await expect(staff.getByText(/Pembayaran: paid via qris/)).toBeVisible();
  await staff.getByRole("button", { name: "Serahkan alat" }).click();
  await expect(staff.getByText("Sedang dipinjam").first()).toBeVisible();
});
