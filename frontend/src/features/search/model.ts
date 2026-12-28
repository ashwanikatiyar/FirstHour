import { LINES_PER_CALL } from "@/constants/limits";
import type { EventDto } from "@/dto/event";
import type { Place, Point } from "@/lib/point";
import { describe } from "./story";

export type Speaker = "nobody" | "caller" | "agent";
export type Verdict = "rejected" | "not_found" | "stored" | "check" | "confirmed";

/**
 * What the agent passes on: a usual place to look at, one report to check, the
 * person was found, thanks to a witness, how to stay with the person, or that the
 * family will join.
 */
export type News = "look" | "check" | "confirmed" | "thanks" | "coach" | "family";

export interface Line {
  sequence: number;
  byAgent: boolean;
  text: string;
  /** What it was said in, if not English. */
  language?: string;
  /** The same in English, if a translation exists. */
  translation?: string;
}

export interface Call {
  id: string;
  name: string;
  simulated: boolean;
  searching: boolean;
  position?: Point;
  speaker: Speaker;
  lines: Line[];
  ended: boolean;
  /** The relative who is talking to them, now that the agent has left. */
  family?: string;
}

export interface Sighting {
  id: string;
  callId: string;
  place: Place;
  verdict: Verdict;
  /** Codes of the signals behind the verdict. */
  reasons: string[];
}

export interface Redirect {
  id: string;
  sightingId: string;
  callId: string;
  place: Place;
  news: News;
  /** How long it waited before it was said. */
  waitedMs: number;
  /** Waiting to be said, heard to the end, or never heard. */
  state: "waiting" | "heard" | "missed";
}

export interface StoryItem {
  sequence: number;
  at: string;
  text: string;
  /** News of the missing person, which is always shown in blue. */
  isNews: boolean;
}

export interface Subject {
  name: string;
  appearance: string;
  lastSeen: Place;
}

/** Everything the page knows about one search. */
export interface SearchState {
  subject?: Subject;
  landmarks: Place[];
  calls: Call[];
  sightings: Sighting[];
  redirects: Redirect[];
  story: StoryItem[];
  found: boolean;
  /** When the report that led to the person came in, and when it was confirmed. */
  firstReportAt?: string;
  foundAt?: string;
}

export const emptySearch: SearchState = {
  landmarks: [],
  calls: [],
  sightings: [],
  redirects: [],
  story: [],
  found: false,
};

/** Applies one event. Every change to the page starts here. */
export function reduce(state: SearchState, event: EventDto): SearchState {
  const next = apply(state, event);
  const told = describe(next, event);
  if (!told) return next;
  return { ...next, story: [...next.story, { sequence: event.sequence, at: event.occurredAt, ...told }] };
}

function apply(state: SearchState, event: EventDto): SearchState {
  switch (event.type) {
    case "search.started": {
      const p = event.payload;
      return {
        ...state,
        subject: { name: p.name, appearance: p.appearance, lastSeen: p.last_seen },
        landmarks: p.landmarks.map(({ name, point }) => ({ name, point })),
        found: state.found || p.found === true,
        // Calls do not survive a restart of the server.
        calls: state.calls.map(hangUp),
      };
    }
    case "call.started": {
      const { call_id: id, name, simulated, position } = event.payload;
      return withCall(state, id, (call) => ({
        ...call,
        name: name ?? call.name,
        simulated,
        position: call.position ?? position,
      }));
    }
    case "call.ended":
      return withCall(state, event.payload.call_id, hangUp);
    case "voice.changed":
      return withCall(state, event.payload.call_id, (call) => ({ ...call, speaker: event.payload.speaker }));
    case "line.spoken": {
      const { by_agent: byAgent, text, language, translation } = event.payload;
      const line = { sequence: event.sequence, byAgent, text, language, translation };
      return withCall(state, event.payload.call_id, (call) => ({ ...call, lines: [...call.lines, line].slice(-LINES_PER_CALL) }));
    }
    case "searcher.available":
      return withCall(state, event.payload.call_id, (call) => ({ ...call, searching: true, position: event.payload.position }));
    case "sighting.scored": {
      const { id, call_id: callId, place, assessment } = event.payload;
      const reasons = assessment.reasons.map(({ code }) => code);
      const sighting = { id, callId, place, verdict: assessment.verdict, reasons };
      const trusted = sighting.verdict === "check" || sighting.verdict === "confirmed";
      const next = {
        ...state,
        sightings: replace(state.sightings, sighting),
        firstReportAt: state.firstReportAt ?? (trusted ? event.occurredAt : undefined),
      };
      if (sighting.verdict !== "confirmed" || !state.subject) return next;
      return { ...next, found: true, foundAt: state.foundAt ?? event.occurredAt, subject: { ...state.subject, lastSeen: place } };
    }
    case "sighting.not_found": {
      const { id } = event.payload;
      return {
        ...state,
        sightings: state.sightings.map((sighting) => (sighting.id === id ? { ...sighting, verdict: "not_found" } : sighting)),
        redirects: state.redirects.filter(({ sightingId }) => sightingId !== id),
      };
    }
    case "redirect.ordered":
      return withRedirect(state, event.payload, "waiting");
    case "redirect.spoken":
      return withRedirect(state, event.payload, "heard");
    case "redirect.undelivered":
      return withRedirect(state, event.payload, "missed");
    case "family.joined":
      return withCall(state, event.payload.call_id, (call) => ({ ...call, family: event.payload.name }));
    case "sighting.reported":
    case "place.empty":
    case "search.closed":
      return state;
  }
}

