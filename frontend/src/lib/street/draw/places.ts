import { STREET_COLORS as C } from "@/constants/street";
import type { Lot, Passer } from "../types";
import { doorOf, mailboxOf, windowOf } from "../world";
import { face } from "./people";
import { type Pen, at, box, lettering, limb, oval, shape, stroke, wave } from "./pen";

const PLINTH = "#b9bfbe";

export function drawLot(pen: Pen, lot: Lot, now: number, touched: boolean): void {
  pen.save();
  // A ringing house trembles, and one under the pointer stretches a little.
  if (lot.ringingUntil > now && lot.ringingUntil - now < 1.6) pen.translate(wave(now, 46, 0.008), 0);
  if (touched) {
    pen.translate(lot.x + lot.width / 2, 0);
    pen.scale(1.012, 1.025);
    pen.translate(-lot.x - lot.width / 2, 0);
  }
  switch (lot.kind) {
    case "house":
      house(pen, lot, now);
      break;
    case "bakery":
      bakery(pen, lot, now);
      break;
    case "library":
      library(pen, lot, now);
      break;
    case "station":
      station(pen, lot, now);
      break;
    case "school":
      school(pen, lot, now);
      break;
    case "park":
      park(pen, lot, now);
  }
  pen.restore();
  if (lot.ringingUntil > now && lot.ringingUntil - now < 1.6) ringing(pen, lot, now);
}

function house(pen: Pen, lot: Lot, now: number): void {
  const { x, width, wall, roof, variant } = lot;
  const height = 1.32;
  if (variant !== 1) { // chimney, with a little smoke
    box(pen, "#b0a7a0", x + width * 0.7, -height - 0.42, 0.15, 0.34);
    for (let i = 0; i < 3; i++) {
      const age = (now * 0.25 + i / 3 + variant * 0.2) % 1;
      pen.globalAlpha = 0.55 * (1 - age);
      oval(pen, "#dfe5e5", x + width * 0.7 + 0.08 + age * 0.2, -height - 0.5 - age * 0.35, 0.045 + age * 0.07, undefined, 0);
      pen.globalAlpha = 1;
    }
  }
  box(pen, wall, x, -height, width, height);
  shape(pen, roof, (p) => {
    const over = 0.09;
    const top = -height - 0.46;
    if (variant === 0 || variant === 3) { // gable
      p.moveTo(x - over, -height + 0.02);
      p.lineTo(x + width / 2, top);
      p.lineTo(x + width + over, -height + 0.02);
    } else {
      p.moveTo(x - over, -height + 0.02);
      p.lineTo(x + 0.22, top + 0.1);
      p.lineTo(x + width - 0.22, top + 0.1);
      p.lineTo(x + width + over, -height + 0.02);
    }
    p.closePath();
  });
  if (variant === 0 || variant === 3) oval(pen, C.glass, x + width / 2, -height - 0.15, 0.09);
  if (variant === 3) { // brick marks
    stroke(pen, "rgb(24 38 43 / 0.16)", 0.012, () => {
      for (const [bx, by] of [[0.2, -0.95], [0.5, -0.25], [width - 0.35, -0.85], [width - 0.2, -0.2]] as const) {
        pen.moveTo(x + bx, by);
        pen.lineTo(x + bx + 0.1, by);
        pen.moveTo(x + bx + 0.05, by + 0.05);
        pen.lineTo(x + bx + 0.15, by + 0.05);
      }
    });
  }
  const upstairs = width > 1.85 ? [0.36, width / 2, width - 0.36] : [0.42, width - 0.42];
  for (const middle of upstairs) pane(pen, x + middle - 0.14, -1.19, 0.28, 0.24);
  door(pen, doorOf(lot), 0.32, 0.7, lot.door);
  const { x: wx } = windowOf(lot);
  neighborWindow(pen, lot, now, 0.52, 0.42);
  for (const side of [-0.33, 0.33]) box(pen, lot.door, wx + side - 0.055, -0.84, 0.11, 0.44); // shutters
  box(pen, C.wood, wx - 0.29, -0.37, 0.58, 0.1, 0.02); // flower box
  for (let i = 0; i < 5; i++) oval(pen, i % 2 ? "#cdb7bd" : C.leaf, wx - 0.22 + i * 0.11, -0.4 + wave(now + i, 1.6, 0.006), 0.045, 0.04, 0.012);
}

