/** Everything that is on the street. Positions are in units; y grows downwards from the foot of the houses. */

export interface Spot {
  x: number;
  y: number;
}

export type LotKind = "house" | "bakery" | "library" | "station" | "school" | "park";

export interface Look {
  skin: string;
  hair: string;
  clothes: string;
  /** 0 short, 1 long, 2 bun, 3 bald with a beard. */
  style: number;
}

export interface Lot {
  id: number;
  kind: LotKind;
  x: number;
  width: number;
  wall: string;
  roof: string;
  door: string;
  /** Changes the shape of the roof and where the door is. */
  variant: number;
  neighbor: Look;
  /** Times on the street's clock. */
  ringingUntil: number;
  litSince: number;
  litUntil: number;
}

export type WalterDoes = "walk" | "mail" | "sit" | "look" | "wave" | "meet";

export interface Walter {
  x: number;
  does: WalterDoes;
  since: number;
  until: number;
  /** Drives his legs. It only advances while he walks. */
  stride: number;
  /** The mailbox or bench he has been to last. */
  visited: number;
  nextRest: number;
}

export interface Companion {
  x: number;
  does: "come" | "walk" | "leave";
  since: number;
  stride: number;
  look: Look;
  facing: 1 | -1;
}

export interface Cat {
  x: number;
  y: number;
  stride: number;
  facing: 1 | -1;
  sittingSince: number;
}

export type PasserKind = "jogger" | "dog" | "bicycle" | "van" | "bus";

export interface Passer {
  id: number;
  kind: PasserKind;
  x: number;
  facing: 1 | -1;
  stride: number;
  look: Look;
}

export interface Pigeon {
  x: number;
  y: number;
  home: number;
  seed: number;
  /** When it flew up, or 0 while it is on the ground. */
  flewAt: number;
}

export interface Bubble {
  who: "walter" | "companion" | { lot: number };
  text: string;
  since: number;
  until: number;
}

/** News on its way from one house to the next. */
export interface Wire {
  from: Spot;
  to: Spot;
  since: number;
}

/** One call that travels from house to house. */
export interface Call {
  lots: number[];
  at: number;
}

export interface Street {
  now: number;
  random: () => number;
  lots: Lot[];
  nextId: number;
  walter: Walter;
  companion?: Companion;
  cat: Cat;
  passers: Passer[];
  nextPasser: number;
  pigeons: Pigeon[];
  bubbles: Bubble[];
  wires: Wire[];
  calls: Call[];
  /** When something last rang, by itself or because somebody touched it. */
  rangAt: number;
}

/** The part of the street that can be seen. */
export interface View {
  left: number;
  width: number;
  /** Where the visitor points, if they do. */
  pointer?: Spot;
}
