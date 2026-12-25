/** An error whose message can be shown to a person. */
export class ReadableError extends Error {
  override name = "ReadableError";
}

const FALLBACK = "Something went wrong. Please try again.";

export function messageOf(error: unknown): string {
  return error instanceof ReadableError ? error.message : FALLBACK;
}
