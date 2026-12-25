import Link from "next/link";
import { ROUTES } from "@/constants/routes";
import styles from "./Notice.module.css";

/** A whole page for when there is nothing else to show. */
export function Notice({ title, text }: { title: string; text: string }) {
  return (
    <main className={styles.notice}>
      <h1>{title}</h1>
      <p>{text}</p>
      <Link href={ROUTES.home}>Start a new drill</Link>
    </main>
  );
}
