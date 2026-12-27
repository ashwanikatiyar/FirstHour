import type { CommunityDto, SearchDto, SignUpDto } from "@/dto/community";
import { type Phone, toPhone } from "./drill";

export interface Community {
  name: string;
  places: { id: string; name: string }[];
  /** Tags such as "es". */
  languages: string[];
  consent: { version: string; text: string };
}

/** What a neighbor chose on the page. */
export interface SignUpChoice {
  near: string;
  language: string;
  agreedTo: string;
}

export interface SignUp {
  code: string;
  phone: Phone;
  openUntil: Date;
}

/** What a family enters to start a search. */
export interface SearchRequest {
  person: string;
  passphrase: string;
  lastSeen: string;
  minutesAgo: number;
  wearing: string;
}

export interface StartedSearch {
  searchId: string;
  viewToken: string;
}

export const toCommunity = (dto: CommunityDto): Community => dto;

export function toSignUp(dto: SignUpDto): SignUp {
  return { code: dto.code, phone: toPhone({ number: dto.number, open: true }), openUntil: new Date(dto.open_until) };
}

export const fromSignUpChoice = ({ near, language, agreedTo }: SignUpChoice) => ({ near, language, agreed_to: agreedTo });

export const fromSearchRequest = ({ person, passphrase, lastSeen, minutesAgo, wearing }: SearchRequest) => ({
  person,
  passphrase,
  last_seen: lastSeen,
  minutes_ago: minutesAgo,
  wearing,
});

export const toStartedSearch = (dto: SearchDto): StartedSearch => ({ searchId: dto.search_id, viewToken: dto.view_token });
