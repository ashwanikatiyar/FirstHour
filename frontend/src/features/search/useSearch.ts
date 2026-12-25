import { useEffect, useReducer, useState } from "react";
import type { EventDto } from "@/dto/event";
import { type Connection, watchSearch } from "@/services/live";
import { emptySearch, reduce } from "./model";

/** Follows a search for as long as the component is on the page. */
export function useSearch(searchId: string, token: string) {
  const [state, dispatch] = useReducer(
    (current: typeof emptySearch, event: EventDto | "reset") => (event === "reset" ? emptySearch : reduce(current, event)),
    emptySearch,
  );
  const [connection, setConnection] = useState<Connection>("connecting");

  useEffect(() => {
    dispatch("reset"); // the server sends everything again to a new connection
    return watchSearch({ searchId, token, onEvent: dispatch, onConnection: setConnection });
  }, [searchId, token]);

  return { state, connection };
}
