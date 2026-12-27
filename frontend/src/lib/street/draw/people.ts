import { STREET_COLORS as C } from "@/constants/street";
import type { Cat, Companion, Look, Passer, Pigeon, Spot, Walter } from "../types";
import { type Pen, at, limb, oval, shape, stroke, wave } from "./pen";

const TROUSERS = "#6d7a7e";
const SLIPPER = "#b59c86";
const WALTER_SKIN = "#f1cdb0";

/** Walter: white hair, blue cardigan, his old mail bag, and still in slippers. */
export function drawWalter(pen: Pen, walter: Walter, now: number, pointer?: Spot): void {
  const { does, since, stride } = walter;
  const age = now - since;
  const walking = does === "walk";
  const swing = walking ? Math.sin(stride) : 0;
  const sitting = does === "sit";
  const bob = walking ? Math.abs(Math.cos(stride)) * 0.012 : wave(now, 2, 0.004);

  at(pen, walter.x, 0.16 - bob - (sitting ? 0.0 : 0), () => {
    if (sitting) {
      const kick = wave(now, 2.4, 0.03);
      limb(pen, TROUSERS, 0.095, [0, -0.33], [0.2, -0.32], [0.21 + kick, -0.06]);
      slipper(pen, 0.24 + kick, -0.03);
      limb(pen, TROUSERS, 0.095, [0, -0.33], [0.24, -0.31], [0.25 - kick, -0.05]);
      slipper(pen, 0.28 - kick, -0.02);
    } else {
      leg(pen, TROUSERS, -swing, 0.095, true);
      leg(pen, TROUSERS, swing, 0.095, true);
    }

    const drop = sitting ? 0.05 : 0;
    pen.save();
    pen.translate(0, drop);
    // The arm behind him.
    limb(pen, C.cardiganShade, 0.075, [0.0, -0.67], [-0.03 - swing * 0.09, -0.52], [0.0 - swing * 0.17, -0.4]);
    // A round, slightly stooped body.
    shape(pen, C.cardigan, (p) => {
      p.moveTo(-0.07, -0.74);
      p.bezierCurveTo(-0.17, -0.66, -0.17, -0.45, -0.14, -0.34);
      p.quadraticCurveTo(0.0, -0.3, 0.14, -0.34);
      p.bezierCurveTo(0.2, -0.46, 0.17, -0.64, 0.09, -0.73);
      p.closePath();
    });
    shape(pen, C.white, (p) => { // his shirt
      p.moveTo(0.03, -0.75);
      p.lineTo(0.1, -0.73);
      p.lineTo(0.125, -0.62);
      p.closePath();
    });
    stroke(pen, C.ink, 0.012, () => {
      pen.moveTo(0.125, -0.62);
      pen.quadraticCurveTo(0.165, -0.48, 0.125, -0.34);
    });
    for (const y of [-0.55, -0.47, -0.39]) oval(pen, C.white, 0.115, y, 0.011, 0.011, 0);
    // The bag he carried for forty years.
    stroke(pen, C.bag, 0.032, () => {
      pen.moveTo(0.07, -0.71);
      pen.lineTo(-0.13, -0.42);
    });
    at(pen, -0.13, -0.4 + Math.abs(swing) * 0.01, () => {
      shape(pen, C.bag, (p) => p.roundRect(-0.1, -0.06, 0.18, 0.15, 0.03));
      shape(pen, "#b7a48f", (p) => {
        p.moveTo(-0.1, -0.05);
        p.lineTo(0.08, -0.05);
        p.lineTo(0.06, 0.03);
        p.lineTo(-0.08, 0.03);
        p.closePath();
      });
      shape(pen, C.white, (p) => p.rect(-0.06, -0.11, 0.09, 0.05), 0.012); // one letter looks out
    });

    head(pen, walter, now, pointer);

    // The arm in front says what he is doing.
    if (does === "wave" || (does === "meet" && age < 2)) {
      const hand = wave(now, 9, 0.05);
      limb(pen, C.cardigan, 0.078, [0.03, -0.66], [0.2, -0.63], [0.29 + hand * 0.4, -0.82]);
      oval(pen, WALTER_SKIN, 0.3 + hand, -0.87, 0.042);
    } else if (does === "mail") {
      const reach = Math.min(1, age * 2) * (age > 2.6 ? Math.max(0, 1 - (age - 2.6) * 2) : 1);
      limb(pen, C.cardigan, 0.078, [0.03, -0.66], [0.1, -0.55], [0.12 + reach * 0.16, -0.46 - reach * 0.02]);
      oval(pen, WALTER_SKIN, 0.15 + reach * 0.16, -0.46 - reach * 0.02, 0.04);
      if (age < 1.7) shape(pen, C.white, (p) => p.rect(0.17 + reach * 0.16, -0.51 - reach * 0.02, 0.1, 0.065), 0.012);
    } else if (does === "look") {
      limb(pen, C.cardigan, 0.078, [0.03, -0.66], [0.22, -0.7], [0.2, -0.89]); // shades his eyes
      oval(pen, WALTER_SKIN, 0.17, -0.935, 0.05, 0.026, undefined, -0.15);
    } else if (sitting) {
      limb(pen, C.cardigan, 0.078, [0.03, -0.66], [0.07, -0.5], [0.17, -0.42 + wave(now, 5, 0.01)]);
      oval(pen, WALTER_SKIN, 0.2, -0.41, 0.04);
    } else {
      limb(pen, C.cardigan, 0.078, [0.03, -0.66], [0.02 + swing * 0.1, -0.52], [0.07 + swing * 0.18, -0.41]);
      oval(pen, WALTER_SKIN, 0.085 + swing * 0.19, -0.385, 0.04);
    }
    pen.restore();
  });
}

