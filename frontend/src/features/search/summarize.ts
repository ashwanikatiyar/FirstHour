import { type SearchState, nameOf } from "./model";
import { whyRejected } from "./story";

/** Says what one call changed in another, once every call is over. */
export function summarize(state: SearchState): string[] {
  const over = state.calls.length > 0 && state.calls.every(({ ended }) => ended);
  if (!over) return [];

  const points: string[] = [];
  const heard = state.redirects.filter((redirect) => redirect.state === "heard");
  for (const { sightingId, callId, news, waitedMs } of heard) {
    const source = state.sightings.find(({ id }) => id === sightingId);
    if (!source || (news !== "check" && news !== "confirmed")) continue;
    const seconds = Math.round(waitedMs / 1000);
    const name = nameOf(state, callId);
    const held = seconds >= 2 ? ` The agent held it for ${seconds} seconds, until ${name} had finished talking.` : "";
    points.push(`What ${nameOf(state, source.callId)} saw reached ${name} in the middle of another call.${held}`);
  }
  for (const { callId, verdict, reasons, place } of state.sightings) {
    if (verdict === "rejected") points.push(`${nameOf(state, callId)}'s report moved nobody, because ${whyRejected(reasons)}.`);
    if (verdict === "not_found") points.push(`${nameOf(state, callId)}'s report was dropped, because nobody was at ${place.name}.`);
  }
  if (state.firstReportAt && state.foundAt && state.subject) {
    const seconds = Math.round((Date.parse(state.foundAt) - Date.parse(state.firstReportAt)) / 1000);
    points.push(`${state.subject.name} was found ${seconds} seconds after the first report.`);
  }
  return points;
}
