// A static file server for site/dist with the extension handling Cloudflare's
// "auto-trailing-slash" gives: /playground serves playground.html.
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { extname, join, normalize } from "node:path";

const root = join(import.meta.dirname, "..", "dist");
const types: Record<string, string> = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript",
  ".css": "text/css",
  ".json": "application/json",
  ".wasm": "application/wasm",
  ".svg": "image/svg+xml",
  ".woff2": "font/woff2",
  ".gif": "image/gif",
  ".png": "image/png",
  ".mp4": "video/mp4",
};

createServer(async (req, res) => {
  const path = normalize(decodeURIComponent(new URL(req.url ?? "/", "http://x").pathname)).replace(/^(\.\.[/\\])+/, "");
  const candidates = path.endsWith("/") ? [join(path, "index.html")] : [path, `${path}.html`];
  for (const c of candidates) {
    try {
      const body = await readFile(join(root, c));
      res.writeHead(200, { "content-type": types[extname(c)] ?? "application/octet-stream" });
      res.end(body);
      return;
    } catch {
      // try the next candidate
    }
  }
  const page = await readFile(join(root, "404.html")).catch(() => "not found");
  res.writeHead(404, { "content-type": types[".html"] }).end(page);
}).listen(8099, "127.0.0.1");
