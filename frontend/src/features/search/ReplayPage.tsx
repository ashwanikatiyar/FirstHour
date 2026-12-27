"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useEffect, useState } from "react";
import { Notice } from "@/components/Notice";
import { ROUTES } from "@/constants/routes";
import type { EventDto } from "@/dto/event";
import { type WatchLink, fromWatchLink } from "@/mappers/watchLink";
import { type Connection, watchSearch } from "@/services/live";
import { loadExample } from "@/services/replay";
import { ReplayControls } from "./ReplayControls";
import { SearchView } from "./SearchView";
import { useAddress } from "./useAddress";
import { usePlayer } from "./usePlayer";

/** Replays a finished drill, or a recorded example if the address names none. */
export function ReplayPage() {
  const address = useAddress();
  if (!address) return null; // while the page is being built, there is no address
  const link = fromWatchLink(address.search, address.hash);
  return link ? <OwnDrill key={link.searchId} link={link} /> : <Example />;
}

function Example() {
  const example = useQuery({ queryKey: ["example"], queryFn: ({ signal }) => loadExample(signal), staleTime: Infinity });
  if (example.isError) return <Notice title="The recording could not be loaded" text="Check your connection, then open this page again." />;
  if (!example.data) return null;
  return <Replay events={example.data} about="A recorded drill. Every person in it is simulated." />;
}

function OwnDrill({ link: { searchId, viewToken } }: { link: WatchLink }) {
  const [events, setEvents] = useState<EventDto[]>([]);
  const [connection, setConnection] = useState<Connection>("connecting");
  useEffect(() => {
    const seen: EventDto[] = [];
    return watchSearch({
      searchId,
      token: viewToken,
      onConnection: setConnection,
      onEvent(event) {
        seen.push(event);
        setEvents([...seen]);
      },
    });
  }, [searchId, viewToken]);

  if (events.length === 0) {
    const gone = connection === "refused" || connection === "ended";
    return gone ? <Notice title="This drill is no longer kept" text="A drill can be replayed for 30 minutes after it starts." /> : null;
  }
  return <Replay events={events} about="A replay of your drill." />;
}

function Replay({ events, about }: { events: EventDto[]; about: string }) {
  const player = usePlayer(events);
  return (
    <SearchView
      state={player.state}
      about={
        <p>
          {about} <Link href={ROUTES.home}>Start a new one</Link>
        </p>
      }
    >
      <ReplayControls player={player} />
    </SearchView>
  );
}