function head(pen: Pen, walter: Walter, now: number, pointer?: Spot): void {
  const x = 0.075;
  const y = -0.86;
  const away = pointer ? { x: pointer.x - walter.x - x, y: pointer.y - 0.16 - y } : { x: 1, y: 0.1 };
  const far = Math.max(1, Math.hypot(away.x, away.y));
  const searching = walter.does === "look" ? wave(now, 2.2, 0.12) : 0;
  pen.save();
  pen.translate(x, y + 0.08);
  pen.rotate(Math.max(-0.16, Math.min(0.16, (away.y / far) * 0.16)) + searching * 0.5);
  pen.translate(0, -0.08);
  shape(pen, C.white, (p) => { // hair behind
    p.arc(-0.09, -0.02, 0.062, 0, Math.PI * 2);
    p.closePath();
    p.moveTo(-0.02, 0.05);
    p.arc(-0.085, 0.05, 0.05, 0, Math.PI * 2);
  });
  oval(pen, WALTER_SKIN, 0, 0, 0.115, 0.122);
  shape(pen, C.white, (p) => { // and what is left on top
    p.moveTo(-0.11, -0.04);
    p.bezierCurveTo(-0.13, -0.15, -0.04, -0.18, 0.0, -0.145);
    p.bezierCurveTo(0.03, -0.17, 0.09, -0.15, 0.085, -0.095);
    p.bezierCurveTo(0.03, -0.12, -0.03, -0.1, -0.05, -0.06);
    p.bezierCurveTo(-0.06, -0.02, -0.08, 0.01, -0.1, 0.02);
    p.closePath();
  });
  oval(pen, WALTER_SKIN, -0.045, 0.012, 0.026, 0.034, 0.013); // ear
  const blink = now % 4.3 < 0.13;
  const eye = { x: 0.06, y: -0.018 };
  stroke(pen, C.ink, 0.011, () => pen.arc(eye.x, eye.y, 0.037, 0, Math.PI * 2)); // glasses
  stroke(pen, C.ink, 0.011, () => {
    pen.moveTo(eye.x - 0.037, eye.y);
    pen.lineTo(-0.035, eye.y - 0.004);
  });
  if (blink) {
    stroke(pen, C.ink, 0.012, () => {
      pen.moveTo(eye.x - 0.018, eye.y);
      pen.lineTo(eye.x + 0.018, eye.y);
    });
  } else {
    oval(pen, C.ink, eye.x + (away.x / far) * 0.014, eye.y + (away.y / far) * 0.014, 0.0135, 0.0165, 0);
  }
  stroke(pen, C.white, 0.022, () => {
    pen.moveTo(eye.x - 0.028, eye.y - 0.055);
    pen.quadraticCurveTo(eye.x + 0.005, eye.y - 0.075, eye.x + 0.032, eye.y - 0.052);
  });
  oval(pen, "#eab996", 0.118, 0.018, 0.034, 0.029, 0.013); // a good nose
  const glad = walter.does === "wave" || walter.does === "meet";
  if (glad) {
    shape(pen, "#8c4a43", (p) => {
      p.arc(0.062, 0.066, 0.03, 0, Math.PI);
      p.closePath();
    }, 0.01);
  } else {
    stroke(pen, C.ink, 0.011, () => pen.arc(0.058, 0.058, 0.03, 0.35, 2.3));
  }
  // A soft moustache, without an outline, so that it never looks like teeth.
  oval(pen, C.white, 0.058, 0.052, 0.036, 0.017, 0, 0.25);
  oval(pen, C.white, 0.092, 0.05, 0.026, 0.016, 0, -0.3);
  pen.restore();
}

