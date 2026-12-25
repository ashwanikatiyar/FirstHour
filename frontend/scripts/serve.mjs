// Serves the built site for tests. The live site is served by the hosting company.
import { createReadStream } from "node:fs";
import { stat } from "node:fs/promises";
import { createServer } from "node:http";
import path from "node:path";

const root = path.resolve(import.meta.dirname, "../out");
const types = {
  ".html": "text/html; charset=utf-8", ".js": "text/javascript", ".mjs": "text/javascript", ".css": "text/css",
  ".svg": "image/svg+xml", ".woff2": "font/woff2", ".txt": "text/plain", ".json": "application/json",
};

createServer(async (request, response) => {
  const wanted = path.join(root, path.normalize(decodeURIComponent(new URL(request.url, "http://localhost").pathname)));
  const file = wanted.endsWith(path.sep) || wanted === root ? path.join(wanted, "index.html") : wanted;
  const exists = file.startsWith(root) && (await stat(file).then((found) => found.isFile(), () => false));
  if (!exists) {
    response.writeHead(404).end();
    return;
  }
  response.writeHead(200, { "Content-Type": types[path.extname(file)] ?? "application/octet-stream" });
  createReadStream(file).pipe(response);
}).listen(3000);
