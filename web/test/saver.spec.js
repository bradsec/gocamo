import { test, expect } from "./fixtures.js";

test("screensaver rotates independently and releases its worker on exit", async ({ page }, info) => {
  await page.goto("./");
  await expect(page.locator("#download")).toBeEnabled();
  const button = page.locator("#saver");
  if (info.project.name === "phone" || !await page.evaluate(() => document.fullscreenEnabled)) {
    await expect(button).toBeHidden();
    return;
  }

  const preview = () => page.locator("figure canvas").evaluate(canvas => canvas.toDataURL());
  const original = await preview();
  const workers = page.workers().length;
  await page.locator("#interval").selectOption("10");
  await page.locator("#interval").selectOption("5");
  await page.evaluate(() => {
    window.renderStarts = [];
    const send = Worker.prototype.postMessage;
    Worker.prototype.postMessage = function (message, ...args) {
      if (message.pattern) window.renderStarts.push(performance.now());
      return send.call(this, message, ...args);
    };
  });
  await button.click();
  const screen = page.locator(":fullscreen canvas");
  await expect(screen).toBeVisible();
  await expect.poll(() => screen.evaluate(canvas => canvas.getContext("2d").getImageData(0, 0, 1, 1).data[3])).toBe(255);
  expect(await page.evaluate(() => window.renderStarts.length)).toBe(2);
  const first = await screen.evaluate(canvas => canvas.toDataURL());
  await expect.poll(() => screen.evaluate((canvas, previous) => canvas.toDataURL() !== previous, first)).toBe(true);
  const starts = await page.evaluate(() => window.renderStarts);
  expect(starts[2] - starts[1]).toBeGreaterThanOrEqual(4990);
  await screen.click();
  await expect(page.locator("canvas")).toHaveCount(1);
  await expect.poll(() => page.workers().length).toBe(workers);
  await button.click();
  await expect(screen).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.locator("canvas")).toHaveCount(1);
  await expect.poll(() => page.workers().length).toBe(workers);
  expect(await preview()).toBe(original);
});

test("denied fullscreen leaves the editor usable", async ({ page }, info) => {
  if (info.project.name === "phone") return;
  await page.goto("./");
  await expect(page.locator("#download")).toBeEnabled();
  if (!await page.evaluate(() => document.fullscreenEnabled)) return;
  await page.evaluate(() => {
    Element.prototype.requestFullscreen = () => Promise.reject(new TypeError("Denied"));
  });
  await page.locator("#saver").click();
  await expect(page.locator("#problem")).toHaveText("Could not enter fullscreen.");
  await expect(page.locator("canvas")).toHaveCount(1);
  await expect(page.locator("#download")).toBeEnabled();
});

test("screensaver hides hints and supports manual playback while paused", async ({ page }, info) => {
  if (info.project.name === "phone") return;
  await page.goto("./");
  await expect(page.locator("#download")).toBeEnabled();
  if (!await page.evaluate(() => document.fullscreenEnabled)) return;
  await page.clock.install();
  await page.locator("#interval").selectOption("5");
  await page.locator("#saver").click();
  const canvas = page.locator(":fullscreen canvas");
  const hint = page.locator(":fullscreen .saver-hint");
  await expect(canvas).toHaveAccessibleName(/.+ · .+/);
  await page.mouse.move(50, 50);
  await expect(hint).toContainText("Space to pause");
  await page.keyboard.press("Space");
  await expect(hint).toContainText("Space to resume");
  const first = await canvas.getAttribute("aria-label");
  await page.clock.fastForward(6000);
  await expect(hint).toBeHidden();
  await expect(canvas).toHaveCSS("cursor", "none");
  await expect(canvas).toHaveAccessibleName(first);
  await page.keyboard.press("ArrowRight");
  await expect(canvas).not.toHaveAccessibleName(first);
  await expect(hint).toContainText("Space to resume");
  const second = await canvas.getAttribute("aria-label");
  await page.keyboard.press("Space");
  await page.clock.fastForward(5100);
  await expect(canvas).not.toHaveAccessibleName(second);
  await page.keyboard.press("Escape");
  await expect(page.locator("#saver")).toBeFocused();
});
