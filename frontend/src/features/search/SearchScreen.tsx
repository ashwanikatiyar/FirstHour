import Link from "next/link";
import { Notice } from "@/components/Notice";
import { ROUTES } from "@/constants/routes";
import { type WatchLink, toWatchLink } from "@/mappers/watchLink";
import { EndSearch } from "./EndSearch";
import { JoinByPhone } from "./JoinByPhone";
import styles from "./SearchScreen.module.css";
import { SearchView } from "./SearchView";
import { useSearch } from "./useSearch";

export function SearchScreen({ link }: { link: WatchLink }) {
  const { state, connection } = useSearch(link.searchId, link.viewToken);
  const { code, cast } = link;
  const isDrill = cast !== undefined;

  if (connection === "refused") {
    return (
      <Notice
        title="This link has expired"
        text={isDrill ? "A drill can be watched for 30 minutes after it starts." : "A search can be watched for 12 hours after it starts."}
      />
    );
  }
  if (connection === "ended" && !state.subject) {
    return <Notice title={isDrill ? "This drill is over" : "This search is over"} text="Its calls and map are no longer kept." />;
  }

  const realCalls = state.calls.filter((call) => !call.simulated).length;
  const showCode = code !== undefined && cast !== undefined && cast !== "everyone" && realCalls < (cast === "helpers" ? 1 : 2);
  const everybodyLeft = state.calls.length > 0 && state.calls.every(({ ended }) => ended);

  return (
    <SearchView
      state={state}
      about={
        <>
          {isDrill ? (
            <p>
              Practice drill. <Link href={ROUTES.home}>Start another</Link>
              {everybodyLeft && connection !== "ended" && (
                <>
                  {" or "}
                  <Link href={toWatchLink(link, ROUTES.replay)}>replay this one</Link>
                </>
              )}
            </p>
          ) : (
            <p>This is a real search. Nothing people say is shown here.</p>
          )}
          <p role="status" className={styles.connection}>
            {connection === "reconnecting" && "The connection was lost. Trying again."}
            {connection === "ended" && (isDrill ? "This drill is over." : "This search is over. Everybody on the phone was told.")}
          </p>
        </>
      }
    >
      {showCode && <JoinByPhone code={code} cast={cast} />}
      {!isDrill && connection !== "ended" && <EndSearch search={link} name={state.subject?.name} />}
    </SearchView>
  );
}
