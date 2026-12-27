import { useEffect, useMemo, useState } from "react";
import { REPLAY_TAIL_MS, REPLAY_TICK_MS, REPLAY_TOGETHER_MS } from "@/constants/limits";
import type { EventDto } from "@/dto/event";
import { emptySearch, reduce } from "./model";

/** Plays recorded events at the pace they happened, or faster. */
export function usePlayer(events: EventDto[]) {
  const [position, setPosition] = useState(0);
  const [playing, setPlaying] = useState(true);
  const [speed, setSpeed] = useState(1);

  const began = events[0] ? Date.parse(events[0].occurredAt) : 0;
  const times = useMemo(() => events.map(({ occurredAt }) => Date.parse(occurredAt) - began), [events, began]);
  const duration = events.length === 0 ? 0 : Math.max(...times) + REPLAY_TAIL_MS;
  const over = duration > 0 && position >= duration;

  useEffect(() => {
    if (!playing || over || duration === 0) return;
    const timer = setInterval(() => setPosition((now) => Math.min(now + REPLAY_TICK_MS * speed, duration)), REPLAY_TICK_MS);
    return () => clearInterval(timer);
  }, [playing, over, duration, speed]);

  // Events arrive in order, but their clocks may differ by a little.
  const next = times.findIndex((time) => time > position);
  const shown = next === -1 ? events.length : next;
  const state = useMemo(() => events.slice(0, shown).reduce(reduce, emptySearch), [events, shown]);

  /** Moments when news travelled, as positions. What happens together counts as one. */
  const moments = useMemo(() => {
    const news = events.reduce(reduce, emptySearch).story.filter(({ isNews }) => isNews);
    const at = news.map((item) => Date.parse(item.at) - began);
    return at.filter((time, index) => (at[index + 1] ?? Infinity) - time > REPLAY_TOGETHER_MS);
  }, [events, began]);
  const nextMoment = moments.find((time) => time > position);

  return {
    state,
    position,
    duration,
    playing: playing && !over,
    speed,
    setSpeed,
    seek: setPosition,
    toggle() {
      if (over) setPosition(0);
      setPlaying(over || !playing);
    },
    /** Jumps to the next time a call learned something. Undefined after the last. */
    skip: nextMoment === undefined ? undefined : () => setPosition(nextMoment),
  };
}
