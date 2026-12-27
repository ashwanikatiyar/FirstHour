import { NEIGHBORS_SAY, PACE, RING_LONGEST, STREET_TIMES, WALTER_SAYS } from "@/constants/street";
import type { Bubble, Lot, Passer, PasserKind, Spot, Street, View } from "./types";
import { doorOf, hasPhone, keepBuilt, pick, someone, stopOf, windowOf } from "./world";

const PASSERS: readonly PasserKind[] = ["van", "jogger", "bicycle", "bus", "dog", "van"];
/** How his legs and the ground fit together. */
const STRIDE = 13;
/** How near the pointer must be for animals to mind. */
const NEAR = 0.6;

/** Moves everything forward by some seconds. */
export function step(street: Street, seconds: number, view: View): void {
  street.now += seconds;
  keepBuilt(street, view.left, view.width);
  moveWalter(street, seconds);
  moveCompanion(street, seconds);
  moveCat(street, seconds, view);
  movePassers(street, seconds, view);
  movePigeons(street, view);
  carryCalls(street, view);

  const { now } = street;
  street.bubbles = street.bubbles.filter(({ until }) => until > now);
  street.wires = street.wires.filter(({ since }) => now - since < STREET_TIMES.wireStays);
  if (now - street.rangAt > STREET_TIMES.lonely) {
    const chosen = nearestTo(callable(street, view), street.walter.x + (street.random() < 0.5 ? -1.8 : 1.8));
    if (chosen) ring(street, chosen.id, view);
  }
}

function moveWalter(street: Street, seconds: number): void {
  const { walter, now, random } = street;
  if (walter.does === "walk") {
    const before = walter.x;
    walter.x += PACE.walter * seconds;
    walter.stride += PACE.walter * seconds * STRIDE;
    if (street.companion?.does === "walk") return; // he has company, so he keeps going
    const stop = street.lots.find((lot) => {
      const at = stopOf(lot);
      return at !== undefined && lot.id !== walter.visited && at > before && at <= walter.x;
    });
    if (stop) {
      walter.visited = stop.id;
      if (stop.kind === "park") begin("sit", 9, WALTER_SAYS.bench);
      else if (random() < 0.55) begin("mail", 3.6, WALTER_SAYS.mail);
    } else if (now > walter.nextRest) {
      walter.nextRest = now + 22 + random() * 16;
      begin("look", 3.2);
    }
  } else if (now > walter.until) {
    walter.does = "walk";
    walter.since = now;
  }

  function begin(does: "sit" | "mail" | "look", lasts: number, words?: readonly string[]) {
    walter.does = does;
    walter.since = now;
    walter.until = now + lasts;
    if (words && random() < 0.6) say(street, { who: "walter", text: pick(random, words) }, 0.5);
  }
}

/** Walter answers whoever touches him. */
export function greet(street: Street): void {
  const { walter, now, random } = street;
  if (walter.does === "meet") return;
  if (walter.does !== "sit") {
    walter.does = "wave";
    walter.since = now;
    walter.until = now + 2.6;
  }
  say(street, { who: "walter", text: pick(random, WALTER_SAYS.greeting) }, 0.1);
}

/**
 * Rings a phone. Whoever answers has seen something, and the news travels from
 * house to house until a neighbor steps out and keeps Walter company.
 */
export function ring(street: Street, id: number, view: View): void {
  const first = street.lots.find((lot) => lot.id === id);
  if (!first || !hasPhone(first) || street.calls.some(({ lots }) => lots.includes(id))) return;
  const goal = street.walter.x + 0.7;
  const path = [first];
  const others = callable(street, view).filter((lot) => lot !== first);
  while (path.length < RING_LONGEST) {
    const here = path[path.length - 1] ?? first;
    const closer = others.filter((lot) => !path.includes(lot) && Math.abs(center(lot) - goal) < Math.abs(center(here) - goal) - 0.01);
    const next = nearestTo(closer, center(here));
    if (!next) break;
    path.push(next);
  }
  if (path.length === 1) { // even next to him, the news goes one house further
    const next = nearestTo(others, center(first));
    if (next) path.push(next);
  }
  first.ringingUntil = street.now + STREET_TIMES.ringing;
  street.calls.push({ lots: path.map((lot) => lot.id), at: first.ringingUntil });
  street.rangAt = street.now;
}

function carryCalls(street: Street, view: View): void {
  const { now, random } = street;
  for (const call of street.calls.filter(({ at }) => at <= now)) {
    const [answered, next] = call.lots.map((id) => street.lots.find((lot) => lot.id === id));
    call.lots.shift();
    if (!answered) continue;
    answered.litSince = now;
    answered.litUntil = now + STREET_TIMES.windowStaysLit;
    say(street, { who: { lot: answered.id }, text: pick(random, NEIGHBORS_SAY.phone) }, 0.2);
    if (next) {
      const since = now + 1.1;
      street.wires.push({ from: windowOf(answered), to: windowOf(next), since });
      next.ringingUntil = since + STREET_TIMES.wire + STREET_TIMES.ringing;
      call.at = next.ringingUntil;
    } else if (!street.companion) {
      const x = doorOf(answered);
      const seen = x > view.left - 1 && x < view.left + view.width + 1;
      if (seen) {
        const leaves = now + STREET_TIMES.talking;
        street.companion = { x, does: "come", since: leaves, stride: 0, look: answered.neighbor, facing: 1 };
        answered.litUntil = leaves; // nobody can be in two places
      }
    }
  }
  street.calls = street.calls.filter(({ lots }) => lots.length > 0);
}

