import { STREET_COLORS as C, STREET_TIMES } from "@/constants/street";
import type { Bubble, Spot, Street, View, Wire } from "../types";
import { windowOf } from "../world";
import { drawCat, drawCompanion, drawPasser, drawPigeon, drawWalter } from "./people";
import { type Pen, at, oval, shape, stroke, wave } from "./pen";
import { drawLot, drawVehicle, lamp, mailbox, tree } from "./places";

const BODY_FONT = '"Atkinson Hyperlegible Next Variable", sans-serif';

/** Draws one moment. The pen already works in units, with y = 0 at the foot of the houses. */
export function drawStreet(pen: Pen, street: Street, view: View, touchedLot?: number): void {
  const { now, walter, lots } = street;
  clouds(pen, view, now);
  skyline(pen, view, 0.25, C.far, 1.62, 0.62);
  skyline(pen, view, 0.5, C.near, 1.18, 0.5);
  ground(pen, view);

  for (const lot of lots) {
    if (lot.id % 2 === 0) tree(pen, lot.x - 0.17, 0, 1.45, now, lot.id);
    else lamp(pen, lot.x - 0.17);
  }
  for (const lot of lots) drawLot(pen, lot, now, lot.id === touchedLot);

  for (const lot of lots) if (lot.kind === "house") mailbox(pen, lot);

  const passers = street.passers.filter(({ kind }) => kind !== "van" && kind !== "bus");
  for (const passer of passers) if (passer.kind !== "bicycle") drawPasser(pen, passer, now);
  for (const pigeon of street.pigeons) drawPigeon(pen, pigeon, now);
  if (street.companion) drawCompanion(pen, street.companion, now, walter.does === "walk");
  drawWalter(pen, walter, now, view.pointer);
  drawCat(pen, street.cat, now);
  for (const passer of street.passers) {
    if (passer.kind === "bicycle") drawPasser(pen, passer, now);
    if (passer.kind === "van" || passer.kind === "bus") drawVehicle(pen, passer);
  }
  leaves(pen, view, now);
  for (const wire of street.wires) drawWire(pen, wire, now);
  // The lowest bubble is drawn last, so that no tail crosses its words.
  for (const placed of arrange(pen, street, view).reverse()) drawBubble(pen, placed, now);
}

function ground(pen: Pen, { left, width }: View): void {
  const wide = width + 2;
  pen.fillStyle = C.pavement;
  pen.fillRect(left - 1, 0, wide, 0.31);
  pen.fillStyle = C.curb;
  pen.fillRect(left - 1, 0.29, wide, 0.05);
  pen.fillStyle = C.road;
  pen.fillRect(left - 1, 0.34, wide, 1.5);
  stroke(pen, C.ink, 0.018, () => {
    for (const y of [0, 0.34]) {
      pen.moveTo(left - 1, y);
      pen.lineTo(left + wide, y);
    }
  });
  stroke(pen, "rgb(24 38 43 / 0.13)", 0.012, () => {
    for (let x = Math.floor(left / 0.6) * 0.6; x < left + width; x += 0.6) {
      pen.moveTo(x, 0.02);
      pen.lineTo(x - 0.06, 0.28);
    }
  });
  stroke(pen, C.paper, 0.03, () => {
    for (let x = Math.floor(left / 0.9) * 0.9; x < left + width; x += 0.9) {
      pen.moveTo(x, 0.63);
      pen.lineTo(x + 0.4, 0.63);
    }
  });
}

/** Rooftops far away, which move more slowly than the street. */
function skyline(pen: Pen, { left, width }: View, share: number, color: string, height: number, each: number): void {
  const moved = left * (1 - share);
  const first = Math.floor((left - moved) / each) - 1;
  pen.beginPath();
  pen.moveTo(left - 1, 0);
  for (let i = first; i * each + moved < left + width + 1; i++) {
    const x = i * each + moved;
    const tall = height * (0.62 + 0.38 * Math.abs(Math.sin(i * 12.9898)));
    const pointed = Math.sin(i * 78.233) > 0;
    pen.lineTo(x, -tall);
    if (pointed) pen.lineTo(x + each / 2, -tall - 0.2);
    pen.lineTo(x + each, -tall);
  }
  pen.lineTo(left + width + 1, 0);
  pen.closePath();
  pen.fillStyle = color;
  pen.fill();
}

function clouds(pen: Pen, { left, width }: View, now: number): void {
  const wide = width + 3;
  for (let i = 0; i < 3; i++) {
    const x = left - 1.5 + ((i * wide * 0.37 + now * (0.03 + i * 0.012)) % wide);
    at(pen, x, -2.75 - i * 0.6, () => {
      pen.fillStyle = C.far;
      pen.beginPath();
      for (const [dx, dy, size] of [[-0.35, 0.04, 0.19], [0, -0.05, 0.28], [0.34, 0.04, 0.2], [0.6, 0.09, 0.13]] as const) {
        pen.moveTo(dx + size, dy);
        pen.arc(dx, dy, size, 0, Math.PI * 2);
      }
      pen.fill();
    });
  }
  // A few birds far away.
  stroke(pen, "#b9c4c6", 0.018, () => {
    for (let i = 0; i < 4; i++) {
      const x = left - 1 + ((i * 0.28 + now * 0.16) % (width + 2));
      const y = -1.84 - (i % 2) * 0.09 + wave(now + i, 0.8, 0.05);
      const flap = wave(now + i * 0.4, 7, 0.035);
      pen.moveTo(x - 0.07, y - flap);
      pen.quadraticCurveTo(x - 0.03, y - 0.02, x, y);
      pen.quadraticCurveTo(x + 0.03, y - 0.02, x + 0.07, y - flap);
    }
  });
}

