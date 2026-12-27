import { type RefObject, useEffect, useRef, useState, useSyncExternalStore } from "react";
import { logger } from "@/lib/logger";
import type { StreetView } from "@/lib/street/open";
import styles from "./Street.module.css";

/**
 * Walter's street, drawn behind everything else in `area`. It is only for the
 * eye: the page says everything that matters in words.
 */
export function Street({ area }: { area: RefObject<HTMLElement | null> }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const room = useRef<HTMLDivElement>(null);
  const [view, setView] = useState<StreetView>();
  const [chosen, setChosen] = useState<boolean>();
  const calm = useSyncExternalStore(followMotion, prefersCalm, () => true);
  const playing = chosen ?? !calm;

  useEffect(() => {
    let closed = false;
    let opened: StreetView | undefined;
    async function open(canvas: HTMLCanvasElement, room: HTMLElement, area: HTMLElement) {
      try {
        const { openStreet } = await import("@/lib/street/open");
        if (closed) return;
        opened = openStreet({ canvas, room, area, playing: false });
        setView(opened);
      } catch (error) {
        logger.warn("the street could not be drawn", error); // the page works without it
      }
    }
    if (canvas.current && room.current && area.current) void open(canvas.current, room.current, area.current);
    return () => {
      closed = true;
      opened?.destroy();
    };
  }, [area]);

  useEffect(() => view?.setPlaying(playing), [view, playing]);

  return (
    <>
      <canvas ref={canvas} className={styles.street} aria-hidden="true" />
      <div ref={room} className={styles.room}>
        {view && (
          <p className={styles.controls}>
            <button type="button" onClick={() => view.ring()} disabled={!playing}>
              Ring a neighbor
            </button>
            <button type="button" onClick={() => setChosen(!playing)}>
              {playing ? "Pause the street" : "Play the street"}
            </button>
          </p>
        )}
      </div>
    </>
  );
}

const QUERY = "(prefers-reduced-motion: reduce)";
const prefersCalm = () => window.matchMedia(QUERY).matches;

function followMotion(changed: () => void) {
  const media = window.matchMedia(QUERY);
  media.addEventListener("change", changed);
  return () => media.removeEventListener("change", changed);
}
