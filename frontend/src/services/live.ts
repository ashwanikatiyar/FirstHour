import { env } from "@/config/env";
import { API_PATHS, CLOSE_CODES, RECONNECT_DELAYS_MS } from "@/constants/api";
import { type EventDto, type UnknownEventDto, parseEvent } from "@/dto/event";
import { logger } from "@/lib/logger";

export type Connection = "connecting" | "live" | "reconnecting" | "ended" | "refused";

interface Watch {
  searchId: string;
  token: string;
  onEvent(event: EventDto): void;
  onConnection(state: Connection): void;
}

/**
 * Follows a search live and returns a function that stops. After a lost
 * connection, or if an event is missing, it continues from the last event it
 * has, so the page never shows a gap.
 */
export function watchSearch({ searchId, token, onEvent, onConnection }: Watch): () => void {
  let last = 0;
  let failures = 0;
  let stopped = false;
  let socket: WebSocket | undefined;
  let retry: ReturnType<typeof setTimeout> | undefined;

  function open() {
    const current = new WebSocket(env.apiUrl.replace(/^http/, "ws") + API_PATHS.watch(searchId));
    socket = current;
    current.onopen = () => current.send(JSON.stringify({ token, after: last }));
    current.onmessage = (message) => {
      if (current !== socket || stopped) return;
      let event: EventDto | UnknownEventDto;
      try {
        event = parseEvent(String(message.data));
      } catch (error) {
        logger.warn("ignored a live message that is not valid", error);
        return;
      }
      if (event.sequence <= last) return;
      // A restarted server leaves a gap before it says that the search goes on.
      const resumed = event.type === "search.started" && event.payload.resumed;
      if (event.sequence !== last + 1 && !resumed) {
        reconnect(current);
        return;
      }
      last = event.sequence;
      failures = 0;
      onConnection("live");
      if (event.type !== "unknown") onEvent(event);
    };
    current.onclose = ({ code }) => {
      if (current !== socket || stopped) return;
      if (code === CLOSE_CODES.ended) onConnection("ended");
      else if (code === CLOSE_CODES.refused) onConnection("refused");
      else reconnect(current);
    };
  }

  function reconnect(broken: WebSocket) {
    socket = undefined; // later messages from the broken one are ignored
    broken.close();
    onConnection("reconnecting");
    const delay = RECONNECT_DELAYS_MS[Math.min(failures, RECONNECT_DELAYS_MS.length - 1)];
    failures++;
    retry = setTimeout(open, delay);
  }

  onConnection("connecting");
  open();
  return () => {
    stopped = true;
    clearTimeout(retry);
    socket?.close();
  };
}
