import { z } from "zod";

const point = z.object({ lat: z.number(), lng: z.number() });
const place = z.object({ name: z.string(), point });

const call = z.object({ call_id: z.string() });
const sighting = z.object({
  id: z.string(),
  call_id: z.string(),
  place,
  assessment: z
    .object({
      score: z.number(),
      verdict: z.enum(["rejected", "stored", "check", "confirmed"]),
      reasons: z.array(z.object({ code: z.string(), points: z.number() })),
    })
    .optional(),
});
const news = z.enum(["look", "check", "confirmed", "thanks", "coach", "family"]);
const redirect = z.object({
  id: z.string(),
  sighting_id: z.string(),
  call_id: z.string(),
  place,
  news,
  waited_ms: z.number().optional(),
  reason: z.string().optional(),
});

/** What each kind of event carries. */
const payloads = {
  "search.started": z.object({
    name: z.string(),
    appearance: z.string(),
    is_drill: z.boolean(),
    last_seen: place,
    last_seen_at: z.iso.datetime(),
    landmarks: z.array(place.extend({ id: z.string() })),
    found: z.boolean().optional(),
    resumed: z.boolean().optional(),
  }),
  "call.started": call.extend({ name: z.string().optional(), simulated: z.boolean(), position: point.optional() }),
  "call.ended": call,
  "voice.changed": call.extend({ speaker: z.enum(["nobody", "caller", "agent"]) }),
  "line.spoken": call.extend({ by_agent: z.boolean(), text: z.string(), language: z.string().optional(), translation: z.string().optional() }),
  "searcher.available": call.extend({ position: point }),
  "sighting.reported": sighting,
  "sighting.scored": sighting.required({ assessment: true }),
  "family.joined": call.extend({ name: z.string() }),
  "place.empty": call.extend({ place, news }),
  "sighting.not_found": z.object({ id: z.string(), call_id: z.string(), by: z.string(), place }),
  "redirect.ordered": redirect,
  "redirect.spoken": redirect,
  "redirect.undelivered": redirect,
  "search.closed": z.object({}),
} as const;

type Payloads = typeof payloads;
export type EventType = keyof Payloads;

const base = z.object({ version: z.literal(1), sequence: z.number().int().positive(), occurred_at: z.iso.datetime() });

/** The envelope alone, for events this version of the site does not know. */
export const envelopeSchema = base.extend({ type: z.string(), payload: z.unknown() });

export type EventDto = {
  [T in EventType]: { type: T; sequence: number; occurredAt: string; payload: z.infer<Payloads[T]> };
}[EventType];

export interface UnknownEventDto {
  type: "unknown";
  sequence: number;
}

/**
 * Checks one live message. An event this version of the site cannot read still
 * counts, so its number is returned. It throws if there is not even that.
 */
export function parseEvent(text: string): EventDto | UnknownEventDto {
  const envelope = envelopeSchema.parse(JSON.parse(text));
  const { type, sequence } = envelope;
  const payload = Object.hasOwn(payloads, type) ? payloads[type as EventType].safeParse(envelope.payload) : undefined;
  if (!payload?.success) return { type: "unknown", sequence };
  return { type, sequence, occurredAt: envelope.occurred_at, payload: payload.data } as EventDto;
}
