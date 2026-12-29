// engine.js runs this file after wasm_exec.js, in a blob worker. The first
// message is the compiled processor. Each later one is a drawing or PNG request.
const fatal = () => self.postMessage({ fatal: true });
let ready;

async function start(module) {
  const go = new Go();
  go.run(await WebAssembly.instantiate(module, go.importObject)).then(fatal, fatal);
  return go;
}

self.onmessageerror = fatal;
self.onmessage = async ({ data }) => {
  if (!ready) {
    ready = start(data);
    ready.catch(fatal);
    return;
  }
  try {
    const go = await ready;
    const result = data.pixels
      ? self.encodeCamo(data.pixels, data.width, data.height)
      : self.renderCamo(JSON.stringify(data));
    if (go.exited) return;
    if (result.error) return self.postMessage(result);
    self.postMessage(result, [(result.png ?? result.pixels).buffer]);
  } catch {
    fatal();
  }
};
