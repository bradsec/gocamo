import { readFile } from "node:fs/promises";
import { test, expect } from "./fixtures.js";

async function open(page) {
  await page.goto("./");
  await expect(page.locator("#download")).toBeEnabled({ timeout: 15000 });
}

const colors = page => page.locator('li input[type=text]').evaluateAll(fields => fields.map(f => f.value));
const idle = page => expect(page.locator("figure")).toHaveAttribute("aria-busy", "false");

test("draws locally on load and fits the viewport", async ({ page, baseURL }) => {
  const errors = [];
  const outside = [];
  page.on("pageerror", error => errors.push(error.message));
  page.on("console", message => {
    if (message.type() === "error") errors.push(message.text());
  });
  page.on("request", request => {
    if (new URL(request.url()).origin !== new URL(baseURL).origin) outside.push(request.url());
  });
  await open(page);
  await expect(page.getByRole("img", { name: /1920 by 1080/ })).toBeVisible();
  expect(await page.locator("canvas").evaluate(canvas => {
    const pixels = canvas.getContext("2d").getImageData(0, 0, canvas.width, canvas.height);
    const words = new Uint32Array(pixels.data.buffer);
    return words[0] !== 0 && words.some(word => word !== words[0]);
  })).toBe(true);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  expect(errors).toEqual([]);
  expect(outside).toEqual([]);
});

test("every pattern draws with the same colors and the last rapid change wins", async ({ page }) => {
  await open(page);
  const initial = await colors(page);
  const labels = await page.locator("#pattern option").allTextContents();
  expect(labels).toHaveLength(13);
  for (const label of labels) {
    await page.selectOption("#pattern", { label });
    await idle(page);
    await expect(page.locator("#details")).toContainText(label);
    await expect(page.getByRole("alert")).toBeEmpty();
    expect(await colors(page)).toEqual(initial);
  }
  await page.evaluate(() => {
    const select = document.querySelector("#pattern");
    for (const value of ["leaf", "blob", "blocks"]) {
      select.value = value;
      select.dispatchEvent(new Event("change"));
      document.querySelector("#redraw").click();
    }
  });
  await idle(page);
  await expect(page.locator("#details")).toContainText("Blocks");
});

test("keyboard randomization changes palette and pattern but keeps size", async ({ page }) => {
  await open(page);
  await page.selectOption("#size", "1080x1080");
  await idle(page);
  const name = await page.locator("#name").textContent();
  const pattern = await page.inputValue("#pattern");
  await page.locator("#random").press("Enter");
  await idle(page);
  await expect(page.locator("#random")).toBeFocused();
  await expect(page.locator("#name")).not.toHaveText(name);
  await expect(page.locator("#pattern")).not.toHaveValue(pattern);
  await expect(page.locator("#details")).toContainText("1080 × 1080");
  await page.keyboard.press("Tab");
  await expect(page.locator("#redraw")).toBeFocused();
});

test("custom colors accept shorthand, move and stay within limits", async ({ page }) => {
  await open(page);
  const fields = page.locator("li input[type=text]");
  await fields.first().fill("#12xz");
  await expect(fields.first()).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByRole("alert")).toContainText("hex");
  await fields.first().fill("abc");
  await expect(page.locator("#name")).toHaveText("Custom colors");
  await expect(page.locator("input:checked")).toHaveCount(0);
  await expect(page.locator("li input[type=color]").first()).toHaveValue("#aabbcc");
  await page.getByRole("button", { name: "Move color 1 down" }).click();
  await expect(fields.nth(1)).toHaveValue("abc");
  await page.getByRole("button", { name: "Move color 2 up" }).click();
  await expect(fields.first()).toHaveValue("abc");
  for (let n = await fields.count(); n < 12; n++) await page.click("#add");
  await expect(page.locator("#add")).toBeDisabled();
  await expect(fields.last()).toBeFocused();
  const remove = page.getByRole("button", { name: "Remove color 1", exact: true });
  for (let n = 12; n > 2; n--) await remove.click();
  await expect(remove).toBeDisabled();
  await expect(page.locator("#add")).toBeFocused();
  await expect(fields).toHaveCount(2);
  await idle(page);
  await expect(page.getByRole("alert")).toBeEmpty();
});

test("validates custom size, reports adjusted blocks and saves the displayed PNG", async ({ page }) => {
  await open(page);
  await page.selectOption("#size", "custom");
  const width = page.getByLabel("Width");
  await width.fill("2561");
  await expect(width).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByRole("alert")).toContainText("2560");
  await width.fill("1000");
  await page.getByLabel("Height").fill("775");
  await expect(page.locator("#note")).toHaveText("Block size 5 used, so whole blocks fit 1000 × 775.");
  const palette = await page.locator("input:checked").inputValue();
  const pattern = await page.inputValue("#pattern");
  const pending = page.waitForEvent("download");
  await page.click("#download");
  await page.click("#random");
  const file = await pending;
  expect(file.suggestedFilename()).toBe(`gocamo_${palette}_${pattern}_w1000x775.png`);
  const png = await readFile(await file.path());
  expect(png.toString("ascii", 12, 16)).toBe("IHDR");
  expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([1000, 775]);
});

test("Redraw recovers from a failed wasm load", async ({ page }) => {
  await page.route("**/gocamo.wasm", route => route.fulfill({ status: 503 }), { times: 1 });
  await page.goto("./");
  await expect(page.getByRole("alert")).toContainText("Redraw");
  await page.click("#redraw");
  await expect(page.locator("#download")).toBeEnabled();
  await expect(page.getByRole("alert")).toBeEmpty();
});

test("missing palettes leave a usable drawing", async ({ page }) => {
  await page.route("**/colors.json", route => route.fulfill({ status: 404 }));
  await open(page);
  await expect(page.locator("#warning")).toContainText("could not be loaded");
  expect(await colors(page)).toEqual(["#5a6b3c", "#d4c5a7", "#4a3f2a", "#2d362a"]);
});

test("the chosen theme survives a reload", async ({ page }) => {
  await open(page);
  await page.getByRole("button", { name: "Dark theme" }).click();
  await page.reload();
  await expect(page.getByRole("button", { name: "Light theme" })).toBeVisible();
  await expect(page.locator("body")).toHaveCSS("background-color", "rgb(22, 22, 22)");
});
