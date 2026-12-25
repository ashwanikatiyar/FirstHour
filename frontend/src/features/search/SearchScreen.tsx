import Link from "next/link";
import { Notice } from "@/components/Notice";
import { ROUTES } from "@/constants/routes";
import type { WatchLink } from "@/mappers/watchLink";
import { CallList } from "./CallList";
import { JoinByPhone } from "./JoinByPhone";
import { MapPanel } from "./MapPanel";
import { Story } from "./Story";
import styles from "./SearchScreen.module.css";
import { useSearch } from "./useSearch";

export function SearchScreen({ link }: { link: WatchLink }) {
  const { state, connection } = useSearch(link.searchId, link.viewToken);

  if (connection === "refused") {
    return <Notice title="This link has expired" text="A drill can be watched for 30 minutes after it starts." />;
  }
  if (connection === "ended" && !state.subject) {
    return <Notice title="This drill is over" text="Its calls and map are no longer kept." />;
  }

  const realCalls = state.calls.filter((call) => !call.simulated).length;
  const showCode = link.cast !== "everyone" && realCalls < (link.cast === "helpers" ? 1 : 2);
  const heading = state.subject ? (state.found ? `${state.subject.name} is found` : `Looking for ${state.subject.name}`) : "Joining the search";

  return (
    <main className={styles.screen}>
      <header className={styles.header}>
        <h1 className={state.found ? styles.found : undefined}>{heading}</h1>
        <p>
          Practice drill. <Link href={ROUTES.home}>Start another</Link>
        </p>
        <p role="status" className={styles.connection}>
          {connection === "reconnecting" && "The connection was lost. Trying again."}
          {connection === "ended" && "This drill is over."}
        </p>
      </header>
      {/* It scrolls, so the keyboard must be able to reach it. */}
      <div className={styles.calls} role="region" aria-label="Calls" tabIndex={0}>
        {showCode && <JoinByPhone code={link.code} cast={link.cast} />}
        <CallList state={state} />
      </div>
      <MapPanel state={state} className={styles.map} />
      <Story items={state.story} className={styles.story} />
    </main>
  );
}
