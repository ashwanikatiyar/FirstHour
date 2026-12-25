import type { CastDto, DrillDto, PhoneDto } from "@/dto/drill";

export type Cast = CastDto;

export interface Drill {
  searchId: string;
  code: string;
  cast: Cast;
  viewToken: string;
}

export interface Phone {
  /** The number as people write it, or empty if there is none. */
  label: string;
  /** The number for a phone link. */
  link: string;
  open: boolean;
}

export function toDrill(dto: DrillDto): Drill {
  return { searchId: dto.search_id, code: dto.code, cast: dto.cast, viewToken: dto.view_token };
}

export function toPhone(dto: PhoneDto): Phone {
  return { label: formatNumber(dto.number), link: `tel:${dto.number}`, open: dto.open && dto.number !== "" };
}

/** Writes US numbers the way Americans do and leaves others alone. */
export function formatNumber(number: string): string {
  const parts = /^\+1(\d{3})(\d{3})(\d{4})$/.exec(number);
  return parts ? `(${parts[1]}) ${parts[2]}-${parts[3]}` : number;
}