function slipper(pen: Pen, x: number, y: number): void {
  oval(pen, SLIPPER, x, y, 0.072, 0.036);
  oval(pen, C.white, x - 0.035, y - 0.022, 0.03, 0.014, 0.01);
}

function leg(pen: Pen, color: string, swing: number, width: number, slippers = false): void {
  const lift = Math.max(0, swing) * 0.03;
  const foot = swing * 0.14;
  limb(pen, color, width, [0, -0.4], [foot * 0.55 + 0.012, -0.21], [foot, -0.055 - lift]);
  if (slippers) slipper(pen, foot + 0.03, -0.03 - lift);
  else oval(pen, C.ink, foot + 0.03, -0.028 - lift, 0.065, 0.03, 0);
}

interface Pose {
  stride: number;
  moving: boolean;
  /** 1 walks, 2 runs. */
  pace?: number;
  waving?: boolean;
  /** Neighbors who came out to help wear a vest. */
  helps?: boolean;
  /** The arm in front holds something, such as a leash. */
  holds?: boolean;
  headphones?: boolean;
}

function person(pen: Pen, look: Look, now: number, pose: Pose): void {
  const { stride, moving, pace = 1, waving, helps, holds } = pose;
  const swing = moving ? Math.sin(stride) * pace : 0;
  const bob = moving ? Math.abs(Math.cos(stride)) * 0.015 * pace : wave(now, 2.2, 0.004);
  pen.save();
  pen.translate(0, -bob);
  leg(pen, "#66757a", -swing, 0.088);
  leg(pen, "#66757a", swing, 0.088);
  limb(pen, look.clothes, 0.068, [0, -0.7], [-0.03 - swing * 0.1, -0.55], [pace > 1 ? 0.08 - swing * 0.12 : -swing * 0.17, -0.44]);
  shape(pen, look.clothes, (p) => {
    p.moveTo(-0.075, -0.77);
    p.bezierCurveTo(-0.13, -0.68, -0.125, -0.48, -0.11, -0.37);
    p.lineTo(0.11, -0.37);
    p.bezierCurveTo(0.135, -0.5, 0.12, -0.68, 0.075, -0.77);
    p.closePath();
  });
  if (helps) {
    shape(pen, C.vest, (p) => {
      p.moveTo(-0.08, -0.765);
      p.bezierCurveTo(-0.128, -0.68, -0.123, -0.52, -0.115, -0.42);
      p.lineTo(0.115, -0.42);
      p.bezierCurveTo(0.133, -0.54, 0.12, -0.68, 0.08, -0.765);
      p.lineTo(0.035, -0.75);
      p.lineTo(0.06, -0.62);
      p.lineTo(-0.01, -0.75);
      p.closePath();
    });
    stroke(pen, C.white, 0.028, () => {
      pen.moveTo(-0.108, -0.53);
      pen.lineTo(0.112, -0.53);
    });
  }
  face(pen, look, 0.03, -0.88);
  if (pose.headphones) {
    stroke(pen, C.ink, 0.02, () => pen.arc(0.02, -0.9, 0.12, Math.PI * 1.05, Math.PI * 1.9));
    oval(pen, C.slate, -0.005, -0.875, 0.03, 0.038);
  }
  if (waving) {
    const hand = wave(now, 9, 0.045);
    limb(pen, look.clothes, 0.07, [0.02, -0.7], [0.18, -0.66], [0.25 + hand * 0.4, -0.84]);
    oval(pen, look.skin, 0.26 + hand, -0.89, 0.038);
  } else if (holds) {
    limb(pen, look.clothes, 0.07, [0.02, -0.7], [0.08, -0.56], [0.2, -0.55]);
    oval(pen, look.skin, 0.23, -0.55, 0.036);
  } else {
    const bend = pace > 1 ? 0.12 : 0.03;
    limb(pen, look.clothes, 0.07, [0.02, -0.7], [swing * 0.09, -0.56], [bend + swing * 0.16, pace > 1 ? -0.55 : -0.44]);
    oval(pen, look.skin, bend + 0.015 + swing * 0.17, pace > 1 ? -0.57 : -0.415, 0.036);
  }
  pen.restore();
}

