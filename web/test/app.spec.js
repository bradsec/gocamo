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
  await width.fill("3841");
  await expect(page.locator("#download")).toBeDisabled();
  await expect(width).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByRole("alert")).toContainText("3840");
  await width.fill("3840");
  await page.getByLabel("Height").fill("2161");
  await expect(page.getByRole("alert")).toContainText("8,294,400");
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

test("zoom changes the view and Fit restores it", async ({ page }) => {
  await open(page);
  const canvas = page.locator("canvas");
  const width = async () => (await canvas.boundingBox()).width;
  const initial = await width();
  await page.click("#actual");
  expect(await width()).toBe(1920);
  for (const [index, level] of [125, 150, 175, 150, 125, 100].entries()) {
    await page.click(index < 3 ? "#plus" : "#minus");
    await expect(page.locator("#scale")).toHaveText(level + "%");
  }
  expect(await width()).toBe(1920);
  await canvas.hover();
  await page.mouse.wheel(0, -120);
  await expect.poll(width).toBeGreaterThan(1920);
  await page.click("#fit");
  expect(await width()).toBeCloseTo(initial, 1);
});

test("shares the full PNG from a user gesture", async ({ page }) => {
  await page.addInitScript(() => {
    window.encodes = 0;
    const send = Worker.prototype.postMessage;
    Worker.prototype.postMessage = function (message, ...args) {
      if (message.pixels) window.encodes++;
      return send.call(this, message, ...args);
    };
    navigator.canShare = data => data.files[0].type === "image/png";
    navigator.share = async ({ files: [file] }) => {
      const active = navigator.userActivation.isActive;
      const image = await createImageBitmap(file);
      window.shared = [active, file.type, image.width, image.height];
    };
  });
  await open(page);
  await page.click("#share");
  const pending = page.waitForEvent("download");
  await page.click("#download");
  await pending;
  expect(await page.evaluate(() => window.encodes)).toBe(1);
  await page.selectOption("#size", "custom");
  await page.getByLabel("Width").fill("0");
  await expect(page.locator("#share")).toBeDisabled();
  await expect.poll(() => page.evaluate(() => window.shared)).toEqual([true, "image/png", 1920, 1080]);
});

test("phone pinch zooms the image and the preview stays above lower controls", async ({ page }, info) => {
  if (info.project.name !== "phone") return;
  await open(page);
  const stage = page.locator(".stage");
  const box = await stage.boundingBox();
  const y = box.y + box.height / 2;
  const client = await page.context().newCDPSession(page);
  const touch = (type, offset) => client.send("Input.dispatchTouchEvent", {
    type, touchPoints: offset ? [{ x: 160 - offset, y }, { x: 160 + offset, y }] : [],
  });
  await touch("touchStart", 35);
  for (const distance of [50, 70, 90]) await touch("touchMove", distance);
  await touch("touchEnd");
  expect((await page.locator("canvas").boundingBox()).width).toBeGreaterThan(box.width * 2);
  expect(await page.evaluate(() => visualViewport.scale)).toBe(1);
  await page.locator("#size").scrollIntoViewIfNeeded();
  expect((await stage.boundingBox()).y).toBe(0);
  expect((await page.locator("#size").boundingBox()).y).toBeGreaterThanOrEqual(box.height);
});

test("slow 4K wallpaper shows a busy overlay and downloads at full resolution", async ({ page }) => {
  await open(page);
  await page.selectOption("#pattern", "blocks");
  await idle(page);
  await page.evaluate(() => {
    const send = Worker.prototype.postMessage;
    Worker.prototype.postMessage = function (message, ...args) {
      if (message.width === 3840 && message.pattern) {
        window.resumeRender = () => send.call(this, message, ...args);
      } else {
        send.call(this, message, ...args);
      }
    };
  });
  await page.selectOption("#size", "3840x2160");
  await expect(page.locator("#drawing")).toBeVisible();
  await expect(page.locator("#download")).toBeDisabled();
  await page.evaluate(() => window.resumeRender());
  await idle(page);
  await expect(page.locator("#drawing")).toBeHidden();
  await expect(page.locator("#details")).toContainText("3840 × 2160");
  const pending = page.waitForEvent("download");
  await page.click("#download");
  const png = await readFile(await (await pending).path());
  expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([3840, 2160]);
});

test("Fit never enlarges a wallpaper on a large desktop", async ({ page }) => {
  await page.setViewportSize({ width: 2560, height: 1440 });
  await open(page);
  await expect(page.locator("#scale")).toHaveText("100%");
  await page.click("#plus");
  await expect(page.locator("#scale")).toHaveText("125%");
  await page.click("#fit");
  expect((await page.locator("canvas").boundingBox()).width).toBe(1920);
});

test("mobile preview adapts to portrait, collapses and keeps actions reachable", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await open(page);
  const stage = page.locator(".stage");
  const initial = await stage.boundingBox();
  await page.selectOption("#pattern", "blocks");
  await page.selectOption("#size", "1320x2868");
  await idle(page);
  expect((await stage.boundingBox()).height).toBeGreaterThan(initial.height);
  await page.locator("#size").scrollIntoViewIfNeeded();
  await expect(page.locator("#random")).toBeInViewport();
  await page.click("#collapse");
  await expect(page.locator("#viewport")).toBeHidden();
  await expect(page.locator("#collapse")).toHaveAttribute("aria-expanded", "false");
  await page.click("#collapse");
  await expect(page.locator("#viewport")).toBeVisible();
  await page.setViewportSize({ width: 640, height: 320 });
  await page.locator("#size").scrollIntoViewIfNeeded();
  await expect(page.locator("#download")).toBeInViewport();
  await expect(page.locator("#size")).toBeInViewport();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(640);
});

test("a failed PNG encode can be retried without redrawing", async ({ page }) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, "share", { value: undefined });
    const send = Worker.prototype.postMessage;
    Worker.prototype.postMessage = function (message, ...args) {
      if (message.pixels) {
        Worker.prototype.postMessage = send;
        return send.call(this, { ...message, width: 0 }, ...args);
      }
      return send.call(this, message, ...args);
    };
  });
  await open(page);
  await page.click("#download");
  await expect(page.getByRole("alert")).not.toBeEmpty();
  const pending = page.waitForEvent("download");
  await page.click("#download");
  const png = await readFile(await (await pending).path());
  expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([1920, 1080]);
  await expect(page.getByRole("alert")).toBeEmpty();
});
