import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { drillEvents } from "@/test/drill";
import { usePlayer } from "./usePlayer";

beforeEach(() => void vi.useFakeTimers());
afterEach(() => void vi.useRealTimers());

const play = () => renderHook(() => usePlayer(drillEvents)).result;

it("shows the drill at the pace it happened", () => {
  const player = play();
  expect(player.current.state.calls.length).toBeLessThan(4);
  act(() => void vi.advanceTimersByTime(player.current.duration + 1_000));
  expect(player.current.state.found).toBe(true);
  expect(player.current.playing).toBe(false);

  act(() => player.current.toggle()); // play again
  expect(player.current).toMatchObject({ position: 0, playing: true });
});

it("jumps from one change to the next, and back", () => {
  const player = play();
  act(() => player.current.toggle());
  const seen: string[] = [];
  while (player.current.skip) {
    act(() => player.current.skip?.());
    seen.push(player.current.state.story.at(-1)!.text);
  }
  expect(seen[0]).toBe("Daniel is still talking. The agent waits to pass on the news.");
  expect(seen.at(-1)).toMatch(/^Walter was found/);

  act(() => player.current.seek(0));
  expect(player.current.state.found).toBe(false);
  act(() => void vi.advanceTimersByTime(5_000));
  expect(player.current.position).toBe(0); // it is still paused
});
