import { EXAMPLE_DRILL_PATH } from "@/constants/api";
import { type EventDto, parseEvent } from "@/dto/event";

/** Loads a recorded drill that is part of the website, so it needs no server. */
export async function loadExample(signal?: AbortSignal): Promise<EventDto[]> {
  const response = await fetch(EXAMPLE_DRILL_PATH, { signal });
  if (!response.ok) throw new Error(`the example answered ${response.status}`);
  const messages: unknown = await response.json();
  if (!Array.isArray(messages)) throw new Error("the example is not a list");
  return messages.map((message) => parseEvent(JSON.stringify(message))).filter((event) => event.type !== "unknown");
}
