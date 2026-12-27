/** How many sentences of each call are kept. */
export const LINES_PER_CALL = 40;
/** How many of them a call card shows. */
export const LINES_SHOWN = 2;
/** What a family may write about clothes. The server has the same limit. */
export const WEARING_LONGEST = 80;

/** How a replay moves. It stays on its last moment for a little. */
export const REPLAY_TICK_MS = 100;
export const REPLAY_TAIL_MS = 1_000;
export const REPLAY_TOGETHER_MS = 1_000;
export const REPLAY_SPEEDS = [1, 2, 4] as const;