function leaves(pen: Pen, { left, width }: View, now: number): void {
  for (let i = 0; i < 7; i++) {
    const fall = (now * 0.11 + i * 0.143) % 1;
    const x = left + ((((i * 1.37 - now * 0.12 - left) % width) + width) % width);
    at(pen, x + wave(now + i, 1.4, 0.12), -1.4 + fall * 1.65, () => {
      pen.rotate(now * 1.1 + i);
      pen.globalAlpha = Math.min(1, (1 - fall) * 6);
      oval(pen, i % 2 ? "#c0a98d" : C.leafDark, 0, 0, 0.035, 0.018, 0.009);
      pen.globalAlpha = 1;
    });
  }
}

/** News travels as a blue line, like the one between two calls on the live page. */
function drawWire(pen: Pen, { from, to, since }: Wire, now: number): void {
  const share = (now - since) / STREET_TIMES.wire;
  if (share <= 0) return;
  const above = 0.27; // the frame of the window, so that no face is covered
  const bend: Spot = { x: (from.x + to.x) / 2, y: Math.min(from.y, to.y) - 1.15 };
  const on = (t: number): Spot => ({
    x: (1 - t) ** 2 * from.x + 2 * t * (1 - t) * bend.x + t ** 2 * to.x,
    y: (1 - t) ** 2 * (from.y - above) + 2 * t * (1 - t) * bend.y + t ** 2 * (to.y - above),
  });
  const end = Math.min(1, share);
  const left = STREET_TIMES.wireStays - (now - since);
  pen.globalAlpha = Math.min(1, left);
  for (const [color, width] of [[C.paper, 0.075], [C.news, 0.04]] as const) {
    stroke(pen, color, width, () => {
      pen.moveTo(from.x, from.y - above);
      for (let t = 0.04; t < end; t += 0.04) {
        const { x, y } = on(t);
        pen.lineTo(x, y);
      }
      const { x, y } = on(end);
      pen.lineTo(x, y);
    });
  }
  const { x, y } = on(end);
  oval(pen, C.news, x, y, share < 1 ? 0.06 : 0.04, undefined, 0);
  pen.globalAlpha = 1;
}

interface Placed {
  bubble: Bubble;
  /** Whoever says it. */
  spot: Spot;
  left: number;
  right: number;
  top: number;
}

const LETTER = 0.115;
const BUBBLE_HIGH = 0.235;

/** Finds room for every bubble. One that would cover another goes above it. */
function arrange(pen: Pen, street: Street, { left, width }: View): Placed[] {
  const placed: Placed[] = [];
  pen.font = `500 100px ${BODY_FONT}`;
  for (const bubble of street.bubbles) {
    const spot = bubble.since <= street.now ? speaker(bubble, street) : undefined;
    if (!spot) continue;
    const wide = (pen.measureText(bubble.text).width / 100) * LETTER + 0.2;
    const middle = Math.max(left + wide / 2 + 0.05, Math.min(left + width - wide / 2 - 0.05, spot.x));
    const mine = { left: middle - wide / 2, right: middle + wide / 2 };
    const below = placed.filter((other) => other.left < mine.right + 0.04 && other.right > mine.left - 0.04);
    const top = Math.min(spot.y - 0.13, ...below.map((other) => other.top - 0.05)) - BUBBLE_HIGH;
    placed.push({ bubble, spot, ...mine, top });
  }
  return placed;
}

function drawBubble(pen: Pen, { bubble, spot, left, right, top }: Placed, now: number): void {
  const grown = Math.min(1, (now - bubble.since) * 7) * Math.min(1, (bubble.until - now) * 8);
  const bottom = top + BUBBLE_HIGH;
  pen.save();
  pen.translate(spot.x, spot.y);
  pen.scale(grown, grown);
  pen.translate(-spot.x, -spot.y);
  shape(pen, C.white, (p) => {
    p.roundRect(left, top, right - left, BUBBLE_HIGH, 0.08);
    p.moveTo(spot.x - 0.05, bottom);
    p.lineTo(spot.x, spot.y);
    p.lineTo(spot.x + 0.06, bottom);
  }, 0.02);
  pen.fillStyle = C.white;
  pen.fillRect(spot.x - 0.042, bottom - 0.02, 0.092, 0.03); // the tail opens into the bubble
  pen.translate((left + right) / 2, top + BUBBLE_HIGH / 2 + 0.006);
  pen.scale(LETTER / 100, LETTER / 100);
  pen.font = `500 100px ${BODY_FONT}`;
  pen.textAlign = "center";
  pen.textBaseline = "middle";
  pen.fillStyle = typeof bubble.who === "object" ? C.news : C.ink;
  pen.fillText(bubble.text, 0, 0);
  pen.restore();
}

function speaker({ who }: Bubble, { walter, companion, lots }: Street): Spot | undefined {
  if (who === "walter") return { x: walter.x + 0.09, y: walter.does === "sit" ? -0.8 : -0.88 };
  if (who === "companion") return companion && { x: companion.x + 0.03, y: -0.92 };
  const lot = lots.find(({ id }) => id === who.lot);
  if (!lot) return undefined;
  const { x, y } = windowOf(lot);
  return { x, y: y - 0.24 };
}
