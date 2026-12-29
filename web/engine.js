async function download(name) {
  const response = await fetch(new URL(name, import.meta.url));
  if (!response.ok) throw new Error(`${name}: ${response.status}`);
  return response;
}

async function compile() {
  const response = await download("gocamo.wasm");
  return response.headers.get("Content-Type")?.toLowerCase() === "application/wasm"
    ? WebAssembly.compileStreaming(response)
    : WebAssembly.compile(await response.arrayBuffer());
}

// The page keeps the processor, so replacing a worker needs no connection.
let parts;
function load() {
  parts ??= Promise.all([
    ...["wasm_exec.js", "worker.js"].map(async name => (await download(name)).text()),
    compile(),
  ]).catch(error => {
    parts = null; // the next image tries again
    throw error;
  });
  return parts;
}

// A blob worker inherits the page's Content-Security-Policy. One loaded from a URL does not.
function startWorker([runtime, script, module]) {
  const url = URL.createObjectURL(new Blob([runtime, "\n", script], { type: "text/javascript" }));
  try {
    const worker = new Worker(url);
    worker.postMessage(module);
    return worker;
  } finally {
    URL.revokeObjectURL(url);
  }
}

export class Engine {
  #worker;
  #current;

  run(message, transfer = []) {
    if (this.#current) this.#stop(new Error("Cancelled"));
    return new Promise((resolve, reject) => {
      const job = this.#current = { resolve, reject };
      this.#send(job, message, transfer);
    });
  }

  async #send(job, message, transfer) {
    try {
      if (!this.#worker) {
        const loaded = await load();
        if (job !== this.#current) return;
        const worker = this.#worker = startWorker(loaded);
        const fatal = () => this.#stop(new Error("The generator stopped. Try a smaller image."));
        worker.onerror = worker.onmessageerror = fatal;
        worker.onmessage = ({ data }) => {
          if (data.fatal) return fatal();
          const current = this.#current;
          this.#current = null;
          if (data.error) current.reject(new Error(data.error));
          else current.resolve(data);
        };
      }
      this.#worker.postMessage(message, transfer);
    } catch {
      if (job === this.#current) this.#stop(new Error("Could not load the generator. Try Redraw."));
    }
  }

  #stop(error) {
    if (this.#worker) {
      this.#worker.onerror = this.#worker.onmessageerror = this.#worker.onmessage = null;
      this.#worker.terminate();
      this.#worker = null;
    }
    this.#current?.reject(error);
    this.#current = null;
  }
}