/** It stands on the pavement, in front of everything else. */
export function mailbox(pen: Pen, lot: Lot): void {
  const x = mailboxOf(lot);
  limb(pen, C.wood, 0.04, [x, 0.13], [x, -0.22]);
  shape(pen, "#a7b1b4", (p) => p.roundRect(x - 0.15, -0.4, 0.3, 0.2, [0.1, 0.1, 0.015, 0.015]));
  box(pen, "#c98f86", x + 0.12, -0.46, 0.025, 0.14, 0, 0.012); // the flag is up
  box(pen, "#c98f86", x + 0.12, -0.46, 0.08, 0.05, 0, 0.012);
  lettering(pen, String((lot.id % 40) * 2 + 2), x - 0.02, -0.285, 0.1, C.ink);
}

function bakery(pen: Pen, lot: Lot, now: number): void {
  const { x, width, wall } = lot;
  box(pen, wall, x, -1.42, width, 1.42);
  box(pen, C.ink, x + 0.06, -1.36, width - 0.12, 0.25, 0.02);
  lettering(pen, "Bakery", x + width / 2, -1.23, 0.17, C.paper);
  neighborWindow(pen, lot, now, 0.72, 0.5);
  for (let i = 0; i < 4; i++) oval(pen, "#cdb296", x + 0.26 + i * 0.17, -0.31, 0.075, 0.045, 0.012); // bread
  door(pen, x + width - 0.4, 0.36, 0.74, lot.door);
  const stripes = 9;
  const each = (width + 0.1) / stripes;
  for (let i = 0; i < stripes; i++) {
    const left = x - 0.05 + i * each;
    shape(pen, i % 2 ? C.white : "#b3bfbf", (p) => {
      p.moveTo(left, -1.06);
      p.lineTo(left + each, -1.06);
      p.lineTo(left + each, -0.88);
      p.arc(left + each / 2, -0.88, each / 2, 0, Math.PI);
      p.closePath();
    }, 0.012);
  }
}

function library(pen: Pen, lot: Lot, now: number): void {
  const { x, width } = lot;
  const wall = "#d5d9d6";
  box(pen, wall, x + 0.06, -1.2, width - 0.12, 1.2);
  shape(pen, "#c4cbc8", (p) => {
    p.moveTo(x - 0.04, -1.2);
    p.lineTo(x + width / 2, -1.72);
    p.lineTo(x + width + 0.04, -1.2);
    p.closePath();
  });
  box(pen, "#c4cbc8", x - 0.04, -1.24, width + 0.08, 0.17);
  lettering(pen, "Library", x + width / 2, -1.155, 0.14, C.ink);
  lettering(pen, "Aa", x + width / 2, -1.4, 0.2, C.slate);
  neighborWindow(pen, lot, now, 0.44, 0.5);
  pane(pen, x + width - 0.64, -0.87, 0.44, 0.5);
  door(pen, x + width / 2, 0.42, 0.78, lot.door);
  for (const column of [0.1, 0.76, width - 0.88, width - 0.22]) box(pen, C.paper, x + column, -1.07, 0.12, 1.0);
  box(pen, PLINTH, x - 0.02, -0.07, width + 0.04, 0.07);
}

