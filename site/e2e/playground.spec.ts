import { expect, test } from "@playwright/test";

test("opens with the default example audited", async ({ page }) => {
  await page.goto("/playground");
  await expect(page.locator("#engine")).toContainText("running open-door/");
  await expect(page.locator("#score")).toHaveText(/^\d+$/);
  await expect(page.locator('[data-check="text-without-js"] .status')).toHaveText("pass");
  await expect(page.locator('[data-check="robots-answer-engines"] .status')).toHaveText("pass");
});

test("audits edited input", async ({ page }) => {
  await page.goto("/playground");
  await expect(page.locator("#score")).toHaveText(/^\d+$/);
  const before = Number(await page.locator("#score").textContent());
  await page
    .locator("#html")
    .fill(
      '<!doctype html><html><head><title>App</title></head><body><div id="root"></div><script src="/app.js"></script></body></html>',
    );
  await page.locator("#robots").fill("User-agent: *\nDisallow: /\n");
  await page.getByRole("button", { name: "Audit" }).click();
  await expect(page.locator('[data-check="text-without-js"] .status')).toHaveText("fail");
  await expect(page.locator('[data-check="robots-answer-engines"] .status')).toHaveText("fail");
  expect(Number(await page.locator("#score").textContent())).toBeLessThan(before);
});

test("shows a readable error and works by keyboard", async ({ page }) => {
  await page.goto("/playground");
  await expect(page.locator("#score")).toBeVisible();
  await page.locator("#html").fill("");
  await page.locator("#html").focus();
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("button", { name: "Audit" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("alert")).toHaveText("paste the HTML of a page");
});

test("switches presets", async ({ page }) => {
  await page.goto("/playground");
  await page.getByRole("button", { name: "JavaScript-only shell" }).click();
  await expect(page.locator('[data-check="text-without-js"] .status')).toHaveText("fail");
  await page.getByRole("button", { name: "Live URL" }).click();
  await expect(page.locator("#url")).toHaveValue("https://example.com/");
});

test("has no sideways scroll", async ({ page }) => {
  await page.goto("/playground");
  await expect(page.locator("#score")).toBeVisible();
  const overflow = await page.evaluate<number>(
    "document.documentElement.scrollWidth - document.documentElement.clientWidth",
  );
  expect(overflow).toBeLessThanOrEqual(0);
});

test.describe("live site", () => {
  test.skip(!process.env.BASE_URL, "needs the deployed fetch endpoint");

  test("audits a live URL", async ({ page }) => {
    await page.goto("/playground");
    await expect(page.locator("#score")).toBeVisible();
    await page.getByRole("button", { name: "Live URL" }).click();
    await page.getByRole("button", { name: "Audit" }).click();
    await expect(page.locator("#result")).toContainText("https://example.com/");
    await expect(page.locator('[data-check="page-access"] .status')).toHaveText("pass");
  });

  test("refuses a private address", async ({ page }) => {
    await page.goto("/playground");
    await expect(page.locator("#score")).toBeVisible();
    await page.getByRole("radio", { name: "A live URL" }).check();
    await page.locator("#url").fill("http://169.254.169.254/latest/meta-data/");
    await page.getByRole("button", { name: "Audit" }).click();
    await expect(page.getByRole("alert")).toContainText("private or internal");
  });
});
