/** An error whose message can be shown to a person. */
export class ReadableError extends Error {
  override name = "ReadableError";

  constructor(
    message: string,
    /** What went wrong, as the API names it. */
    readonly code?: string,
  ) {
    super(message);
  }
}

const FALLBACK = "Something went wrong. Please try again.";

export function messageOf(error: unknown): string {
  return error instanceof ReadableError ? error.message : FALLBACK;
}
