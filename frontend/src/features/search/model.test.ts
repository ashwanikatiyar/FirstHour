import { describe, expect, it } from "vitest";
import type { EventDto } from "@/dto/event";
import { drillEvents } from "@/test/drill";
import { emptySearch, linksOf, nameOf, reduce, waitingFor } from "./model";
import { toScene } from "./scene";
import { summarize } from "./summarize";

/** Replays the recorded drill until an event matches. */
function until(match: (event: EventDto) => boolean) {
  const end = drillEvents.findIndex(match);
  expect(end).toBeGreaterThan(-1);
  return drillEvents.slice(0, end + 1).reduce(reduce, emptySearch);
}

const whole = drillEvents.reduce(reduce, emptySearch);
const callOf = (name: string) => whole.calls.find((call) => call.name === name)!.id;

describe("a recorded drill", () => {
  it("shows news waiting while the other caller talks", () => {
    const state = until((event) => event.type === "redirect.ordered" && event.payload.news === "check");
    const daniel = callOf("Daniel");
    expect(waitingFor(state, daniel)?.place.name).toBe("the park gate");
    expect(linksOf(state)).toMatchObject([{ from: callOf("Rosa"), to: daniel, state: "waiting" }]);
    expect(state.story.at(-1)?.text).toBe("Daniel is still talking. The agent waits to pass on the news.");
    expect(toScene(state).routes).toMatchObject([{ known: false }]);
  });

  it("says when the news is passed on", () => {
    const daniel = callOf("Daniel");
    const state = until((event) => event.type === "redirect.spoken" && event.payload.call_id === daniel && event.payload.news === "check");
    expect(state.story.map(({ text }) => text)).toContain("The agent tells Daniel about the park gate, in the middle of the call.");
    expect(waitingFor(state, daniel)).toBeUndefined();
    expect(toScene(state).routes).toMatchObject([{ known: true }]);
  });

  it("starts searchers where Walter often goes, without calling that news", () => {
    const state = until((event) => event.type === "redirect.ordered" && event.payload.news === "look");
    expect(state.story.at(-1)).toMatchObject({
      text: "Walter often goes to the library, so Daniel is asked to look there first.",
      isNews: false,
    });
    expect(linksOf(state)).toEqual([]);
    expect(toScene(state).routes).toEqual([]);
  });

  it("shows what was said in another language in English too", () => {
    const rosa = whole.calls.find((call) => call.name === "Rosa")!;
    expect(rosa.lines.every(({ language, translation }) => language === "es" && translation)).toBe(true);
    const daniel = whole.calls.find((call) => call.name === "Daniel")!;
    expect(daniel.lines.every(({ language, translation }) => !language && !translation)).toBe(true);
  });

  it("shows the family joining, and nothing of what they say", () => {
    const daniel = whole.calls.find((call) => call.name === "Daniel")!;
    expect(daniel).toMatchObject({ ended: true, family: "Grace" });
    expect(daniel.lines.at(-1)?.text).toMatch(/^Now I'll connect you with Grace/);
    expect(whole.story.map(({ text }) => text)).toContain(
      "Grace, who is family, is talking to Daniel. The agent has left that call, so it is private.",
    );
  });

  it("explains why a prank moves nobody", () => {
    expect(whole.story.map(({ text }) => text)).toContain(
      "Leo reports Walter at the airport. No one is sent, because nobody could have walked that far.",
    );
  });

  it("ends with Walter found and the witness thanked", () => {
    expect(whole.found).toBe(true);
    expect(whole.subject?.lastSeen.name).toBe("the park gate");
    expect(whole.story.at(-1)?.text).toMatch(/^Walter was found \d+ seconds after the first report\.$/);
    expect(linksOf(whole)).toContainEqual(expect.objectContaining({ from: callOf("Daniel"), to: callOf("Rosa"), state: "heard" }));
    // The witness is thanked, not sent anywhere, so the map draws no route for her.
    expect(toScene(whole).routes).toHaveLength(2);
    expect(toScene(whole).people.map(({ name }) => name)).toEqual(["Daniel"]); // he is still with Walter
  });
});

describe("events outside the recording", () => {
  const event = (partial: Pick<EventDto, "type" | "payload">) =>
    ({ sequence: 99, occurredAt: "2027-01-10T18:00:00Z", ...partial }) as EventDto;

  it("numbers real callers, even if an event comes before the call itself", () => {
    const state = [
      event({ type: "searcher.available", payload: { call_id: "a", position: { lat: 1, lng: 2 } } }),
      event({ type: "call.started", payload: { call_id: "a", simulated: false } }),
      event({ type: "call.started", payload: { call_id: "sim", name: "Mei", simulated: true } }),
      event({ type: "call.started", payload: { call_id: "b", simulated: false } }),
    ].reduce(reduce, emptySearch);
    expect(["a", "sim", "b"].map((id) => nameOf(state, id))).toEqual(["Caller 1", "Mei", "Caller 2"]);
    expect(state.calls[0]).toMatchObject({ searching: true, position: { lat: 1, lng: 2 } });
  });

  it("hangs up lost calls when a search goes on after a restart", () => {
    const place = { name: "the park gate", point: { lat: 1, lng: 2 } };
    const started = { name: "Walter", appearance: "", is_drill: false, last_seen: place, last_seen_at: "2027-01-10T18:00:00Z", landmarks: [] };
    const state = [
      event({ type: "search.started", payload: started }),
      event({ type: "call.started", payload: { call_id: "a", simulated: false } }),
      event({ type: "searcher.available", payload: { call_id: "a", position: { lat: 1, lng: 2 } } }),
      event({ type: "search.started", payload: { ...started, resumed: true } }),
    ].reduce(reduce, emptySearch);
    expect(state.calls).toMatchObject([{ ended: true, searching: false }]);
    expect(state.found).toBe(false);
    expect(state.story.at(-1)?.text).toMatch(/goes on after an interruption/);
    const later = reduce(emptySearch, event({ type: "search.started", payload: { ...started, resumed: true, found: true } }));
    expect(later.found).toBe(true);
  });

  it("takes back a report when nobody was there", () => {
    const daniel = callOf("Daniel");
    const before = until((e) => e.type === "redirect.spoken" && e.payload.call_id === daniel && e.payload.news === "check");
    const sighting = before.sightings.find(({ verdict }) => verdict === "check")!;
    const after = reduce(
      before,
      event({ type: "sighting.not_found", payload: { id: sighting.id, call_id: sighting.callId, by: daniel, place: sighting.place } }),
    );
    expect(toScene(after).routes).toHaveLength(0);
    expect(toScene(after).reports.every(({ trusted }) => !trusted)).toBe(true);
    expect(after.story.at(-1)?.text).toBe("Daniel found nobody at the park gate. That report no longer counts.");
  });
});

describe("the summary of a drill", () => {
  it("waits until every call is over", () => {
    expect(summarize(until(({ type }) => type === "call.ended"))).toEqual([]);
  });

  it("says what each call changed", () => {
    expect(summarize(whole)).toEqual([
      expect.stringMatching(/^What Rosa saw reached Daniel in the middle of another call\. The agent held it for \d+ seconds, until Daniel had finished talking\.$/),
      "What Daniel saw reached Mei in the middle of another call.",
      "Leo's report moved nobody, because nobody could have walked that far.",
      expect.stringMatching(/^Walter was found \d+ seconds after the first report\.$/),
    ]);
  });

  it("calls everybody in the story by the right name", () => {
    expect(whole.story.map(({ text }) => text)).toContain("Daniel is out looking.");
    expect(whole.story.map(({ text }) => text).join()).not.toContain("Caller");
  });
});
