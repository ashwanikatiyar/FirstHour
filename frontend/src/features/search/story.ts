import type { EventDto } from "@/dto/event";
import { type SearchState, nameOf, waitingFor } from "./model";

interface Told {
  text: string;
  isNews: boolean;
}

type Scored = Extract<EventDto, { type: "sighting.scored" }>["payload"];

type Ordered = Extract<EventDto, { type: "redirect.ordered" }>["payload"];

const REJECTED: Record<string, string> = {
  not_reachable_on_foot: "Nobody could have walked that far, so no one is sent.",
  time_in_future: "The time cannot be right, so no one is sent.",
  invalid_place: "The place cannot be right, so no one is sent.",
};

/** Says what an event means, in one or two plain sentences. */
export function describe(state: SearchState, event: EventDto): Told | undefined {
  const subject = state.subject?.name ?? "The missing person";
  switch (event.type) {
    case "search.started":
      return plain(`${subject} is missing. Last seen at ${event.payload.last_seen.name}.`);
    case "searcher.available":
      return plain(`${nameOf(state, event.payload.call_id)} is out looking.`);
    case "sighting.scored":
      return describeSighting(state, subject, event.payload);
    case "sighting.not_found":
      return plain(`${nameOf(state, event.payload.by)} found nobody at ${event.payload.place.name}. That report no longer counts.`);
    case "redirect.ordered":
      return describeOrder(state, event.payload);
    case "redirect.spoken": {
      const waited = Math.round((event.payload.waited_ms ?? 0) / 1000);
      const name = nameOf(state, event.payload.call_id);
      return news(
        waited >= 2
          ? `${name} knows. The agent held the news for ${waited} seconds so nobody was cut off.`
          : `${name} knows.`,
      );
    }
    case "line.spoken":
      return event.payload.by_agent ? describeTelling(state, event.payload.call_id, event.payload.text) : undefined;
    case "call.ended":
      return describeEnd(state, subject);
    case "redirect.undelivered":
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
      return plain(`${claim} It is too uncertain to send anyone.`);
    case "rejected": {
      const why = sighting.assessment.reasons.map(({ code }) => REJECTED[code]).find(Boolean);
      return plain(`${claim} ${why ?? "It cannot be right, so no one is sent."}`);
    }
  }
}

function describeOrder(state: SearchState, { call_id: callId, confirmed, thanks }: Ordered): Told {
  const call = state.calls.find(({ id }) => id === callId);
  const name = nameOf(state, callId);
  if (call?.speaker === "caller") return news(`${name} is still talking. The agent waits to pass on the news.`);
  if (thanks) return news(`${name} will hear that the report was right.`);
  return news(confirmed ? `${name} will hear it next.` : `${name} is the nearest and will hear it next.`);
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
