import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { messageOf } from "@/lib/errors";
import type { StartedSearch } from "@/mappers/community";
import { closeSearch } from "@/services/community";
import styles from "./EndSearch.module.css";

/** Lets the family end a real search. It asks once more, because it cannot be undone. */
export function EndSearch({ search, name = "They" }: { search: StartedSearch; name?: string }) {
  const [asking, setAsking] = useState(false);
  const end = useMutation({ mutationFn: closeSearch });
  return (
    <section className={styles.end} aria-label="End the search">
      {asking ? (
        <>
          <p>Everybody who is still on the phone will be told to stop looking.</p>
          <div className={styles.actions}>
            <button type="button" onClick={() => end.mutate(search)} disabled={end.isPending || end.isSuccess}>
              End the search
            </button>
            <button type="button" onClick={() => setAsking(false)}>
              Keep looking
            </button>
          </div>
          {end.error && <p role="alert">{messageOf(end.error)}</p>}
        </>
      ) : (
        <button type="button" onClick={() => setAsking(true)}>
          {name} is safe
        </button>
      )}
    </section>
  );
}