/** A head that looks to the right. */
export function face(pen: Pen, look: Look, x: number, y: number, talking = false): void {
  at(pen, x, y, () => {
    if (look.style === 1) shape(pen, look.hair, (p) => p.roundRect(-0.128, -0.09, 0.11, 0.24, 0.05));
    if (look.style === 2) oval(pen, look.hair, -0.09, -0.11, 0.055);
    oval(pen, look.skin, 0, 0, 0.105, 0.112);
    if (look.style === 3) {
      shape(pen, look.hair, (p) => {
        p.moveTo(-0.06, 0.02);
        p.bezierCurveTo(-0.05, 0.16, 0.09, 0.16, 0.1, 0.035);
        p.quadraticCurveTo(0.03, 0.05, -0.06, 0.02);
        p.closePath();
      });
    } else {
      shape(pen, look.hair, (p) => {
        p.moveTo(-0.108, 0.02);
        p.bezierCurveTo(-0.14, -0.13, 0.03, -0.18, 0.098, -0.05);
        p.bezierCurveTo(0.03, -0.075, -0.03, -0.07, -0.05, -0.02);
        p.bezierCurveTo(-0.07, 0.0, -0.09, 0.02, -0.108, 0.02);
        p.closePath();
      });
    }
    oval(pen, C.ink, 0.05, -0.008, 0.013, 0.017, 0);
    oval(pen, look.skin, 0.105, 0.02, 0.022, 0.019, 0.012);
    if (talking) oval(pen, "#8c4a43", 0.06, 0.06, 0.018, 0.022, 0.009);
    else stroke(pen, C.ink, 0.012, () => pen.arc(0.052, 0.04, 0.026, 0.3, 2.1));
  });
}

export function drawCompanion(pen: Pen, companion: Companion, now: number, walterWalks: boolean): void {
  if (now < companion.since) return;
  const age = now - companion.since;
  const waving = (companion.does === "leave" && age < 2.4) || (companion.does === "walk" && age < 2.2);
  const moving = companion.does === "come" || (companion.does === "walk" && walterWalks) || (companion.does === "leave" && age >= 2.4);
  // They come out of the door and step down onto the pavement.
  const y = companion.does === "come" ? 0.02 + Math.min(1, age / 0.8) * 0.1 : 0.12;
  at(pen, companion.x, y, () => person(pen, companion.look, now, { stride: companion.stride, moving, waving, helps: true }), companion.facing);
}

export function drawPasser(pen: Pen, passer: Passer, now: number): void {
  const { kind, x, facing, stride, look } = passer;
  if (kind === "jogger") {
    at(pen, x, 0.08, () => person(pen, look, now, { stride, moving: true, pace: 1.7, headphones: true }), facing, 0.96);
  } else if (kind === "dog") {
    at(pen, x, 0.08, () => {
      const pull = wave(now, 3, 0.02);
      stroke(pen, C.ink, 0.012, () => {
        pen.moveTo(0.23, -0.55);
        pen.quadraticCurveTo(0.4, -0.25, 0.62 + pull, -0.27);
      });
      person(pen, look, now, { stride, moving: true, holds: true });
      at(pen, 0.72 + pull, 0, () => dog(pen, stride * 1.6, now));
    }, facing);
  } else if (kind === "bicycle") {
    at(pen, x, 0.47, () => bicycle(pen, look, stride), facing, 0.92);
  }
}

