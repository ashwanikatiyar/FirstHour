import type { z } from "zod";
import { env } from "@/config/env";
import { REQUEST_TIMEOUT_MS } from "@/constants/api";
import { errorSchema } from "@/dto/drill";
import { ReadableError } from "@/lib/errors";
import { logger } from "@/lib/logger";

interface Request {
  path: string;
  body?: unknown;
  signal?: AbortSignal;
}

/** Sends one request and checks the answer against a schema. */
export async function request<T>(schema: z.ZodType<T>, { path, body, signal }: Request): Promise<T> {
  const timeout = AbortSignal.timeout(REQUEST_TIMEOUT_MS);
  let response: Response;
  try {
    response = await fetch(env.apiUrl + path, {
      method: body === undefined ? "GET" : "POST",
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: signal ? AbortSignal.any([signal, timeout]) : timeout,
    });
  } catch (error) {
    if (signal?.aborted) throw error;
    logger.warn("request failed", error);
    throw new ReadableError("The server cannot be reached. Check your connection, then try again.");
  }

  const content: unknown = await response.json().catch(() => undefined);
  if (!response.ok) {
    const problem = errorSchema.safeParse(content);
    if (!problem.success) throw new ReadableError("The server had a problem. Please try again.");
    const { code, message, fields } = problem.data.error;
    // The page checks its own fields first, so these are rare.
    throw new ReadableError([message, ...fields.map(({ name, reason }) => `${name.replaceAll("_", " ")}: ${reason}.`)].join(" "), code);
  }
  return schema.parse(content);
}
