import type { EventDto } from "@/dto/event";
import { type SearchState, inEnglish, nameOf, waitingFor } from "./model";

interface Told {
  text: string;
  isNews: boolean;
}

type Scored = Extract<EventDto, { type: "sighting.scored" }>["payload"];

type Ordered = Extract<EventDto, { type: "redirect.ordered" }>["payload"];

const REJECTED: Record<string, string> = {
  not_reachable_on_foot: "nobody could have walked that far",
  time_in_future: "the time cannot be right",
  invalid_place: "the place cannot be right",
};

/** Why a report was refused, to follow the word "because". */
export function whyRejected(reasons: string[]): string {
  return reasons.map((code) => REJECTED[code]).find(Boolean) ?? "it cannot be right";
}

/** Says what an event means, in one or two plain sentences. */
export function describe(state: SearchState, event: EventDto): Told | undefined {
  const subject = state.subject?.name ?? "The missing person";
  switch (event.type) {
    case "search.started":
      if (event.payload.resumed) {
        return plain(state.found ? "The connection is back." : `The search for ${subject} goes on after an interruption that cut off every call.`);
      }
      return plain(`${subject} is missing. Last seen at ${event.payload.last_seen.name}.`);
    case "searcher.available":
      return plain(`${nameOf(state, event.payload.call_id)} is out looking.`);
    case "call.started": {
      const live = state.calls.filter(({ ended }) => !ended).length;
      return plain(live === 1 ? "The agent is on the phone with one person." : `The agent is on the phone with ${live} people at once.`);
    }
    case "sighting.scored":
      return describeSighting(state, subject, event.payload);
    case "sighting.not_found":
      return plain(`${nameOf(state, event.payload.by)} found nobody at ${event.payload.place.name}. That report no longer counts.`);
    case "place.empty": // a report that led nowhere is told as sighting.not_found
      if (event.payload.news !== "look") return undefined;
      return plain(`${nameOf(state, event.payload.call_id)} looked at ${event.payload.place.name}. ${subject} is not there.`);
    case "redirect.ordered":
      return describeOrder(state, subject, event.payload);
    case "redirect.spoken": {
      const waited = Math.round((event.payload.waited_ms ?? 0) / 1000);
      const name = nameOf(state, event.payload.call_id);
      if (event.payload.news === "look" || event.payload.news === "family") return undefined;
      if (event.payload.news === "coach") return news(`${name} knows how to stay with ${subject}.`);
      return news(
        waited >= 2
          ? `${name} knows. The agent held the news for ${waited} seconds so nobody was cut off.`
          : `${name} knows.`,
      );
    }
    case "family.joined": {
      const { call_id: callId, name } = event.payload;
      return news(`${name}, who is family, is talking to ${nameOf(state, callId)}. The agent has left that call, so it is private.`);
    }
    case "line.spoken":
      return event.payload.by_agent ? describeTelling(state, event.payload.call_id, inEnglish(event.payload)) : undefined;
    case "call.ended":
      return describeEnd(state, subject);
    case "redirect.undelivered":
      if (event.payload.news === "look") return undefined;
      return plain(`${nameOf(state, event.payload.call_id)} did not hear the news.`);
    default:
      return undefined;
  }
}

function describeSighting(state: SearchState, subject: string, sighting: Scored): Told {
  const name = nameOf(state, sighting.call_id);
  const claim = `${name} reports ${subject} at ${sighting.place.name}.`;
  switch (sighting.assessment.verdict) {
    case "confirmed":
      return news(`${name} has found ${subject} at ${sighting.place.name}. Two people now agree.`);
    case "check":
      return news(`${claim} One searcher will check.`);
    case "stored":
      return plain(
        sighting.assessment.reasons.some(({ code }) => code === "older_than_last_known")
          ? `${claim} That was before he was last seen, so it changes nothing.`
          : `${claim} It is too uncertain to send anyone.`,
      );
    case "rejected":
      return plain(`${claim} No one is sent, because ${whyRejected(sighting.assessment.reasons.map(({ code }) => code))}.`);
  }
}

function describeOrder(state: SearchState, subject: string, { call_id: callId, place, news: kind }: Ordered): Told {
  const call = state.calls.find(({ id }) => id === callId);
  const name = nameOf(state, callId);
  if (kind === "look") return plain(`${subject} often goes to ${place.name}, so ${name} is asked to look there first.`);
  if (kind === "coach") return news(`${name} will hear how to stay with ${subject}.`);
  if (kind === "family") return news(`${name} will be connected with the family.`);
  if (call?.speaker === "caller") return news(`${name} is still talking. The agent waits to pass on the news.`);
  if (kind === "thanks") return news(`${name} will hear that the report was right.`);
  return news(kind === "confirmed" ? `${name} will hear it next.` : `${name} is the nearest and will hear it next.`);
}

/** The moment the whole project is about: one call changes another. */
function describeTelling(state: SearchState, callId: string, text: string): Told | undefined {
  const waiting = waitingFor(state, callId);
  if (!waiting || !text.includes(waiting.place.name)) return undefined;
  return news(`The agent tells ${nameOf(state, callId)} about ${waiting.place.name}, in the middle of the call.`);
}

function describeEnd(state: SearchState, subject: string): Told | undefined {
  if (state.calls.some(({ ended }) => !ended)) return undefined;
  if (!state.firstReportAt || !state.foundAt) return plain("Everybody has hung up.");
  const seconds = Math.round((Date.parse(state.foundAt) - Date.parse(state.firstReportAt)) / 1000);
  return news(`${subject} was found ${seconds} seconds after the first report.`);
}

const plain = (text: string): Told => ({ text, isNews: false });
const news = (text: string): Told => ({ text, isNews: true });
