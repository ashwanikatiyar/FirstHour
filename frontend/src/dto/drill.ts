import { z } from "zod";

export const castSchema = z.enum(["everyone", "helpers", "nobody"]);

export const drillSchema = z.object({
  search_id: z.string().min(1),
  code: z.string().min(1),
  cast: castSchema,
  view_token: z.string().min(1),
  open_until: z.iso.datetime(),
});

export const phoneSchema = z.object({ number: z.string(), open: z.boolean() });

export const errorSchema = z.object({
  error: z.object({ code: z.string(), message: z.string(), request_id: z.string(), fields: z.array(z.object({ name: z.string(), reason: z.string() })) }),
});

export type CastDto = z.infer<typeof castSchema>;
export type DrillDto = z.infer<typeof drillSchema>;
export type PhoneDto = z.infer<typeof phoneSchema>;
