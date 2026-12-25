// The map draws in a web worker, which must be a file on our own site. This
// copies it from the package, so its version always matches the library.
import { copyFile, mkdir } from "node:fs/promises";

const from = new URL("../node_modules/maplibre-gl/dist/", import.meta.url);
const to = new URL("../public/map/", import.meta.url);

await mkdir(to, { recursive: true });
for (const name of ["maplibre-gl-worker.mjs", "maplibre-gl-shared.mjs"]) {
  await copyFile(new URL(name, from), new URL(name, to));
}
