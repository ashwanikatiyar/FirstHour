"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useRef } from "react";
import { ROUTES } from "@/constants/routes";
import type { Cast } from "@/mappers/drill";
import { getPhone } from "@/services/drills";
import styles from "./StartPage.module.css";
import { Street } from "./Street";
import { useStartDrill } from "./useStartDrill";

interface Choice {
  cast: Cast;
  action: string;
  text: string;
  needsPhone: boolean;
}

const CHOICES: Choice[] = [
  {
    cast: "everyone",
    action: "Watch a search",
    text: "Four simulated neighbors are on the phone at once. It takes about a minute and a half.",
    needsPhone: false,
  },
  {
    cast: "helpers",
    action: "Call in as a witness",
    text: "Use your own phone to say where you saw Walter, in English, Spanish or Hindi. Two simulated searchers act on what you say.",
    needsPhone: true,
  },
  {
    cast: "nobody",
    action: "Use two phones",
    text: "One of you reports a sighting, the other searches. Nobody is simulated.",
    needsPhone: true,
  },
];

export function StartPage() {
  const { start, starting, slow, problem } = useStartDrill();
  const phone = useQuery({ queryKey: ["phone"], queryFn: ({ signal }) => getPhone(signal) });
  const flyer = useRef<HTMLElement>(null);
  const phoneClosed = phone.data?.open === false;

  return (
    <main className={styles.page}>
      <section ref={flyer} className={styles.flyer} aria-labelledby="missing">
        <div className={styles.words}>
        <h1 id="missing">Walter went out twenty minutes ago</h1>
        <p className={styles.lead}>
          He has dementia, white hair and a <span className={styles.cardigan}>blue cardigan</span>. FirstHour phones his
          neighbors all at once. What one of them says changes what the others hear.
        </p>
        <p className={styles.invented}>Walter is invented, and this is a practice drill.</p>
        </div>
        <Street area={flyer} />
      </section>

      <section className={styles.start} aria-labelledby="start">
        <h2 id="start">Start the search</h2>
        <ul className={styles.choices}>
          {CHOICES.map(({ cast, action, text, needsPhone }) => {
            return (
              <li key={cast}>
                <button type="button" onClick={() => start(cast)} disabled={(needsPhone && phoneClosed) || starting !== undefined}>
                  {starting === cast ? "Starting…" : action}
                </button>
                <p>{text}</p>
              </li>
            );
          })}
        </ul>
        {phoneClosed && <p>The phone line is closed right now, but you can still watch a search.</p>}
        <p className={styles.status} role="status">
          {slow && "The server was asleep and is waking up. This can take up to a minute."}
        </p>
        {problem && (
          <p className={styles.problem} role="alert">
            {problem}
          </p>
        )}
      </section>

      <footer className={styles.footer}>
        <nav aria-label="More">
          <ul className={styles.more}>
            <li>
              <Link href={ROUTES.replay}>Replay a finished drill</Link>
            </li>
            <li>
              <Link href={ROUTES.join}>How neighbors join</Link>
            </li>
            <li>
              <Link href={ROUTES.family}>How a real search starts</Link>
            </li>
          </ul>
        </nav>
        <p>FirstHour does not replace emergency services. If someone is missing or in danger, call 911.</p>
      </footer>
    </main>
  );
}
