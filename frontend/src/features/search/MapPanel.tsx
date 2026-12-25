import { useEffect, useRef, useState } from "react";
import { logger } from "@/lib/logger";
import type { MapView } from "@/lib/map/view";
import styles from "./MapPanel.module.css";
import type { SearchState } from "./model";
import { toScene } from "./scene";

type Problem = "no-map" | "no-streets";

const PROBLEMS: Record<Problem, string> = {
  "no-map": "This browser cannot draw the map. The text below says everything it would show.",
  "no-streets": "Streets could not be loaded. The positions are still right.",
};

export function MapPanel({ state, className }: { state: SearchState; className?: string }) {
  const container = useRef<HTMLDivElement>(null);
  const [view, setView] = useState<MapView>();
  const [problem, setProblem] = useState<Problem>();

  useEffect(() => {
    let closed = false;
    let opened: MapView | undefined;
    async function open(element: HTMLElement) {
      try {
        // The map library is large, so it is loaded only when it is needed.
        const { openMap } = await import("@/lib/map/maplibre");
        opened = await openMap({ container: element, onStreetsMissing: () => setProblem("no-streets") });
        if (closed) opened.destroy();
        else setView(opened);
      } catch (error) {
        logger.warn("the map could not be opened", error);
        if (!closed) setProblem("no-map");
      }
    }
    if (container.current) void open(container.current);
    return () => {
      closed = true;
      opened?.destroy();
    };
  }, []);

  useEffect(() => view?.draw(toScene(state)), [view, state]);

  return (
    <section aria-label="Map" className={`${styles.panel} ${className ?? ""}`}>
      <div className={styles.frame}>
        <div ref={container} className={styles.map} />
      </div>
      {problem && <p className={styles.problem}>{PROBLEMS[problem]}</p>}
    </section>
  );
}
