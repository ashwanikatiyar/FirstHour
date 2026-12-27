import { z } from "zod";
import { API_PATHS } from "@/constants/api";
import { communitySchema, searchSchema, signUpSchema } from "@/dto/community";
import {
  type SearchRequest,
  type SignUpChoice,
  type StartedSearch,
  fromSearchRequest,
  fromSignUpChoice,
  toCommunity,
  toSignUp,
  toStartedSearch,
} from "@/mappers/community";
import { ReadableError } from "@/lib/errors";
import { request } from "@/services/http";

/** Returns null if this server has no community, which is normal for a demo. */
export async function getCommunity(signal?: AbortSignal) {
  try {
    return toCommunity(await request(communitySchema, { path: API_PATHS.community, signal }));
  } catch (error) {
    if (error instanceof ReadableError && error.code === "NOT_FOUND") return null;
    throw error;
  }
}

export async function signUp(choice: SignUpChoice) {
  return toSignUp(await request(signUpSchema, { path: API_PATHS.neighbors, body: fromSignUpChoice(choice) }));
}

export async function startSearch(search: SearchRequest) {
  return toStartedSearch(await request(searchSchema, { path: API_PATHS.searches, body: fromSearchRequest(search) }));
}

export async function closeSearch({ searchId, viewToken }: StartedSearch) {
  await request(z.undefined(), { path: API_PATHS.closeSearch(searchId), body: { token: viewToken } });
}