function dog(pen: Pen, stride: number, now: number): void {
  const coat = "#b7a893";
  for (const [x, turn] of [[-0.12, 0], [0.1, Math.PI], [-0.08, Math.PI], [0.14, 0]] as const) {
    limb(pen, coat, 0.034, [x, -0.14], [x + Math.sin(stride + turn) * 0.05, -0.02]);
  }
  limb(pen, coat, 0.03, [-0.16, -0.21], [-0.23 + wave(now, 14, 0.02), -0.31]);
  shape(pen, coat, (p) => p.roundRect(-0.19, -0.26, 0.36, 0.14, 0.07));
  oval(pen, coat, 0.19, -0.3, 0.075, 0.065);
  oval(pen, coat, 0.25, -0.28, 0.05, 0.035);
  oval(pen, C.ink, 0.292, -0.292, 0.016, 0.013, 0);
  oval(pen, "#8f7f6b", 0.15, -0.29, 0.03, 0.055, 0.013, 0.3);
  oval(pen, C.ink, 0.21, -0.315, 0.01, 0.012, 0);
}

function bicycle(pen: Pen, look: Look, stride: number): void {
  const turn = stride * 0.9;
  for (const x of [-0.26, 0.28]) {
    stroke(pen, C.ink, 0.03, () => pen.arc(x, -0.17, 0.165, 0, Math.PI * 2));
    stroke(pen, C.metal, 0.009, () => {
      for (let i = 0; i < 3; i++) {
        const angle = turn + (i * Math.PI) / 3;
        pen.moveTo(x - Math.cos(angle) * 0.15, -0.17 - Math.sin(angle) * 0.15);
        pen.lineTo(x + Math.cos(angle) * 0.15, -0.17 + Math.sin(angle) * 0.15);
      }
    });
  }
  const pedal = (offset: number): [number, number] => [0.0 + Math.cos(turn + offset) * 0.07, -0.19 + Math.sin(turn + offset) * 0.07];
  const rider = (offset: number) => {
    const [x, y] = pedal(offset);
    limb(pen, "#66757a", 0.07, [-0.12, -0.5], [0.09, -0.4 + y * 0.35 + 0.05], [x, y]);
    oval(pen, C.ink, x + 0.025, y + 0.02, 0.05, 0.024, 0);
  };
  rider(Math.PI);
  limb(pen, "#a48a86", 0.026, [-0.26, -0.17], [0.0, -0.19], [0.2, -0.45], [-0.1, -0.42], [0.0, -0.19]);
  limb(pen, "#a48a86", 0.026, [-0.26, -0.17], [-0.1, -0.42], [-0.12, -0.47]);
  limb(pen, "#a48a86", 0.026, [0.28, -0.17], [0.19, -0.5]);
  oval(pen, C.ink, -0.12, -0.485, 0.07, 0.022, 0);
  rider(0);
  limb(pen, look.clothes, 0.15, [-0.09, -0.56], [0.0, -0.74]);
  limb(pen, look.clothes, 0.055, [0.0, -0.74], [0.09, -0.62], [0.21, -0.53]);
  face(pen, look, 0.07, -0.92);
  shape(pen, "#b9c7c6", (p) => { // helmet
    p.arc(0.055, -0.95, 0.125, Math.PI * 0.98, Math.PI * 1.98);
    p.closePath();
  });
}

