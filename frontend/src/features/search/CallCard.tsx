import { LINES_SHOWN } from "@/constants/limits";
import styles from "./CallCard.module.css";
import { type Call, type Redirect, isHearing } from "./model";

interface Props {
  call: Call;
  waiting?: Redirect;
  newsFrom?: string;
}

export function CallCard({ call, waiting, newsFrom }: Props) {
  const role = [call.simulated && "Simulated", call.searching && "out looking"].filter(Boolean).join(", ");
  const greeting = call.lines.find(({ byAgent }) => byAgent);
  return (
    <li className={styles.card} data-call={call.id} data-ended={call.ended && !call.family} data-news={Boolean(newsFrom)}>
      <div className={styles.head}>
        <h3>{call.name}</h3>
        <p>{role}</p>
        <p className={styles.speaker} data-speaker={call.speaker}>
          {speakerText(call)}
        </p>
      </div>
      <ol className={styles.lines}>
        {call.lines.slice(-LINES_SHOWN).map((line) => (
          <li key={line.sequence} data-agent={line.byAgent} data-greeting={line === greeting}>
            <span className={styles.who}>{line.byAgent ? "Agent" : call.name}</span>
            <span lang={line.language}>{line.text}</span>
            {line.translation && <span className={styles.translation}>In English: {line.translation}</span>}
          </li>
        ))}
      </ol>
      {call.family && <p className={styles.news}>{call.family}
          {call.simulated && ", also simulated,"} is on the line. The agent has left, so this part is private.</p>}
      {waiting && <p className={styles.news}>{newsText(call, waiting, newsFrom ?? "another call")}</p>}
    </li>
  );
}

function newsText(call: Call, waiting: Redirect, source: string): string {
  if (call.speaker === "caller") return `News from ${source} is waiting until ${call.name} stops talking.`;
  return isHearing(call, waiting) ? `Hearing the news from ${source}.` : `News from ${source} is next.`;
}

function speakerText({ ended, speaker, name, family }: Call): string {
  if (family) return `Talking to ${family}`;
  if (ended) return "Call ended";
  if (speaker === "agent") return "Agent is talking";
  if (speaker === "caller") return `${name} is talking`;
  return "On the line";
}
