import { type RefObject, useLayoutEffect, useState } from "react";
import type { Link } from "./model";
import styles from "./Wires.module.css";

interface Wire {
  id: string;
  path: string;
  waiting: boolean;
}

const HEAD_OFFSET = 26; // from the top of a card to the middle of its name
const LANE = 7; // between wires that run side by side
const RIGHT = 28;

/**
 * Draws a wire from the call that brought news to the call that receives it. The
 * cards say the same in words, so screen readers skip the drawing.
 */
export function Wires({ list, links }: { list: RefObject<HTMLOListElement | null>; links: Link[] }) {
  const [wires, setWires] = useState<Wire[]>([]);
  const drawing = JSON.stringify(links);

  useLayoutEffect(() => {
    const element = list.current;
    if (!element) return;
    const current = JSON.parse(drawing) as Link[];
    const measure = () => {
      const top = (id: string) => element.querySelector<HTMLElement>(`:scope > [data-call="${CSS.escape(id)}"]`)?.offsetTop;
      setWires(
        current.flatMap(({ id, from, to, state }, index) => {
          const [start, end] = [top(from), top(to)];
          if (start === undefined || end === undefined) return [];
          return [{ id, path: pathBetween(start + HEAD_OFFSET, end + HEAD_OFFSET, index), waiting: state === "waiting" }];
        }),
      );
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, [list, drawing]);

  return (
    <svg className={styles.wires} aria-hidden="true">
      {wires.map(({ id, path, waiting }) => (
        <path key={id} d={path} pathLength={1} data-waiting={waiting} />
      ))}
    </svg>
  );
}

/** Leaves one card on the left, runs along the gutter and enters the other. */
function pathBetween(from: number, to: number, lane: number): string {
  const x = RIGHT - 12 - (lane % 3) * LANE;
  const curve = Math.min(10, Math.abs(to - from) / 2) * Math.sign(to - from);
  return `M${RIGHT} ${from} H${x + 8} Q${x} ${from} ${x} ${from + curve} V${to - curve} Q${x} ${to} ${x + 8} ${to} H${RIGHT}`;
}
