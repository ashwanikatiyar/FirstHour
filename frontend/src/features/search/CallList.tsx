import { useRef } from "react";
import { CallCard } from "./CallCard";
import styles from "./CallList.module.css";
import { type SearchState, linksOf, nameOf, waitingFor } from "./model";
import { Summary } from "./Summary";
import { summarize } from "./summarize";
import { Wires } from "./Wires";

/** Every call, with a wire between two calls when news travels. */
export function CallList({ state }: { state: SearchState }) {
  const list = useRef<HTMLOListElement>(null);
  const links = linksOf(state);
  return (
    <section>
      <h2 className="visually-hidden">Calls</h2>
      <Summary points={summarize(state)} />
      {state.calls.length === 0 && <p className={styles.empty}>Nobody is on the phone yet.</p>}
      <div className={styles.wired}>
        <Wires list={list} links={links} />
        <ol ref={list} className={styles.list}>
          {state.calls.map((call) => {
            const link = links.find(({ to }) => to === call.id);
            return (
              <CallCard
                key={call.id}
                call={call}
                waiting={waitingFor(state, call.id)}
                newsFrom={link && nameOf(state, link.from)}
              />
            );
          })}
        </ol>
      </div>
    </section>
  );
}
