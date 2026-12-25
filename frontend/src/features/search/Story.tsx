import styles from "./Story.module.css";
import type { StoryItem } from "./model";

/** Says what is happening in words, so nothing depends on seeing the map. */
export function Story({ items, className }: { items: StoryItem[]; className?: string }) {
  const latest = items.at(-1);
  return (
    <section aria-label="What is happening" className={`${styles.story} ${className ?? ""}`}>
      <p className={styles.latest} data-news={latest?.isNews ?? false} aria-live="polite">
        {latest?.text ?? "Waiting for the first call."}
      </p>
      {items.length > 1 && (
        <details>
          <summary>Everything so far</summary>
          <ol tabIndex={0} aria-label="Everything so far, newest first">
            {items.toReversed().map(({ sequence, at, text }) => (
              <li key={sequence}>
                <time dateTime={at}>{clock.format(new Date(at))}</time>
                {text}
              </li>
            ))}
          </ol>
        </details>
      )}
    </section>
  );
}

const clock = new Intl.DateTimeFormat("en-US", { hour: "numeric", minute: "2-digit", second: "2-digit" });
