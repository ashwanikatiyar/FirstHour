import { expect, it } from "vitest";
import { parseEvent } from "./event";

const envelope = (type: string, payload: unknown) =>
  JSON.stringify({ version: 1, sequence: 7, type, search_id: "s", occurred_at: "2027-01-10T18:00:00Z", payload });

it("reads a known event", () => {
  expect(parseEvent(envelope("call.ended", { call_id: "c" }))).toMatchObject({ type: "call.ended", payload: { call_id: "c" } });
});

it("counts an event it cannot read, so nothing seems to be missing", () => {
  expect(parseEvent(envelope("something.new", {}))).toEqual({ type: "unknown", sequence: 7 });
  expect(parseEvent(envelope("call.ended", { call_id: 5 }))).toEqual({ type: "unknown", sequence: 7 });
  expect(parseEvent(envelope("toString", {}))).toEqual({ type: "unknown", sequence: 7 });
});

it("refuses what is not an event", () => {
  expect(() => parseEvent("{}")).toThrow();
  expect(() => parseEvent("not json")).toThrow();
});
