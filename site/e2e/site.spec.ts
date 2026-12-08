import { expect, test } from "@playwright/test";

// The pages share one header, one dark-by-default theme with an icon switch, and
// one set of edges and gaps.
interface Measured {
  brand: number;
  offEdge: number[];
  gaps: number[];
  heads: number[];
  overflow: number;
  tables: number[];
}

for (const path of ["/", "/playground", "/404", "/reports/spa-shell.html", "/reports/site.html"]) {
  test(`${path} is dark by default and remembers the light theme`, async ({ page }) => {
    await page.goto(path);
    const html = page.locator("html");
    await expect(html).not.toHaveAttribute("data-theme", "light");
    const toggle = page.getByRole("button", { name: "Light theme" });
    await expect(toggle).toHaveText("");
    await toggle.click();
    await expect(html).toHaveAttribute("data-theme", "light");
    await page.reload();
    await expect(html).toHaveAttribute("data-theme", "light");
  });

  test(`${path} keeps content on one left edge with an even rhythm`, async ({ page }) => {
    await page.goto(path);
    // Runs in the page; a string, because this project's TypeScript has no DOM types.
    const m = await page.evaluate<Measured>(`(() => {
      const box = (el) => el.getBoundingClientRect();
      const main = document.querySelector("main.wrap");
      const left = box(main).left + parseFloat(getComputedStyle(main).paddingLeft);
      const offEdge = [...document.querySelectorAll("main > .section > *, .head > *")]
        .filter((el) => !el.closest(".play"))
        .map((el) => box(el).left - left)
        .filter((d) => Math.abs(d) > 0.5);
      const sections = [...document.querySelectorAll("main > .section")];
      const gaps = sections.slice(1).map((s, i) => Math.round(box(s).top - box(sections[i]).bottom));
      const heads = [...document.querySelectorAll("main > .section > .head")].map((h) =>
        Math.round(box(h.children[1]).top - box(h.children[0]).bottom));
      const overflow = document.documentElement.scrollWidth - document.documentElement.clientWidth;
      const tables = [...document.querySelectorAll(".block table")].map((t) => t.scrollWidth - t.parentElement.clientWidth);
      return { brand: box(document.querySelector(".brand")).left - left, offEdge, gaps, heads, overflow, tables };
    })()`);
    expect(m.brand).toBeCloseTo(0, 0);
    expect(m.offEdge).toEqual([]);
    for (const gap of m.gaps) expect(gap).toBe(88);
    for (const gap of m.heads) expect(gap).toBe(12);
    expect(m.overflow).toBeLessThanOrEqual(0);
    // A table fits its block, so no column hides behind a sideways scroll.
    for (const extra of m.tables) expect(extra).toBeLessThanOrEqual(0);
  });
}

test("the demo can be paused and played again", async ({ page }) => {
  await page.goto("/");
  const pause = page.getByRole("button", { name: "Pause the demo" });
  await pause.click();
  await expect(page.locator("#demo")).toHaveAttribute("src", "/demo.png");
  await page.getByRole("button", { name: "Play the demo" }).click();
  await expect(page.locator("#demo")).toHaveAttribute("src", "/demo.gif");
});

test("the demo stays still under reduced motion", async ({ browser }) => {
  const context = await browser.newContext({ reducedMotion: "reduce" });
  const page = await context.newPage();
  await page.goto(process.env.BASE_URL ? `${process.env.BASE_URL}/` : "http://127.0.0.1:8099/");
  await expect(page.locator("#demo")).toHaveAttribute("src", "/demo.png");
  await context.close();
});
