import { useSyncExternalStore } from "react";

/** The changing parts of the address, or undefined while the page is built. */
export function useAddress(): { search: string; hash: string } | undefined {
  const address = useSyncExternalStore(follow, read, () => undefined);
  if (address === undefined) return undefined;
  const [search = "", hash = ""] = address.split("#");
  return { search, hash };
}

const read = () => window.location.search + window.location.hash;

function follow(changed: () => void) {
  window.addEventListener("hashchange", changed);
  return () => window.removeEventListener("hashchange", changed);
}
