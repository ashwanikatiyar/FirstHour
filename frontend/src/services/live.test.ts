import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { type Connection, watchSearch } from "./live";

/** Plays the part of the server. */
class FakeSocket {
  static opened: FakeSocket[] = [];
  sent: unknown[] = [];
  onopen?: () => void;
  onmessage?: (message: { data: string }) => void;
  onclose?: (event: { code: number }) => void;

  constructor(readonly url: string) {
    FakeSocket.opened.push(this);
  }
  send(data: string) {
    this.sent.push(JSON.parse(data));
  }
  close() {}
  event(sequence: number) {
    const message = { version: 1, sequence, type: "call.ended", occurred_at: "2027-01-10T18:00:00Z", payload: { call_id: `c${sequence}` } };
    this.onmessage?.({ data: JSON.stringify(message) });
  }
}

let seen: number[];
let states: Connection[];
let stop: () => void;
const socket = (index: number) => FakeSocket.opened[index]!;

beforeEach(() => {
  vi.useFakeTimers();
  vi.stubGlobal("WebSocket", FakeSocket);
  FakeSocket.opened = [];
  seen = [];
  states = [];
  stop = watchSearch({
    searchId: "srch 1",
    token: "secret",
    onEvent: ({ sequence }) => seen.push(sequence),
    onConnection: (state) => states.push(state),
  });
  socket(0).onopen?.();
});

afterEach(() => {
  stop();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it("sends the token in a message and never in the address", () => {
  expect(socket(0).url).toBe("ws://localhost:8080/ws/v1/searches/srch%201");
  expect(socket(0).sent).toEqual([{ token: "secret", after: 0 }]);
});

it("continues after a lost connection without repeating anything", () => {
  socket(0).event(1);
  socket(0).event(2);
  socket(0).onclose?.({ code: 1006 });
  vi.advanceTimersByTime(500);
  socket(1).onopen?.();
  expect(socket(1).sent).toEqual([{ token: "secret", after: 2 }]);
  socket(1).event(2);
  socket(1).event(3);
  expect(seen).toEqual([1, 2, 3]);
  expect(states.at(-1)).toBe("live");
});

it("goes on after the server has restarted, although numbers are missing", () => {
  socket(0).event(1);
  socket(0).onclose?.({ code: 4002 });
  vi.advanceTimersByTime(500);
  socket(1).onopen?.();
  const place = { name: "the park gate", point: { lat: 1, lng: 2 } };
  const payload = { name: "Walter", appearance: "", is_drill: false, last_seen: place, last_seen_at: "2027-01-10T18:00:00Z", landmarks: [], resumed: true };
  socket(1).onmessage?.({ data: JSON.stringify({ version: 1, sequence: 1002, type: "search.started", occurred_at: "2027-01-10T18:00:00Z", payload }) });
  socket(1).event(1003);
  expect(seen).toEqual([1, 1002, 1003]);
  expect(states.at(-1)).toBe("live");
});

it("asks again when an event is missing", () => {
  socket(0).event(1);
  socket(0).event(3);
  expect(seen).toEqual([1]);
  vi.advanceTimersByTime(500);
  socket(1).onopen?.();
  expect(socket(1).sent).toEqual([{ token: "secret", after: 1 }]);
});

it.each([
  [4000, "ended"],
  [4001, "refused"],
])("does not come back after code %i", (code, state) => {
  socket(0).onclose?.({ code });
  vi.advanceTimersByTime(60_000);
  expect(states.at(-1)).toBe(state);
  expect(FakeSocket.opened).toHaveLength(1);
});
