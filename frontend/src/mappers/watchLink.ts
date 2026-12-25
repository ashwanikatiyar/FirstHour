import { ROUTES, SEARCH_ID_PARAM } from "@/constants/routes";
import type { Cast, Drill } from "./drill";

export type WatchLink = Drill;

const CASTS: readonly string[] = ["everyone", "helpers", "nobody"] satisfies Cast[];

/**
 * The address of a live search. Everything after the # stays in the browser, so
 * the token never reaches a server log.
 */
export function toWatchLink({ searchId, viewToken, code, cast }: WatchLink): string {
  const query = new URLSearchParams({ [SEARCH_ID_PARAM]: searchId });
  const secret = new URLSearchParams({ token: viewToken, code, cast });
  return `${ROUTES.search}?${query}#${secret}`;
}

/** Reads such an address, or returns undefined if part of it is missing. */
export function fromWatchLink(search: string, hash: string): WatchLink | undefined {
  const searchId = new URLSearchParams(search).get(SEARCH_ID_PARAM);
  const secret = new URLSearchParams(hash.replace(/^#/, ""));
  const viewToken = secret.get("token");
  const code = secret.get("code");
  const cast = secret.get("cast");
  if (!searchId || !viewToken || !code || !cast || !CASTS.includes(cast)) return undefined;
  return { searchId, viewToken, code, cast: cast as Cast };
}
