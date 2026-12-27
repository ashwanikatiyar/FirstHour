import { z } from "zod";

export const communitySchema = z.object({
  name: z.string(),
  places: z.array(z.object({ id: z.string(), name: z.string() })),
  languages: z.array(z.string()),
  consent: z.object({ version: z.string(), text: z.string() }),
});

export const signUpSchema = z.object({ code: z.string().min(1), number: z.string().min(1), open_until: z.iso.datetime() });

export const searchSchema = z.object({ search_id: z.string().min(1), view_token: z.string().min(1) });

export type CommunityDto = z.infer<typeof communitySchema>;
export type SignUpDto = z.infer<typeof signUpSchema>;
export type SearchDto = z.infer<typeof searchSchema>;
