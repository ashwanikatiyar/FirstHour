/* eslint-disable no-console */

/** Writes to the browser console. Never pass it a token or what a caller said. */
export const logger = {
  warn(message: string, error?: unknown) {
    console.warn(`[firsthour] ${message}`, error instanceof Error ? `${error.name}: ${error.message}` : "");
  },
};
