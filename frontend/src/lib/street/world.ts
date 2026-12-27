import { CLOTHES, DOOR_COLORS, HAIRS, HOUSE_ROOFS, HOUSE_WALLS, PACE, SKINS } from "@/constants/street";
import type { Look, Lot, LotKind, Spot, Street } from "./types";

/** Small, fast and repeatable, so a street can be tested. */
export function randomFrom(seed: number): () => number {
  let state = seed >>> 0;
  return () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let mixed = Math.imul(state ^ (state >>> 15), state | 1);
    mixed ^= mixed + Math.imul(mixed ^ (mixed >>> 7), mixed | 61);
    return ((mixed ^ (mixed >>> 14)) >>> 0) / 4294967296;
  };
}

export function pick<T>(random: () => number, options: readonly T[]): T {
  return options[Math.floor(random() * options.length)] as T;
}

export function someone(random: () => number): Look {
  return { skin: pick(random, SKINS), hair: pick(random, HAIRS), clothes: pick(random, CLOTHES), style: Math.floor(random() * 4) };
}

const SPECIAL: readonly LotKind[] = ["park", "bakery", "library", "station", "school"];
const WIDTHS: Record<LotKind, number> = { house: 1.7, bakery: 1.75, library: 2.3, station: 2.4, school: 2.3, park: 3 };
const GAP = 0.34;
/** How far beyond the visible part the street exists. */
const MARGIN = 3;

export function newStreet(seed: number): Street {
  const random = randomFrom(seed);
  const street: Street = {
    now: 0,
    random,
    lots: [],
    nextId: 0,
    walter: { x: 0, does: "walk", since: 0, until: 7, stride: 0, visited: -1, nextRest: 30 },
    cat: { x: -0.8, y: 0.24, stride: 0, facing: 1, sittingSince: 0 },
    passers: [],
    nextPasser: 5,
    pigeons: [],
    bubbles: [],
    wires: [],
    calls: [],
    rangAt: -14, // the first house rings soon, so nobody has to guess what this is
  };
  return street;
}

/** Builds the street ahead and forgets what is far behind. */
export function keepBuilt(street: Street, left: number, width: number): void {
  const { lots } = street;
  if (lots.length === 0) build(street, left - MARGIN, "house");
  let last = lots[lots.length - 1];
  while (last && last.x + last.width < left + width + MARGIN) {
    // Two or three homes, then a place that everybody knows.
    const special = street.nextId % 3 === 2;
    build(street, last.x + last.width + GAP, special ? (SPECIAL[Math.floor(street.nextId / 3) % SPECIAL.length] ?? "park") : "house");
    last = lots[lots.length - 1];
  }
  const gone = (x: number) => x < left - MARGIN * 2;
  street.lots = lots.filter((lot) => !gone(lot.x + lot.width));
  street.pigeons = street.pigeons.filter((pigeon) => !gone(pigeon.home));
}

function build(street: Street, x: number, kind: LotKind): void {
  const { random } = street;
  const beside = street.lots[street.lots.length - 1];
  const width = WIDTHS[kind] + (kind === "house" ? random() * 0.3 : 0);
  street.lots.push({
    id: street.nextId++,
    kind,
    x,
    width,
    wall: pick(random, HOUSE_WALLS.filter((color) => color !== beside?.wall)),
    roof: pick(random, HOUSE_ROOFS),
    door: pick(random, DOOR_COLORS),
    variant: Math.floor(random() * 4),
    neighbor: someone(random),
    ringingUntil: 0,
    litSince: 0,
    litUntil: 0,
  });
  if (kind === "park") {
    for (let i = 0; i < 6; i++) {
      const home = x + 0.9 + random() * 1.7;
      street.pigeons.push({ x: home, y: 0.12 + random() * 0.14, home, seed: random() * 10, flewAt: 0 });
    }
  }
}

/** Whether somebody there answers the phone. */
export const hasPhone = (lot: Lot): boolean => lot.kind !== "park";

/** Where the door is, so that a neighbor can step out. */
export function doorOf(lot: Lot): number {
  if (lot.kind !== "house") return lot.x + lot.width / 2;
  return lot.x + (lot.variant % 2 === 0 ? 0.36 : lot.width - 0.36);
}

/** The middle of the window in which the neighbor appears. */
export function windowOf(lot: Lot): Spot {
  switch (lot.kind) {
    case "house":
      return { x: lot.x + (lot.variant % 2 === 0 ? lot.width - 0.55 : 0.55), y: -0.62 };
    case "bakery":
      return { x: lot.x + 0.52, y: -0.52 };
    case "library":
      return { x: lot.x + 0.42, y: -0.62 };
    default:
      return { x: lot.x + 0.45, y: -0.6 };
  }
}

/** Where the mailbox of a house stands. */
export const mailboxOf = (lot: Lot): number => lot.x + lot.width - 0.02;

/** Something he stops at: the mailbox of a house, or the bench in the park. */
export function stopOf(lot: Lot): number | undefined {
  if (lot.kind === "house") return mailboxOf(lot) - 0.42;
  return lot.kind === "park" ? lot.x + 1.95 : undefined;
}

export const speedOf = (kind: keyof typeof PACE): number => PACE[kind];