function moveCompanion(street: Street, seconds: number): void {
  const { companion, walter, now, random } = street;
  if (!companion || now < companion.since) return;
  const beside = walter.x - 0.5;
  switch (companion.does) {
    case "come": {
      const way = beside - companion.x;
      const reach = PACE.companion * seconds;
      companion.facing = way < 0 ? -1 : 1;
      companion.stride += reach * STRIDE;
      if (Math.abs(way) > reach) {
        companion.x += Math.sign(way) * reach;
        return;
      }
      companion.x = beside;
      companion.does = "walk";
      companion.since = now;
      companion.facing = 1;
      walter.does = "meet";
      walter.since = now;
      walter.until = now + 3.4;
      say(street, { who: "companion", text: pick(random, NEIGHBORS_SAY.company) }, 0.1);
      return;
    }
    case "walk":
      if (walter.does === "walk") companion.stride += PACE.walter * seconds * STRIDE;
      companion.x = beside;
      if (now - companion.since > STREET_TIMES.company) {
        companion.does = "leave";
        companion.since = now;
        say(street, { who: "companion", text: pick(random, NEIGHBORS_SAY.goodbye) }, 0.1);
      }
      return;
    case "leave":
      if (now - companion.since < 2.4) return; // stands and waves
      companion.facing = -1;
      companion.x -= PACE.companion * seconds;
      companion.stride += PACE.companion * seconds * STRIDE;
      if (companion.x < walter.x - 7) street.companion = undefined;
  }
}

/** The cat goes wherever something interesting is: the visitor's pointer, or Walter. */
function moveCat(street: Street, seconds: number, { pointer }: View): void {
  const { cat, walter, companion, now } = street;
  const curious = pointer !== undefined && pointer.y > -0.35 && Math.abs(pointer.x - walter.x) < 4;
  const goal = curious ? pointer.x : walter.x - (companion && companion.does !== "come" ? 1.15 : 0.75);
  const way = goal - cat.x;
  const tired = cat.sittingSince > 0;
  if (Math.abs(way) < (tired ? 0.45 : 0.05)) {
    if (!tired) cat.sittingSince = now;
    return;
  }
  cat.sittingSince = 0;
  const pace = Math.min(PACE.cat, PACE.walter + Math.abs(way) * 0.9);
  const reach = Math.min(Math.abs(way), pace * seconds);
  cat.x += Math.sign(way) * reach;
  cat.stride += reach * STRIDE * 2;
  cat.facing = way < 0 ? -1 : 1;
}

function movePassers(street: Street, seconds: number, view: View): void {
  const { random, now } = street;
  for (const passer of street.passers) {
    const reach = PACE[passer.kind] * seconds;
    passer.x += passer.facing * reach;
    passer.stride += reach * (passer.kind === "jogger" ? 9 : STRIDE);
  }
  const edge = 2.5;
  street.passers = street.passers.filter(({ x }) => x > view.left - edge * 1.5 && x < view.left + view.width + edge * 1.5);
  if (now < street.nextPasser) return;
  street.nextPasser = now + 7 + random() * 8;
  const kind = pick(random, PASSERS);
  const facing = kind === "van" || kind === "jogger" ? -1 : 1;
  const passer: Passer = {
    id: street.nextId++,
    kind,
    x: facing === 1 ? view.left - edge : view.left + view.width + edge,
    facing,
    stride: 0,
    look: someone(random),
  };
  street.passers.push(passer);
}

function movePigeons(street: Street, { pointer }: View): void {
  const { now, walter, cat } = street;
  for (const pigeon of street.pigeons) {
    if (pigeon.flewAt > 0) {
      if (now - pigeon.flewAt > 7) pigeon.flewAt = 0;
      continue;
    }
    const near = (spot: Spot, distance: number) => Math.hypot(spot.x - pigeon.x, spot.y - pigeon.y) < distance;
    const chased = pointer !== undefined && near(pointer, NEAR);
    if (chased || near(cat, 0.35) || (walter.does === "walk" && near({ x: walter.x, y: 0.16 }, 0.3))) pigeon.flewAt = now;
  }
}

/** What the visitor would touch at a spot. */
export function touched(street: Street, spot: Spot): { walter: true } | { lot: number } | undefined {
  if (Math.abs(spot.x - street.walter.x) < 0.26 && spot.y > -0.95 && spot.y < 0.24) return { walter: true };
  const lot = street.lots.find((one) => hasPhone(one) && spot.x > one.x && spot.x < one.x + one.width && spot.y > -1.75 && spot.y < 0.02);
  return lot && { lot: lot.id };
}

/** Rings the house closest to where Walter is going, for people who use the keyboard. */
export function ringNearby(street: Street, view: View): void {
  const free = callable(street, view).filter((lot) => lot.ringingUntil < street.now);
  const chosen = nearestTo(free, street.walter.x - 2.6 + street.random() * 5.2);
  if (chosen) ring(street, chosen.id, view);
}

function callable(street: Street, view: View): Lot[] {
  return street.lots.filter((lot) => hasPhone(lot) && lot.x > view.left - 0.3 && lot.x + lot.width < view.left + view.width + 0.3);
}

const center = (lot: Lot) => lot.x + lot.width / 2;

function nearestTo(lots: Lot[], x: number): Lot | undefined {
  return lots.reduce<Lot | undefined>((best, lot) => (best && Math.abs(center(best) - x) <= Math.abs(center(lot) - x) ? best : lot), undefined);
}

/** Everybody says one thing at a time. */
function say(street: Street, words: Pick<Bubble, "who" | "text">, after: number): void {
  const since = street.now + after;
  const same = (who: Bubble["who"]) => (typeof who === "object" && typeof words.who === "object" ? who.lot === words.who.lot : who === words.who);
  street.bubbles = street.bubbles.filter(({ who }) => !same(who));
  street.bubbles.push({ ...words, since, until: since + STREET_TIMES.talking });
}