const hangUp = (call: Call): Call => ({ ...call, ended: true, searching: false, speaker: "nobody" });

/** Changes one call. Events can arrive before the call is introduced. */
function withCall(state: SearchState, id: string, change: (call: Call) => Call): SearchState {
  const known = state.calls.find((call) => call.id === id);
  if (known) return { ...state, calls: state.calls.map((call) => (call === known ? change(call) : call)) };
  const created: Call = {
    id,
    name: `Caller ${state.calls.filter((call) => !call.simulated).length + 1}`,
    simulated: false,
    searching: false,
    speaker: "nobody",
    lines: [],
    ended: false,
  };
  return { ...state, calls: [...state.calls, change(created)] };
}

type RedirectPayload = Extract<EventDto, { type: "redirect.ordered" }>["payload"];

function withRedirect(state: SearchState, payload: RedirectPayload, status: Redirect["state"]): SearchState {
  const redirect: Redirect = {
    id: payload.id,
    sightingId: payload.sighting_id,
    callId: payload.call_id,
    place: payload.place,
    news: payload.news,
    waitedMs: payload.waited_ms ?? 0,
    state: status,
  };
  return { ...state, redirects: replace(state.redirects, redirect) };
}

function replace<T extends { id: string }>(items: T[], item: T): T[] {
  return items.some(({ id }) => id === item.id) ? items.map((old) => (old.id === item.id ? item : old)) : [...items, item];
}

/** News that travelled from one call to another. */
export interface Link {
  id: string;
  from: string;
  to: string;
  state: Redirect["state"];
}

/** The latest news each call received, and which call it came from. */
export function linksOf(state: SearchState): Link[] {
  const links = new Map<string, Link>();
  for (const redirect of state.redirects) {
    const source = state.sightings.find(({ id }) => id === redirect.sightingId);
    if (source && isFromAnotherCall(redirect) && redirect.state !== "missed") {
      links.set(redirect.callId, { id: redirect.id, from: source.callId, to: redirect.callId, state: redirect.state });
    }
  }
  return [...links.values()];
}

/** Whether this began on another call, unlike a usual place or advice. */
const isFromAnotherCall = ({ news }: Pick<Redirect, "news">) => news === "check" || news === "confirmed" || news === "thanks";

/** The news from another call that this one is still waiting to hear. */
export function waitingFor(state: SearchState, callId: string): Redirect | undefined {
  return state.redirects.findLast((redirect) => redirect.callId === callId && redirect.state === "waiting" && isFromAnotherCall(redirect));
}

/** What was said, in English if possible. */
export const inEnglish = ({ text, translation }: Pick<Line, "text" | "translation">) => translation ?? text;

/** Whether the agent is passing on this news right now. */
export function isHearing(call: Call, news: Redirect): boolean {
  const last = call.lines.at(-1);
  return call.speaker === "agent" && last?.byAgent === true && inEnglish(last).includes(news.place.name);
}

export function nameOf(state: SearchState, callId: string): string {
  return state.calls.find(({ id }) => id === callId)?.name ?? "A caller";
}
