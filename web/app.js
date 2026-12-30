import { Engine } from "./engine.js";
import { refreshPreview } from "./preview.js";
import { setupSaver } from "./saver.js";

const $ = selector => document.querySelector(selector);
const renderer = new Engine();
const share = $("#share");
const canvas = $("canvas");
const pattern = $("#pattern");
const size = $("#size");
const dimensions = [...$("#custom").querySelectorAll("input")];
const list = $("#palettes");
const rows = $("ol");
const download = $("#download");
const alert = $('[role="alert"]');
const fallback = { name: "woodland", colors: ["#5a6b3c", "#d4c5a7", "#4a3f2a", "#2d362a"] };
let palettes, palette, picture, debounce, indicator;
let revision = 0;

function showTheme() {
  const dark = document.documentElement.dataset.theme
    ? document.documentElement.dataset.theme === "dark"
    : matchMedia("(prefers-color-scheme: dark)").matches;
  $("#theme").textContent = dark ? "Light theme" : "Dark theme";
  return dark;
}
try {
  const saved = localStorage.getItem("theme");
  if (saved) document.documentElement.dataset.theme = saved;
} catch { /* storage can be blocked, and the system theme still applies */ }
showTheme();
$("#theme").onclick = () => {
  const theme = showTheme() ? "light" : "dark";
  document.documentElement.dataset.theme = theme;
  showTheme();
  try { localStorage.setItem("theme", theme); } catch { /* see above */ }
};

function display(name) {
  return name[0].toUpperCase() + name.slice(1).replaceAll("_", " ");
}

function strip(element, colors) {
  element.replaceChildren(...colors.map(color => {
    const swatch = document.createElement("span");
    swatch.style.backgroundColor = color;
    return swatch;
  }));
}

