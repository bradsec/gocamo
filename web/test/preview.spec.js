import { test, expect } from "./fixtures.js";

test.beforeEach(async ({ page }) => {
  await page.goto("./");
  await expect(page.locator("#download")).toBeEnabled();
});

test("zooming out to Fit releases the wheel and tracks viewport changes", async ({ page }) => {
  await page.click("#plus");
  await page.click("#minus");
  const viewport = page.locator("#viewport");
  await expect(page.locator("#fit")).toHaveAttribute("aria-pressed", "true");
  expect(await viewport.evaluate(element =>
    element.dispatchEvent(new WheelEvent("wheel", { deltaY: 100, cancelable: true }))
  )).toBe(true);
  const width = async () => (await page.locator("figure canvas").boundingBox()).width;
  const initial = await width();
  const { width: w, height } = page.viewportSize();
  await page.setViewportSize({ width: w + 240, height: height + 200 });
  await expect.poll(width).toBeGreaterThan(initial);
});

test("double click or tap toggles actual size and Fit", async ({ page }, info) => {
  const viewport = page.locator("#viewport");
  const toggle = async () => {
    if (info.project.name !== "phone") return viewport.dblclick();
    await viewport.tap();
    await viewport.tap();
  };
  await toggle();
  await expect(page.locator("#actual")).toHaveAttribute("aria-pressed", "true");
  await expect(viewport).toHaveClass(/pan/);
  await toggle();
  await expect(page.locator("#fit")).toHaveAttribute("aria-pressed", "true");
  await expect(viewport).not.toHaveClass(/pan/);
});

test("fullscreen preview restores the previous zoom and pan on either exit", async ({ page }) => {
  const button = page.locator("#fullscreen");
  if (!await page.evaluate(() => document.fullscreenEnabled)) {
    await expect(button).toBeHidden();
    return;
  }
  await page.click("#actual");
  const viewport = page.locator("#viewport");
  await viewport.evaluate(element => element.scrollTo(120, 80));
  for (const escape of [false, true]) {
    await button.click();
    await expect(button).toHaveAccessibleName("Exit fullscreen");
    await expect(page.locator("#fit")).toHaveAttribute("aria-pressed", "true");
    await page.click("#plus");
    if (escape) await page.keyboard.press("Escape");
    else await button.click();
    await expect(button).toHaveAccessibleName("Fullscreen preview");
    await expect(page.locator("#scale")).toHaveText("100%");
    await expect.poll(() => viewport.evaluate(el => [el.scrollLeft, el.scrollTop])).toEqual([120, 80]);
  }
});
