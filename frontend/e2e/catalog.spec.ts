import { expect, test } from "@playwright/test";
import { login } from "./helpers";

test.describe("Katalog: cari, filter, paginasi", () => {
  // katalog hanya terbuka setelah masuk
  test.beforeEach(async ({ page }) => { await login(page, "customer"); });

  test("beranda menampilkan alat seed", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByRole("heading", { level: 1 })).toContainText(/sewa alat outdoor/i);
    await expect(page.getByTestId("gear-grid").getByRole("link").first()).toBeVisible();
  });

  test("pencarian mempersempit hasil", async ({ page }) => {
    await page.goto("/");
    await page.getByLabel("Cari alat").fill("tenda");
    await page.getByRole("button", { name: "Cari" }).click();
    const cards = page.getByTestId("gear-grid").getByRole("link");
    await expect(cards).toHaveCount(2);
    await expect(cards.first()).toContainText(/tenda/i);
  });

  test("filter kategori", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("link", { name: "Tidur" }).click();
    await expect(page.getByTestId("gear-grid").getByRole("link")).toHaveCount(3);
  });

  test("paginasi: halaman 2 berisi sisa alat", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByTestId("gear-grid").getByRole("link")).toHaveCount(9);
    await page.getByRole("link", { name: /Berikutnya/ }).click();
    await expect(page).toHaveURL(/page=2/);
    await expect(page.getByTestId("gear-grid").getByRole("link").first()).toBeVisible();
  });

  test("detail alat menampilkan ketersediaan", async ({ page }) => {
    await page.goto("/");
    await page.getByTestId("gear-grid").getByRole("link").first().click();
    await expect(page.getByTestId("availability")).toContainText(/Tersedia/);
  });
});