export function drawCat(pen: Pen, cat: Cat, now: number): void {
  const coat = "#77848a";
  const sits = cat.sittingSince > 0;
  at(pen, cat.x, cat.y, () => {
    const tail = wave(now, sits ? 1.6 : 4, 0.05);
    if (sits) {
      limb(pen, coat, 0.035, [-0.06, -0.03], [-0.16, -0.03], [-0.19 + tail, -0.11]);
      shape(pen, coat, (p) => {
        p.moveTo(-0.09, 0);
        p.bezierCurveTo(-0.13, -0.13, -0.02, -0.2, 0.02, -0.2);
        p.bezierCurveTo(0.08, -0.17, 0.07, -0.05, 0.075, 0);
        p.closePath();
      });
      cathead(pen, coat, 0.045, -0.24, now);
      return;
    }
    limb(pen, coat, 0.035, [-0.13, -0.15], [-0.2, -0.22], [-0.2 + tail, -0.33]);
    for (const [x, turn] of [[-0.1, 0], [0.07, Math.PI], [-0.07, Math.PI], [0.1, 0]] as const) {
      limb(pen, coat, 0.03, [x, -0.1], [x + Math.sin(cat.stride + turn) * 0.05, -0.015]);
    }
    shape(pen, coat, (p) => p.roundRect(-0.16, -0.19, 0.3, 0.11, 0.055));
    cathead(pen, coat, 0.16, -0.22, now);
  }, cat.facing);
}

function cathead(pen: Pen, coat: string, x: number, y: number, now: number): void {
  shape(pen, coat, (p) => {
    p.moveTo(x - 0.065, y - 0.02);
    p.lineTo(x - 0.055, y - 0.105);
    p.lineTo(x - 0.008, y - 0.062);
    p.lineTo(x + 0.03, y - 0.105);
    p.lineTo(x + 0.06, y - 0.02);
    p.closePath();
  });
  oval(pen, coat, x, y, 0.07, 0.06);
  if (now % 5.1 > 0.15) for (const side of [-0.012, 0.038]) oval(pen, C.white, x + side, y - 0.01, 0.014, 0.017, 0.008);
  for (const side of [-0.009, 0.041]) oval(pen, C.ink, x + side, y - 0.009, 0.006, 0.013, 0);
  oval(pen, "#d8a5a0", x + 0.018, y + 0.018, 0.009, 0.007, 0);
}

export function drawPigeon(pen: Pen, pigeon: Pigeon, now: number): void {
  const flying = pigeon.flewAt > 0 ? now - pigeon.flewAt : -1;
  const side = pigeon.seed > 5 ? 1 : -1;
  // Up and away in a curve, then back down to where it was.
  const share = flying < 0 ? 0 : Math.min(1, flying / 7);
  const up = Math.sin(share * Math.PI);
  const x = pigeon.x + side * up * 1.6 + (flying < 0 ? wave(now + pigeon.seed, 0.4, 0.06) : 0);
  const y = pigeon.y - up * (1.7 + pigeon.seed * 0.05);
  const pecks = flying < 0 && (now * 0.6 + pigeon.seed) % 3 < 1 ? Math.abs(wave(now, 9, 0.04)) : 0;
  at(pen, x, y, () => {
    if (flying < 0) {
      stroke(pen, "#b98f86", 0.012, () => {
        pen.moveTo(-0.01, -0.04);
        pen.lineTo(-0.01, 0);
        pen.moveTo(0.015, -0.04);
        pen.lineTo(0.015, 0);
      });
    }
    shape(pen, "#a9b4b9", (p) => {
      p.moveTo(-0.11, -0.055);
      p.quadraticCurveTo(0.0, -0.13, 0.055, -0.07);
      p.quadraticCurveTo(0.0, -0.01, -0.11, -0.055);
      p.closePath();
    }, 0.012);
    oval(pen, "#8e9ba1", 0.05, -0.105 + pecks * 1.6, 0.027, 0.026, 0.012);
    shape(pen, "#c9b48a", (p) => {
      p.moveTo(0.072, -0.11 + pecks * 1.6);
      p.lineTo(0.098, -0.1 + pecks * 1.6);
      p.lineTo(0.072, -0.092 + pecks * 1.6);
      p.closePath();
    }, 0.008);
    if (flying >= 0) {
      const flap = wave(now + pigeon.seed, 26, 0.09);
      shape(pen, "#c3ccd0", (p) => {
        p.moveTo(-0.04, -0.08);
        p.lineTo(-0.03, -0.09 - flap);
        p.lineTo(0.03, -0.08);
        p.closePath();
      }, 0.012);
    }
  }, side as 1 | -1);
}
