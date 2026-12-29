import { Engine } from "./engine.js";

const $ = selector => document.querySelector(selector);
const renderer = new Engine();
const encoder = new Engine();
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
  list.scrollTop = radio.parentElement.offsetTop - (list.clientHeight - radio.parentElement.offsetHeight) / 2;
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
  clearTimeout(debounce);
  clearTimeout(indicator);
  const custom = size.value === "custom";
  $("#custom").hidden = !custom;
  const [width, height] = custom ? dimensions.map(input => input.valueAsNumber) : size.value.split("x").map(Number);
  const badSize = dimensions.map(input => invalid(input, custom && !input.validity.valid)).includes(true);
  const colors = [...rows.children].map(row => {
    const field = row.children[1];
    const value = hex(field.value);
    invalid(field, !value);
    return value;
  });
  const badColor = colors.includes(undefined);
  if (badColor || badSize) {
    alert.textContent = [badColor && "Enter 3 or 6 hex digits, with or without #.",
      badSize && "Enter whole numbers from 64 to 2560 for width and height."].filter(Boolean).join(" ");
    finish();
    return;
  }
  const settings = { colors, pattern: pattern.value, width, height,
    blockSize: $("#block").valueAsNumber, ratios: $("#amounts").value };
  $("figure").ariaBusy = "true";
  indicator = setTimeout(() => $("#drawing").hidden = false, delay + 150);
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
    canvas.width = width;
    canvas.height = height;
    canvas.getContext("2d").putImageData(image, 0, 0);
    picture = { image, filename: `gocamo_${name}_${settings.pattern}_w${width}x${height}.png` };
    const facts = `${display(name)}, ${label.toLowerCase()}, ${width} by ${height}`;
    canvas.ariaLabel = facts;
    $("#name").textContent = display(name);
    $("#details").textContent = `${label} · ${width} × ${height}`;
    strip($("figcaption .strip"), settings.colors);
    $("#note").textContent = blockSize === settings.blockSize ? ""
      : `Block size ${blockSize} used, so whole blocks fit ${width} × ${height}.`;
    $("#status").textContent = facts;
    alert.textContent = "";
    if (!encoding) download.disabled = false;
  } catch (error) {
    if (id === revision && error.message !== "Cancelled") alert.textContent = error.message;
  } finally {
    if (id === revision) finish();
  }
}

let encoding = false;
let saveError;
download.onclick = async () => {
  const { image, filename } = picture;
  encoding = download.disabled = true;
  try {
    const pixels = new Uint8Array(image.data);
    const { png } = await encoder.run({ pixels, width: image.width, height: image.height }, [pixels.buffer]);
    const link = document.createElement("a");
    link.download = filename;
    link.href = URL.createObjectURL(new Blob([png], { type: "image/png" }));
    link.click();
    if (alert.textContent === saveError) alert.textContent = "";
    setTimeout(() => URL.revokeObjectURL(link.href), 30000);
  } catch (error) {
    alert.textContent = saveError = error.message;
  } finally {
    encoding = download.disabled = false;
  }
};

palettes = await loadPalettes();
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
for (const select of document.querySelectorAll("select")) select.onchange = () => request();
for (const input of dimensions) input.oninput = () => request(200);
$("#block").oninput = event => {
  $("#number").textContent = event.target.value;
  request(200);
};
pattern.selectedIndex = -1;
randomize();
