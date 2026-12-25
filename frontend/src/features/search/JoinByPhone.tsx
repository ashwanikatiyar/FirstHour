import { useQuery } from "@tanstack/react-query";
import type { Cast } from "@/mappers/drill";
import { getPhone } from "@/services/drills";
import styles from "./JoinByPhone.module.css";

const WHAT_TO_SAY: Record<Cast, string> = {
  everyone: "",
  helpers: "Then say what you saw, for example: “A man in a blue cardigan was at the church five minutes ago.”",
  nobody: "Then one of you offers to look, for example near the library. The other says where they saw Walter.",
};

/** Tells a visitor how to join this drill with their phone. */
export function JoinByPhone({ code, cast }: { code: string; cast: Cast }) {
  const { data: phone, isError } = useQuery({ queryKey: ["phone"], queryFn: ({ signal }) => getPhone(signal) });
  if (isError || phone?.open === false) {
    return <p className={styles.closed}>The phone line is closed right now, so nobody can call in.</p>;
  }
  if (!phone) return null;
  return (
    <section className={styles.join} aria-labelledby="join">
      <h2 id="join">
        Call{" "}
        <a href={phone.link} className={styles.number}>
          {phone.label}
        </a>
      </h2>
      <p>
        Enter the code <strong className={styles.code}>{code}</strong>
      </p>
      <p>{WHAT_TO_SAY[cast]}</p>
      <p className={styles.privacy}>Your words appear on this page while the drill runs. FirstHour does not record or keep them.</p>
    </section>
  );
}