async function loadPalettes() {
  try {
    const response = await fetch("colors.json");
    if (!response.ok) throw new Error();
    const data = await response.json();
    const valid = data.filter(p => typeof p?.name === "string" && /^[a-z0-9_-]{1,80}$/.test(p.name)
      && Array.isArray(p.colors) && p.colors.length >= 2 && p.colors.length <= 12
      && p.colors.every(c => typeof c === "string" && /^#[a-f0-9]{6}$/i.test(c)));
    if (valid.length) return valid;
  } catch {
    // The built-in palette also works offline.
  }
  $("#warning").textContent = "Palettes could not be loaded. Using Woodland.";
  return [fallback];
}

function choose(item) {
  palette = item;
  const radio = list.children[palettes.indexOf(item)].firstElementChild;
  radio.checked = true;
  const first = list.children[Math.max(0, palettes.indexOf(item) - 2)];
  list.scrollTop = first.offsetTop;
  rows.replaceChildren(...item.colors.map(colorRow));
  updateRows();
  request();
}

function different(items, current) {
  const others = items.filter(item => item !== current);
  return others[Math.floor(Math.random() * others.length)] ?? current;
}

function randomize() {
  pattern.value = different([...pattern.options].map(option => option.value), pattern.value);
  choose(different(palettes, palette));
}

function edited(delay = 0) {
  palette = null;
  const checked = list.querySelector(":checked");
  if (checked) checked.checked = false;
  request(delay);
}

function hex(value) {
  const digits = value.trim().replace(/^#/, "");
  if (/^[a-f0-9]{6}$/i.test(digits)) return "#" + digits;
  if (/^[a-f0-9]{3}$/i.test(digits)) return "#" + digits.replace(/./g, "$&$&");
}

function colorRow(color) {
  const row = $("template").content.firstElementChild.cloneNode(true);
  const [picker, field, up, down, remove] = row.children;
  picker.value = field.value = color;
  picker.oninput = () => {
    field.value = picker.value;
    edited(200);
  };
  field.oninput = () => {
    const value = hex(field.value);
    if (value) picker.value = value;
    edited(200);
  };
  up.onclick = () => {
    row.after(row.previousElementSibling);
    updateRows();
    if (up.disabled) down.focus();
    edited();
  };
  down.onclick = () => {
    row.before(row.nextElementSibling);
    updateRows();
    if (down.disabled) up.focus();
    edited();
  };
  remove.onclick = () => {
    const next = row.nextElementSibling ?? row.previousElementSibling;
    row.remove();
    updateRows();
    (next.lastElementChild.disabled ? $("#add") : next.lastElementChild).focus();
    edited();
  };
  return row;
}

function updateRows() {
  const count = rows.children.length;
  [...rows.children].forEach((row, i) => {
    const n = i + 1;
    const [picker, field, up, down, remove] = row.children;
    picker.ariaLabel = `Color ${n}`;
    field.ariaLabel = `Color ${n} hex`;
    up.ariaLabel = `Move color ${n} up`;
    down.ariaLabel = `Move color ${n} down`;
    remove.ariaLabel = `Remove color ${n}`;
    up.disabled = n === 1;
    down.disabled = n === count;
    remove.disabled = count === 2;
  });
  $("#add").disabled = count === 12;
}

function invalid(input, bad) {
  input.setAttribute("aria-invalid", String(bad));
  if (bad) input.setAttribute("aria-describedby", "problem");
  else input.removeAttribute("aria-describedby");
  return bad;
}

function request(delay = 0) {
  const id = ++revision;
  download.disabled = share.disabled = true;
  if (picture && !picture.downloading) picture.encoder.stop();
  picture = null;
  clearTimeout(debounce);
  clearTimeout(indicator);
  const custom = size.value === "custom";
  $("#custom").hidden = !custom;
  const [width, height] = custom ? dimensions.map(input => input.valueAsNumber) : size.value.split("x").map(Number);
  const tooLarge = width * height > 3840 * 2160;
  const badSize = dimensions.map(input => invalid(input, custom && (tooLarge || !input.validity.valid))).includes(true);
  const colors = [...rows.children].map(row => {
    const field = row.children[1];
    const value = hex(field.value);
    invalid(field, !value);
    return value;
  });
  const badColor = colors.includes(undefined);
  if (badColor || badSize) {
    alert.textContent = [badColor && "Enter 3 or 6 hex digits, with or without #.",
      badSize && (tooLarge ? "Choose a size up to 8,294,400 pixels in total."
        : "Enter whole numbers from 64 to 3840 for width and height.")].filter(Boolean).join(" ");
    finish();
    return;
  }
  const settings = { colors, pattern: pattern.value, width, height,
    blockSize: $("#block").valueAsNumber, ratios: $("#amounts").value };
  $("figure").ariaBusy = "true";
  indicator = setTimeout(() => $("#drawing").hidden = false, delay + 350);
  const render = () => draw(id, settings, palette?.name ?? "custom_colors", pattern.selectedOptions[0].text);
  if (delay) debounce = setTimeout(render, delay);
  else render();
}

function finish() {
  clearTimeout(indicator);
  $("#drawing").hidden = true;
  $("figure").ariaBusy = "false";
}

async function draw(id, settings, name, label) {
  try {
    const { pixels, width, height, blockSize } = await renderer.run(settings);
    if (id !== revision) return;
    const image = new ImageData(new Uint8ClampedArray(pixels.buffer, pixels.byteOffset, pixels.length), width, height);
    const resized = width !== canvas.width || height !== canvas.height;
    if (resized) {
      canvas.width = width;
      canvas.height = height;
      document.documentElement.classList.toggle("portrait-image", height > width);
    }
    canvas.getContext("2d").putImageData(image, 0, 0);
    picture = { pixels, width, height, encoder: new Engine(), filename: `gocamo_${name}_${settings.pattern}_w${width}x${height}.png` };
    refreshPreview(resized);
    if (navigator.share && navigator.canShare) prepareShare(picture);
    const facts = `${display(name)}, ${label.toLowerCase()}, ${width} by ${height}`;
    canvas.ariaLabel = facts;
    $("#name").textContent = display(name);
    $("#details").textContent = `${label} · ${width} × ${height}`;
    strip($("figcaption .strip"), settings.colors);
    $("#note").textContent = blockSize === settings.blockSize ? ""
      : `Block size ${blockSize} used, so whole blocks fit ${width} × ${height}.`;
    $("#status").textContent = facts;
    alert.textContent = "";
    download.disabled = false;
  } catch (error) {
    if (id === revision && error.message !== "Cancelled") alert.textContent = error.message;
  } finally {
    if (id === revision) finish();
  }
}

// The canvas owns a copy, so transfer the original buffer and keep only the encoded file.
async function encode(current) {
  const { width, height, filename, encoder } = current;
  const pixels = current.pixels ?? new Uint8Array(canvas.getContext("2d").getImageData(0, 0, width, height).data.buffer);
  current.pixels = null;
  try {
    const { png } = await encoder.run({ pixels, width, height }, [pixels.buffer]);
    return new File([png], filename, { type: "image/png" });
  } catch (error) {
    current.file = null;
    throw error;
  } finally {
    encoder.stop();
  }
}

async function prepareShare(current) {
  try {
    // The native share sheet must open synchronously from the user's tap.
    const file = await (current.file ??= encode(current));
    if (current !== picture) return;
    share.hidden = !navigator.canShare({ files: [file] });
    share.disabled = false;
    current.shareFile = file;
  } catch (error) {
    if (current === picture) alert.textContent = "Could not prepare sharing. Try Download PNG.";
  }
}

share.onclick = async () => {
  try {
    await navigator.share({ files: [picture.shareFile] });
  } catch (error) {
    if (error.name !== "AbortError") alert.textContent = "Sharing failed. Try Download PNG.";
  }
};

download.onclick = async () => {
  const current = picture;
  current.downloading = download.disabled = true;
  try {
    const file = await (current.file ??= encode(current));
    const link = document.createElement("a");
    link.download = file.name;
    link.href = URL.createObjectURL(file);
    link.click();
    if (current === picture) alert.textContent = "";
    setTimeout(() => URL.revokeObjectURL(link.href), 30000);
  } catch (error) {
    alert.textContent = error.message;
  } finally {
    current.downloading = false;
    if (current === picture) download.disabled = false;
  }
};

const collapse = $("#collapse");
collapse.onclick = () => {
  const collapsed = document.documentElement.classList.toggle("collapsed");
  collapse.ariaExpanded = String(!collapsed);
  collapse.title = collapse.ariaLabel = collapsed ? "Expand preview" : "Collapse preview";
};

palettes = await loadPalettes();
setupSaver(palettes, different, display);
for (const item of palettes) {
  const label = document.createElement("label");
  const radio = document.createElement("input");
  radio.type = "radio";
  radio.name = "palette";
  radio.value = item.name;
  radio.onchange = () => choose(item);
  const colors = document.createElement("span");
  colors.className = "strip";
  strip(colors, item.colors);
  label.append(radio, display(item.name), colors);
  list.append(label);
}
$("#random").onclick = randomize;
$("#redraw").onclick = () => request();
$("#add").onclick = () => {
  rows.append(colorRow("#808080"));
  updateRows();
  if ($("#add").disabled) rows.lastElementChild.children[1].focus();
  edited();
};
for (const select of document.querySelectorAll("#pattern, #amounts, #size")) select.onchange = () => request();
for (const input of dimensions) input.oninput = () => request(200);
$("#block").oninput = event => {
  $("#number").textContent = event.target.value;
  request(200);
};
pattern.selectedIndex = -1;
randomize();
