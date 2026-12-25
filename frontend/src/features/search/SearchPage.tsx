"use client";

import { useSyncExternalStore } from "react";
import { Notice } from "@/components/Notice";
import { fromWatchLink } from "@/mappers/watchLink";
import { SearchScreen } from "./SearchScreen";

/** Reads which search to show from the address. */
export function SearchPage() {
  const address = useSyncExternalStore(followAddress, readAddress, () => undefined);
  if (address === undefined) return null; // while the page is being built, there is no address
  const [search = "", hash = ""] = address.split("#");
  const link = fromWatchLink(search, hash);
  if (!link) {
    return <Notice title="This link is not complete" text="Copy the whole address, including everything after the # sign." />;
  }
  return <SearchScreen key={link.searchId} link={link} />;
}

const readAddress = () => window.location.search + window.location.hash;

function followAddress(changed: () => void) {
  window.addEventListener("hashchange", changed);
  return () => window.removeEventListener("hashchange", changed);
}
