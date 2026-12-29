import { test as base, expect } from "@playwright/test";
import { readFile } from "node:fs/promises";
import { createServer } from "node:http";
import { once } from "node:events";
import { extname } from "node:path";

const root = new URL("../dist/", import.meta.url);
const types = {
  ".html": "text/html", ".css": "text/css", ".js": "text/javascript",
  ".wasm": "application/wasm", ".woff2": "font/woff2", ".svg": "image/svg+xml",
  ".ico": "image/x-icon", ".webmanifest": "application/manifest+json",
  ".json": "application/json", ".png": "image/png",
};

export const test = base.extend({
  baseURL: async ({}, use) => {
    const server = createServer(async (req, res) => {
      const file = req.url.match(/^\/gocamo\/((?:(?:fonts|icons)\/)?[\w.-]*)$/)?.[1];
      const type = file === "" ? types[".html"] : types[extname(file ?? "")];
      if (!type) return res.writeHead(404).end();
      try {
        const bytes = await readFile(new URL(file || "index.html", root));
        res.writeHead(200, { "Content-Type": type }).end(bytes);
      } catch {
        res.writeHead(404).end();
      }
    });
    server.listen(0, "127.0.0.1");
    await once(server, "listening");
    try {
      await use(`http://127.0.0.1:${server.address().port}/gocamo/`);
    } finally {
      server.close();
      server.closeAllConnections();
    }
  },
});

export { expect };
