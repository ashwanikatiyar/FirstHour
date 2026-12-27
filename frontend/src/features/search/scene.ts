import type { MapScene } from "@/lib/map/view";
import type { Point } from "@/lib/point";
import type { SearchState } from "./model";

/** Chooses what the map shows. */
export function toScene(state: SearchState): MapScene {
  const { subject, calls, sightings, redirects } = state;
  const reports = sightings
    .filter(({ verdict, place }) => verdict !== "confirmed" && !(subject && same(place.point, subject.lastSeen.point)))
    .map(({ id, place, verdict }) => ({
      id,
      label: subject ? `${subject.name} reported here` : "Reported here",
      point: place.point,
      trusted: verdict === "check",
    }));
  const taken = [...reports.map(({ point }) => point), ...(subject ? [subject.lastSeen.point] : [])];

  return {
    landmarks: state.landmarks,
    people: calls.flatMap(({ id, name, position, searching, ended, family }) =>
      position && (!ended || family) ? [{ id, name, point: position, searching }] : [],
    ),
    lastKnown: subject && {
      label: state.found ? `${subject.name} is here` : `${subject.name} was last seen here`,
      point: subject.lastSeen.point,
      found: state.found,
    },
    reports: reports.filter(({ point }, index) => taken.findIndex((other) => same(other, point)) === index),
    routes: redirects.flatMap(({ id, callId, place, news, state: heard }) => {
      const from = calls.find((call) => call.id === callId)?.position;
      const sent = news === "check" || news === "confirmed";
      return from && sent && heard !== "missed" ? [{ id, from, to: place.point, known: heard === "heard" }] : [];
    }),
  };
}

const same = (a: Point, b: Point) => a.lat === b.lat && a.lng === b.lng;
