import { type EventDto, parseEvent } from "@/dto/event";
import recording from "../../public/example/drill.json";

/** A whole drill, recorded from the real server with scripts/record-drill.mjs. */
export const drillEvents = recording.map((message) => {
  const event = parseEvent(JSON.stringify(message));
  if (event.type === "unknown") throw new Error(`the site cannot read ${message.type}`);
  return event satisfies EventDto;
});
