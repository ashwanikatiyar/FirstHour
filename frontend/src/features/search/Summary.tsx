import Link from "next/link";
import { ROUTES } from "@/constants/routes";
import styles from "./Summary.module.css";

export function Summary({ points }: { points: string[] }) {
  if (points.length === 0) return null;
  return (
    <section className={styles.summary} aria-labelledby="summary">
      <h3 id="summary">What each call changed</h3>
      <ul>
        {points.map((point) => (
          <li key={point}>{point}</li>
        ))}
      </ul>
      <Link href={ROUTES.home}>Start another drill</Link>
    </section>
  );
}
