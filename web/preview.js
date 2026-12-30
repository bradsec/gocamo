const viewport = document.querySelector("#viewport");
const canvas = viewport.querySelector("canvas");
const fit = document.querySelector("#fit");
const actual = document.querySelector("#actual");
const fullscreen = document.querySelector("#fullscreen");
const figure = viewport.closest("figure");
const minus = document.querySelector("#minus");
const plus = document.querySelector("#plus");
let scale = 1;
let percent = 100;
let fitting = true;

function zoom(value, x = viewport.clientWidth / 2, y = viewport.clientHeight / 2) {
  const { clientWidth: width, clientHeight: height } = viewport;
  if (!width || !height) return;
  const fitScale = Math.min(width / canvas.width, height / canvas.height);
  const minimum = Math.min(1, fitScale);
  const limit = Math.max(8, fitScale * 2);
  const previous = scale;
  fitting = value == null || (value <= minimum && value !== 1);
  scale = fitting ? minimum : Math.max(minimum, Math.min(limit, value));
  const left = x + viewport.scrollLeft - Math.max(0, (width - canvas.width * previous) / 2);
  const top = y + viewport.scrollTop - Math.max(0, (height - canvas.height * previous) / 2);
  canvas.style.width = canvas.width * scale + "px";
  canvas.style.height = canvas.height * scale + "px";
  viewport.scrollTo(left * scale / previous - x, top * scale / previous - y);
  viewport.classList.toggle("pan", scale > fitScale);
  percent = Math.round(scale * 100);
  document.querySelector("#scale").textContent = percent + "%";
  fit.setAttribute("aria-pressed", fitting);
  actual.setAttribute("aria-pressed", !fitting && scale === 1);
  minus.disabled = scale <= minimum;
  plus.disabled = scale >= limit;
}

export function refreshPreview(resized) {
  zoom(resized || fitting ? null : scale);
}

new ResizeObserver(() => refreshPreview(false)).observe(viewport);
fit.onclick = () => zoom();
actual.onclick = () => zoom(1);
minus.onclick = () => zoom((Math.ceil(percent / 25) - 1) / 4);
plus.onclick = () => zoom((Math.floor(percent / 25) + 1) / 4);
viewport.onkeydown = event => {
  if (event.ctrlKey || event.metaKey || event.altKey) return;
  if (event.key === "+" || event.key === "=") plus.click();
  if (event.key === "-") minus.click();
};
viewport.addEventListener("wheel", event => {
  if (!event.deltaY || (event.deltaY > 0 && minus.disabled)) return;
  event.preventDefault();
  const box = viewport.getBoundingClientRect();
  const delta = event.deltaMode ? Math.sign(event.deltaY) * 100 : event.deltaY;
  zoom(scale * Math.exp(-delta * .002), event.clientX - box.left, event.clientY - box.top);
}, { passive: false });

viewport.onpointerdown = event => {
  if (event.pointerType !== "mouse" || event.button !== 0) return;
  viewport.setPointerCapture(event.pointerId);
};
viewport.onpointermove = event => {
  if (event.pointerType === "mouse" && viewport.hasPointerCapture(event.pointerId)) {
    viewport.scrollBy(-event.movementX, -event.movementY);
  }
};

function distance([a, b]) {
  return Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY);
}
let span;
viewport.ontouchstart = event => {
  if (event.touches.length === 2) span = distance(event.touches);
};
viewport.addEventListener("touchmove", event => {
  if (event.touches.length !== 2 || !span) return;
  event.preventDefault();
  const [a, b] = event.touches;
  const box = viewport.getBoundingClientRect();
  const next = distance(event.touches);
  zoom(scale * next / span, (a.clientX + b.clientX) / 2 - box.left, (a.clientY + b.clientY) / 2 - box.top);
  span = next;
}, { passive: false });

let lastClick;
viewport.onclick = event => {
  if (lastClick && event.timeStamp - lastClick.timeStamp < 350 && distance([event, lastClick]) < 24) {
    const box = viewport.getBoundingClientRect();
    zoom(fitting ? 1 : null, event.clientX - box.left, event.clientY - box.top);
    lastClick = null;
  } else {
    lastClick = event;
  }
};

let saved;
fullscreen.hidden = !document.fullscreenEnabled;
fullscreen.onclick = async () => {
  const active = document.fullscreenElement === figure;
  try {
    if (active) {
      await document.exitFullscreen();
    } else {
      saved = { scale: fitting ? null : scale, left: viewport.scrollLeft, top: viewport.scrollTop };
      await figure.requestFullscreen();
    }
  } catch {
    document.querySelector("#problem").textContent = active ? "Could not exit fullscreen." : "Could not enter fullscreen.";
  }
};
figure.onfullscreenchange = () => {
  const active = document.fullscreenElement === figure;
  fullscreen.title = active ? "Exit fullscreen" : "Fullscreen preview";
  fullscreen.setAttribute("aria-label", fullscreen.title);
  if (active) {
    zoom();
    viewport.focus();
  } else if (saved) {
    zoom(saved.scale);
    viewport.scrollTo(saved.left, saved.top);
    fullscreen.focus();
    saved = null;
  }
};
figure.onkeydown = event => {
  if (event.key === "Escape" && document.fullscreenElement === figure) fullscreen.click();
};
