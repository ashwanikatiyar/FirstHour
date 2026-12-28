export const DEFAULT_API_URL = "http://localhost:8080";

export const API_PATHS = {
  drills: "/api/v1/drills",
  phone: "/api/v1/phone",
  community: "/api/v1/community",
  neighbors: "/api/v1/neighbors",
  searches: "/api/v1/searches",
  closeSearch: (searchId: string) => `/api/v1/searches/${encodeURIComponent(searchId)}/close`,
  watch: (searchId: string) => `/ws/v1/searches/${encodeURIComponent(searchId)}`,
} as const;

/** A sleeping free server needs up to a minute to wake. */
export const REQUEST_TIMEOUT_MS = 90_000;
/** When to explain that the server is waking up. */
export const SLOW_REQUEST_MS = 4_000;

/** Codes the server closes a live socket with. After any other, the page connects again. */
export const CLOSE_CODES = { ended: 4000, refused: 4001 } as const;

export const RECONNECT_DELAYS_MS = [500, 1_000, 2_000, 5_000, 10_000] as const;

/** A drill recorded with scripts/record-drill.mjs. The tests use it as well. */
export const EXAMPLE_DRILL_PATH = "/example/drill.json";
