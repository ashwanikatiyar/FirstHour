import type { ReactNode } from "react";
import { CallList } from "./CallList";
import { MapPanel } from "./MapPanel";
import type { SearchState } from "./model";
import styles from "./SearchScreen.module.css";
import { Story } from "./Story";

interface Props {
  state: SearchState;
  /** Below the heading. */
  about: ReactNode;
  /** Above the calls. */
  children?: ReactNode;
}

/** A search as calls, a map and words, whether it is live or a replay. */
export function SearchView({ state, about, children }: Props) {
  const name = state.subject?.name;
  const heading = name ? (state.found ? `${name} is found` : `Looking for ${name}`) : "Joining the search";
  return (
    <main className={styles.screen}>
      <header className={styles.header}>
        <h1 className={state.found ? styles.found : undefined}>{heading}</h1>
        {about}
      </header>
      {/* It scrolls, so the keyboard must be able to reach it. */}
      <div className={styles.calls} role="region" aria-label="Calls" tabIndex={0}>
        {children}
        <CallList state={state} />
      </div>
      <MapPanel state={state} className={styles.map} />
      <Story items={state.story} className={styles.story} />
    </main>
  );
}
