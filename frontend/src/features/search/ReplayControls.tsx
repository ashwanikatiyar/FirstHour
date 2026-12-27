import { REPLAY_SPEEDS } from "@/constants/limits";
import styles from "./ReplayControls.module.css";
import type { usePlayer } from "./usePlayer";

export function ReplayControls({ player }: { player: ReturnType<typeof usePlayer> }) {
  const { position, duration, playing, speed, setSpeed, seek, toggle, skip } = player;
  return (
    <section className={styles.controls} aria-label="Replay">
      <div className={styles.buttons}>
        <button type="button" onClick={toggle}>
          {playing ? "Pause" : position >= duration ? "Play again" : "Play"}
        </button>
        <button type="button" onClick={skip} disabled={!skip}>
          Next change
        </button>
        <label className={styles.speed}>
          Speed
          <select value={speed} onChange={({ target }) => setSpeed(Number(target.value))}>
            {REPLAY_SPEEDS.map((option) => (
              <option key={option} value={option}>
                {option}×
              </option>
            ))}
          </select>
        </label>
      </div>
      <input
        type="range"
        aria-label="Position"
        aria-valuetext={`${clock(position)} of ${clock(duration)}`}
        min={0}
        max={duration}
        step={1000}
        value={position}
        onChange={({ target }) => seek(Number(target.value))}
      />
      <p className={styles.time}>
        {clock(position)} of {clock(duration)}
      </p>
    </section>
  );
}

function clock(ms: number): string {
  const seconds = Math.floor(ms / 1000);
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}
