// Serves the built site for tests, with the headers the live site gets from Render.
import { createReadStream } from "node:fs";
import { readFile, stat } from "node:fs/promises";
import { createServer } from "node:http";
import path from "node:path";

const root = path.resolve(import.meta.dirname, "../out");
const types = {
  ".html": "text/html; charset=utf-8", ".js": "text/javascript", ".mjs": "text/javascript", ".css": "text/css",
  ".svg": "image/svg+xml", ".woff2": "font/woff2", ".txt": "text/plain", ".json": "application/json",
};

// In render.yaml, every header is a name followed by a quoted value.
const blueprint = await readFile(path.resolve(import.meta.dirname, "../../render.yaml"), "utf8");
const headers = Object.fromEntries(
  [...blueprint.matchAll(/name: ([\w-]+)\n\s+value: "(.+)"/g)].map(([, name, value]) => [
    name,
    value.replace("https://*.onrender.com wss://*.onrender.com", "http://localhost:8080 ws://localhost:8080"),
  ]),
);
if (!headers["Content-Security-Policy"]?.includes("localhost")) throw new Error("render.yaml has no usable content policy");

createServer(async (request, response) => {
  const wanted = path.join(root, path.normalize(decodeURIComponent(new URL(request.url, "http://localhost").pathname)));
  const file = wanted.endsWith(path.sep) || wanted === root ? path.join(wanted, "index.html") : wanted;
  const exists = file.startsWith(root) && (await stat(file).then((found) => found.isFile(), () => false));
  if (!exists) {
    response.writeHead(404).end();
    return;
  }
  response.writeHead(200, { ...headers, "Content-Type": types[path.extname(file)] ?? "application/octet-stream" });
  createReadStream(file).pipe(response);
}).listen(3000);
