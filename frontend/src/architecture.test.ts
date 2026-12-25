// @vitest-environment node
import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";
import { expect, it } from "vitest";

/**
 * What each folder may import from this project. A folder that is missing from a
 * list is forbidden, so the layers cannot grow into each other unnoticed.
 */
const ALLOWED: Record<string, string[]> = {
  constants: [],
  config: ["constants"],
  dto: ["constants"],
  lib: ["constants", "config"],
  mappers: ["constants", "dto", "lib"],
  services: ["config", "constants", "dto", "lib", "mappers"],
  components: ["constants", "lib"],
  features: ["components", "constants", "dto", "lib", "mappers", "services"],
  app: ["components", "features"],
};

const root = import.meta.dirname;

it("imports only what each layer allows", () => {
  const broken: string[] = [];
  for (const file of readdirSync(root, { recursive: true, encoding: "utf8" })) {
    if (!/\.tsx?$/.test(file) || /\.test\.tsx?$/.test(file) || file.startsWith("test")) continue;
    const [layer = "", feature] = file.split(path.sep);
    const source = readFileSync(path.join(root, file), "utf8");
    for (const [, target = ""] of source.matchAll(/from "(@\/[^"]+|\.\.?\/[^"]+)"|import\("(@\/[^"]+)"\)/g)) {
      const absolute = target.startsWith("@/") ? target.slice(2) : path.join(path.dirname(file), target);
      const [other = "", otherFeature] = absolute.split(path.sep);
      const sameFeature = layer !== "features" || feature === otherFeature;
      const fine = other === layer ? sameFeature : ALLOWED[layer]?.includes(other);
      if (!fine) broken.push(`${file} imports ${target}`);
    }
  }
  expect(broken).toEqual([]);
});