function station(pen: Pen, lot: Lot, now: number): void {
  const { x, width, wall, roof } = lot;
  box(pen, wall, x + width / 2 - 0.3, -1.82, 0.6, 0.9);
  shape(pen, roof, (p) => {
    p.moveTo(x + width / 2 - 0.38, -1.8);
    p.lineTo(x + width / 2, -2.05);
    p.lineTo(x + width / 2 + 0.38, -1.8);
    p.closePath();
  });
  box(pen, wall, x, -1.08, width, 1.08);
  shape(pen, roof, (p) => {
    p.moveTo(x - 0.1, -1.04);
    p.lineTo(x + 0.1, -1.26);
    p.lineTo(x + width - 0.1, -1.26);
    p.lineTo(x + width + 0.1, -1.04);
    p.closePath();
  });
  // The clock is right: it shows the visitor's own time.
  const time = new Date();
  const hours = ((time.getHours() % 12) + time.getMinutes() / 60) / 12;
  oval(pen, C.white, x + width / 2, -1.53, 0.18);
  for (const [share, length, thick] of [[hours, 0.085, 0.024], [time.getMinutes() / 60, 0.135, 0.016]] as const) {
    const angle = share * Math.PI * 2 - Math.PI / 2;
    stroke(pen, C.ink, thick, () => {
      pen.moveTo(x + width / 2, -1.53);
      pen.lineTo(x + width / 2 + Math.cos(angle) * length, -1.53 + Math.sin(angle) * length);
    });
  }
  box(pen, C.ink, x + width / 2 - 0.42, -1.2, 0.84, 0.17, 0.02);
  lettering(pen, "Station", x + width / 2, -1.112, 0.13, C.paper);
  neighborWindow(pen, lot, now, 0.52, 0.44);
  pane(pen, x + width - 0.71, -0.82, 0.52, 0.44);
  door(pen, x + width / 2, 0.5, 0.76, lot.door);
}

function school(pen: Pen, lot: Lot, now: number): void {
  const { x, width, wall, roof } = lot;
  box(pen, wall, x, -1.12, width, 1.12);
  shape(pen, roof, (p) => {
    p.moveTo(x - 0.08, -1.1);
    p.lineTo(x + 0.16, -1.38);
    p.lineTo(x + width - 0.16, -1.38);
    p.lineTo(x + width + 0.08, -1.1);
    p.closePath();
  });
  box(pen, wall, x + width / 2 - 0.17, -1.68, 0.34, 0.34);
  at(pen, x + width / 2, -1.62, () => {
    pen.rotate(wave(now, 2.5, 0.12));
    shape(pen, "#c2b38f", (p) => {
      p.moveTo(-0.09, 0.2);
      p.quadraticCurveTo(-0.06, 0.02, 0, 0.02);
      p.quadraticCurveTo(0.06, 0.02, 0.09, 0.2);
      p.closePath();
    });
  });
  shape(pen, roof, (p) => {
    p.moveTo(x + width / 2 - 0.24, -1.66);
    p.lineTo(x + width / 2, -1.87);
    p.lineTo(x + width / 2 + 0.24, -1.66);
    p.closePath();
  });
  neighborWindow(pen, lot, now, 0.5, 0.42);
  pane(pen, x + width - 0.7, -0.81, 0.5, 0.42);
  door(pen, x + width / 2, 0.44, 0.7, lot.door);
  box(pen, C.paper, x + width / 2 - 0.38, -1.02, 0.76, 0.2, 0.02);
  lettering(pen, "School", x + width / 2, -0.915, 0.14, C.ink);
}

function park(pen: Pen, lot: Lot, now: number): void {
  const { x, width } = lot;
  shape(pen, C.leaf, (p) => {
    p.moveTo(x, 0);
    p.quadraticCurveTo(x + width / 2, -0.28, x + width, 0);
    p.closePath();
  });
  tree(pen, x + 1.15, -0.08, 1.5, now, 0);
  tree(pen, x + 2.72, -0.04, 1.75, now, 2);
  limb(pen, C.metal, 0.05, [x + 0.12, 0], [x + 0.12, -1.0]);
  limb(pen, C.metal, 0.05, [x + 0.82, 0], [x + 0.82, -1.0]);
  stroke(pen, C.ink, 0.1, () => pen.arc(x + 0.47, -1.0, 0.35, Math.PI, 0));
  stroke(pen, C.metal, 0.06, () => pen.arc(x + 0.47, -1.0, 0.35, Math.PI, 0));
  lettering(pen, "Park", x + 0.47, -1.08, 0.17, C.ink);
  // The bench he likes.
  const bench = x + 1.95;
  for (const side of [-0.3, 0.3]) limb(pen, C.metal, 0.035, [bench + side, 0.12], [bench + side, -0.13], [bench + side - 0.03, -0.42]);
  for (const y of [-0.4, -0.3]) box(pen, C.wood, bench - 0.4, y, 0.78, 0.065, 0.02);
  box(pen, C.wood, bench - 0.4, -0.17, 0.8, 0.07, 0.02);
}

