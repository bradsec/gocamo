import { Engine } from "./engine.js";

export function setupSaver(palettes, different, display) {
  if (!document.fullscreenEnabled) return;
  const button = document.querySelector("#saver");
  const patterns = [...document.querySelector("#pattern").options];
  button.closest(".saver-controls").hidden = false;
  button.onclick = async () => {
    const canvas = document.createElement("canvas");
    const screen = document.createElement("div");
    screen.className = "saver-screen";
    const preparing = document.querySelector("#drawing").cloneNode(true);
    preparing.removeAttribute("id");
    preparing.hidden = true;
    const hint = document.createElement("div");
    hint.className = "saver-hint";
    hint.setAttribute("role", "status");
    screen.append(canvas, preparing, hint);
    const indicator = setTimeout(() => preparing.hidden = false, 350);
    canvas.tabIndex = -1;
    canvas.ariaLabel = "Camouflage screensaver";
    canvas.ariaDescription = "Space to pause or resume, Right arrow for next, click or Escape to exit.";
    const engine = new Engine();
    const delay = Number(document.querySelector("#interval").value) * 1000;
    let timer, idle, pattern, palette, release;
    let paused = false;
    let due = true;
    let started = false;

    function updateHint() {
      hint.textContent = canvas.ariaLabel + "\nSpace to " + (paused ? "resume" : "pause")
        + " · Right arrow for next · Click or Esc to exit";
    }

    function activity() {
      screen.classList.remove("idle");
      clearTimeout(idle);
      idle = setTimeout(() => screen.classList.add("idle"), 3000);
    }

    function schedule() {
      if (!paused) timer = setTimeout(advance, delay);
    }

    function advance() {
      clearTimeout(timer);
      due = true;
      release?.();
    }

    function stop() {
      clearTimeout(timer);
      clearTimeout(idle);
      clearTimeout(indicator);
      release?.();
      engine.stop();
      screen.remove();
      button.focus();
    }

    async function draw() {
      if (document.fullscreenElement !== screen) return;
      pattern = different(patterns, pattern);
      palette = different(palettes, palette);
      const scale = Math.min(devicePixelRatio, 3840 / Math.max(innerWidth, innerHeight),
        Math.sqrt(3840 * 2160 / (innerWidth * innerHeight)));
      const width = Math.max(64, Math.floor(innerWidth * scale));
      const height = Math.max(64, Math.floor(innerHeight * scale));
      try {
        const { pixels } = await engine.run({ pattern: pattern.value, colors: palette.colors, blockSize: 4, width, height });
        if (document.fullscreenElement !== screen) return;
        if (!due) await new Promise(resolve => release = resolve);
        if (document.fullscreenElement !== screen) return;
        release = null;
        started = true;
        due = false;
        clearTimeout(indicator);
        preparing.hidden = true;
        canvas.width = width;
        canvas.height = height;
        const data = new Uint8ClampedArray(pixels.buffer, pixels.byteOffset, pixels.length);
        canvas.getContext("2d").putImageData(new ImageData(data, width, height), 0, 0);
        canvas.ariaLabel = pattern.text + " · " + display(palette.name);
        updateHint();
        schedule();
        draw();
      } catch (error) {
        if (!canvas.isConnected) return;
        stop();
        document.querySelector("#problem").textContent = error.message;
      }
    }

    updateHint();
    activity();
    screen.onmousemove = activity;
    screen.onclick = stop;
    canvas.onkeydown = event => {
      if (event.key === "Escape") return stop();
      if (event.altKey || event.ctrlKey || event.metaKey || event.repeat) return;
      if (event.key === " ") {
        paused = !paused;
        clearTimeout(timer);
        if (started) {
          due = false;
          schedule();
        }
        updateHint();
      } else if (event.key === "ArrowRight") advance();
      else return;
      event.preventDefault();
      activity();
    };
    screen.onfullscreenchange = () => {
      if (document.fullscreenElement !== screen) stop();
    };
    document.body.append(screen);
    try {
      await screen.requestFullscreen();
      canvas.focus();
      draw();
    } catch {
      stop();
      document.querySelector("#problem").textContent = "Could not enter fullscreen.";
    }
  };
}
