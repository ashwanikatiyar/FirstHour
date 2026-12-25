import { API_PATHS } from "@/constants/api";
import { type CastDto, drillSchema, phoneSchema } from "@/dto/drill";
import { toDrill, toPhone } from "@/mappers/drill";
import { request } from "@/services/http";

export async function startDrill(cast: CastDto) {
  return toDrill(await request(drillSchema, { path: API_PATHS.drills, body: { cast } }));
}

export async function getPhone(signal?: AbortSignal) {
  return toPhone(await request(phoneSchema, { path: API_PATHS.phone, signal }));
}