export function tree(pen: Pen, x: number, y: number, height: number, now: number, seed: number): void {
  const sway = wave(now + seed, 0.9, 0.02);
  limb(pen, C.trunk, 0.09, [x, y], [x + sway * 0.3, y - height * 0.5]);
  const top = y - height * 0.72;
  for (const [dx, dy, size] of [[-0.24, 0.1, 0.27], [0.26, 0.08, 0.28], [0, -0.14, 0.34]] as const) {
    oval(pen, dx === 0 ? C.leaf : C.leafDark, x + dx + sway, top + dy, size, size * 0.92);
  }
}

function pane(pen: Pen, x: number, y: number, width: number, height: number, fill: string = C.glass): void {
  box(pen, C.white, x - 0.03, y - 0.03, width + 0.06, height + 0.06, 0.01);
  box(pen, fill, x, y, width, height, 0, 0.012);
  stroke(pen, C.ink, 0.012, () => {
    pen.moveTo(x + width / 2, y);
    pen.lineTo(x + width / 2, y + height);
  });
}

/** The window in which somebody appears once their phone has rung. */
function neighborWindow(pen: Pen, lot: Lot, now: number, width: number, height: number): void {
  const { x, y } = windowOf(lot);
  const left = x - width / 2;
  const top = y - height / 2;
  const home = lot.litUntil > now;
  if (!home) {
    pane(pen, left, top, width, height);
    return;
  }
  box(pen, C.white, left - 0.03, top - 0.03, width + 0.06, height + 0.06, 0.01);
  box(pen, C.lit, left, top, width, height, 0, 0.012);
  pen.save();
  pen.beginPath();
  pen.rect(left, top, width, height);
  pen.clip();
  const age = now - lot.litSince;
  const rise = Math.min(1, Math.max(0, age) * 4) * Math.min(1, (lot.litUntil - now) * 3);
  at(pen, x - 0.03, top + height + 0.36 - rise * 0.36, () => {
    const { clothes, skin } = lot.neighbor;
    shape(pen, clothes, (p) => p.roundRect(-0.13, -0.13, 0.26, 0.3, 0.09));
    face(pen, lot.neighbor, 0, -0.2, age < 4 && Math.sin(now * 13) > 0);
    limb(pen, clothes, 0.055, [-0.08, -0.05], [-0.15, -0.1], [-0.07, -0.18]);
    box(pen, C.ink, -0.075, -0.255, 0.035, 0.1, 0.012, 0);
    oval(pen, skin, -0.055, -0.19, 0.026, undefined, 0.012);
  }, 1);
  pen.restore();
}

function door(pen: Pen, x: number, width: number, height: number, color: string): void {
  box(pen, C.white, x - width / 2 - 0.035, -height - 0.035, width + 0.07, height + 0.035);
  box(pen, color, x - width / 2, -height, width, height);
  box(pen, C.glass, x - width * 0.28, -height + 0.08, width * 0.56, 0.16, 0.01, 0.012);
  oval(pen, C.paper, x + width * 0.32, -height * 0.45, 0.02, 0.02, 0.01);
  box(pen, PLINTH, x - width / 2 - 0.07, -0.05, width + 0.14, 0.05);
}

/** Lines around the window, as in a comic. */
function ringing(pen: Pen, lot: Lot, now: number): void {
  const { x, y } = windowOf(lot);
  const burst = 0.34 + Math.abs(wave(now, 14, 0.05));
  stroke(pen, C.ink, 0.028, () => {
    for (let i = 0; i < 7; i++) {
      const angle = -Math.PI + (i / 6) * Math.PI;
      pen.moveTo(x + Math.cos(angle) * burst * 1.15, y + Math.sin(angle) * burst);
      pen.lineTo(x + Math.cos(angle) * (burst + 0.11) * 1.15, y + Math.sin(angle) * (burst + 0.11));
    }
  });
  at(pen, x, y, () => { // the phone itself
    pen.rotate(wave(now, 40, 0.2));
    box(pen, C.white, -0.075, -0.14, 0.15, 0.28, 0.03);
    box(pen, C.vest, -0.05, -0.105, 0.1, 0.19, 0.01, 0.01);
  });
}

