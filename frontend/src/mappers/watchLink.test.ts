import { expect, it } from "vitest";
import { type WatchLink, fromWatchLink, toWatchLink } from "./watchLink";

const link: WatchLink = { searchId: "srch_1", viewToken: "srch_1.123.a-b_c", code: "0482", cast: "helpers" };

it("survives a round trip and keeps the token out of what servers see", () => {
  const address = new URL(toWatchLink(link), "https://firsthour.example");
  expect(fromWatchLink(address.search, address.hash)).toEqual(link);
  expect(address.pathname + address.search).not.toContain(link.viewToken);
});

it("needs no code for a real search", () => {
  const real: WatchLink = { searchId: "srch_2", viewToken: "t" };
  const address = new URL(toWatchLink(real), "https://firsthour.example");
  expect(fromWatchLink(address.search, address.hash)).toEqual(real);
});

it("refuses an address with a missing or invented part", () => {
  expect(fromWatchLink("?id=srch_1", "")).toBeUndefined();
  expect(fromWatchLink("", "#token=a&code=1&cast=helpers")).toBeUndefined();
  expect(fromWatchLink("?id=srch_1", "#token=a&code=1")).toBeUndefined();
  expect(fromWatchLink("?id=srch_1", "#token=a&code=1&cast=aliens")).toBeUndefined();
});
