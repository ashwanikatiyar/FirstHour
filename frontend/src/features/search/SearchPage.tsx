"use client";

import { Notice } from "@/components/Notice";
import { fromWatchLink } from "@/mappers/watchLink";
import { SearchScreen } from "./SearchScreen";
import { useAddress } from "./useAddress";

/** Reads which search to show from the address. */
export function SearchPage() {
  const address = useAddress();
  if (!address) return null; // while the page is being built, there is no address
  const link = fromWatchLink(address.search, address.hash);
  if (!link) {
    return <Notice title="This link is not complete" text="Copy the whole address, including everything after the # sign." />;
  }
  return <SearchScreen key={link.searchId} link={link} />;
}