export function lamp(pen: Pen, x: number): void {
  limb(pen, C.metal, 0.035, [x, 0.06], [x, -1.25]);
  shape(pen, C.white, (p) => {
    p.moveTo(x - 0.08, -1.25);
    p.lineTo(x + 0.08, -1.25);
    p.lineTo(x + 0.11, -1.46);
    p.lineTo(x - 0.11, -1.46);
    p.closePath();
  });
  box(pen, C.metal, x - 0.13, -1.5, 0.26, 0.05, 0.02);
}

export function drawVehicle(pen: Pen, { kind, x, facing, stride }: Passer): void {
  at(pen, x, 0.56, () => {
    const shake = Math.sin(stride * 1.7) * 0.006;
    pen.translate(0, shake);
    if (kind === "bus") {
      box(pen, "#c9d2d3", -1.1, -0.98, 2.2, 0.84, 0.1);
      box(pen, "#a9b6b8", -1.1, -0.42, 2.2, 0.13);
      for (let i = 0; i < 4; i++) {
        box(pen, C.glass, -0.98 + i * 0.43, -0.86, 0.36, 0.34, 0.03, 0.013);
        if (i !== 1) face(pen, { skin: ["#d9a273", "", "#a86f47", "#f3cfae"][i] ?? "#d9a273", hair: "#4a4442", clothes: "", style: i }, -0.8 + i * 0.43, -0.6);
      }
      box(pen, C.glass, 0.78, -0.86, 0.29, 0.6, 0.03, 0.013);
      box(pen, C.ink, 0.72, -1.05, 0.36, 0.11, 0.02);
      lettering(pen, "12", facing === 1 ? 0.9 : -0.9, -0.994, 0.09, C.paper);
    } else {
      shape(pen, C.paper, (p) => { // the mail van
        p.moveTo(-0.62, -0.13);
        p.lineTo(-0.62, -0.78);
        p.quadraticCurveTo(-0.62, -0.84, -0.56, -0.84);
        p.lineTo(0.28, -0.84);
        p.quadraticCurveTo(0.36, -0.84, 0.42, -0.72);
        p.lineTo(0.54, -0.47);
        p.lineTo(0.66, -0.41);
        p.quadraticCurveTo(0.7, -0.39, 0.7, -0.33);
        p.lineTo(0.7, -0.13);
        p.closePath();
      });
      shape(pen, C.glass, (p) => {
        p.moveTo(0.14, -0.74);
        p.lineTo(0.27, -0.74);
        p.quadraticCurveTo(0.32, -0.74, 0.35, -0.67);
        p.lineTo(0.44, -0.47);
        p.lineTo(0.14, -0.47);
        p.closePath();
      }, 0.013);
      shape(pen, C.white, (p) => p.rect(-0.42, -0.62, 0.34, 0.22), 0.016);
      stroke(pen, C.ink, 0.016, () => {
        pen.moveTo(-0.42, -0.62);
        pen.lineTo(-0.25, -0.49);
        pen.lineTo(-0.08, -0.62);
      });
    }
    for (const wheel of kind === "bus" ? [-0.65, 0.68] : [-0.36, 0.42]) {
      oval(pen, C.ink, wheel, -0.13, 0.135, undefined, 0);
      oval(pen, C.glass, wheel, -0.13, 0.06, undefined, 0);
      const angle = stride * 1.3;
      stroke(pen, C.ink, 0.015, () => {
        pen.moveTo(wheel - Math.cos(angle) * 0.055, -0.13 - Math.sin(angle) * 0.055);
        pen.lineTo(wheel + Math.cos(angle) * 0.055, -0.13 + Math.sin(angle) * 0.055);
      });
    }
  }, facing, 0.9);
}
