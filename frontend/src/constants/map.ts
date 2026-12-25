/** OpenFreeMap needs no key and has no request limit. */
export const MAP_STYLE_URL = "https://tiles.openfreemap.org/styles/positron";
export const MAP_STYLE_TIMEOUT_MS = 6_000;
export const MAP_WORKER_URL = "/map/maplibre-gl-worker.mjs";

export const MAP_VIEW = { pitch: 52, bearing: -18, maxZoom: 17.5, padding: 72 } as const;

/** The map is drawn on a canvas, which cannot read CSS variables. */
export const MAP_COLORS = {
  ground: "#dfe4e4",
  building: "#c6cecf",
  news: "#1f4fc4",
} as const;
