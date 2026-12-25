import { DEFAULT_API_URL } from "@/constants/api";

/** Settings that differ between a laptop and the live site. */
export const env = {
  // Next.js replaces this expression at build time, so it must be written out.
  apiUrl: (process.env.NEXT_PUBLIC_API_URL ?? DEFAULT_API_URL).replace(/\/+$/, ""),
};
