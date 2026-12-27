import { WALTER_STANDS_AT } from "@/constants/street";
import { drawStreet } from "./draw/scene";
import { greet, ring, ringNearby, step, touched } from "./step";
import type { Spot, View } from "./types";
import { newStreet } from "./world";

export interface StreetView {
  setPlaying(playing: boolean): void;
  /** Rings a phone near Walter. */
  ring(): void;
  destroy(): void;
}

interface Options {
  canvas: HTMLCanvasElement;
  /** The free part of the page, which the street fills from top to bottom. */
  room: HTMLElement;
  /** Where pointer movements are noticed, even above text. */
  area: HTMLElement;
  playing: boolean;
}

/** Highest house, and pavement and road below, in units. */
const ABOVE = 1.98;
const BELOW = 0.66;
/** Longer pauses, such as a hidden tab, are not caught up with. */
const LONGEST_STEP = 0.05;
const SHARPEST = 2;

export function openStreet({ canvas, room, area, playing: startsPlaying }: Options): StreetView {
  const pen = canvas.getContext("2d");
  if (!pen) throw new Error("this browser cannot draw on a canvas");
  const street = newStreet(Math.floor(Math.random() * 2 ** 31));
  let playing = startsPlaying;
  let visible = true;
  let frame = 0;
  let last = 0;
  let unit = 100;
  let foot = 0;
  let pointer: Spot | undefined; // on the page, because the street moves below it

  function measure() {
    const outer = canvas.getBoundingClientRect();
    const free = room.getBoundingClientRect();
    const density = Math.min(window.devicePixelRatio || 1, SHARPEST);
    canvas.width = Math.round(outer.width * density);
    canvas.height = Math.round(outer.height * density);
    unit = free.height / (ABOVE + BELOW);
    foot = free.top - outer.top + ABOVE * unit;
    paint();
  }

  function view(): View {
    const { width } = canvas.getBoundingClientRect();
    const left = street.walter.x - (width / unit) * WALTER_STANDS_AT;
    return { left, width: width / unit, pointer: pointer && { x: left + pointer.x / unit, y: (pointer.y - foot) / unit } };
  }

  function paint() {
    if (!pen || canvas.width === 0) return;
    const seen = view();
    const density = canvas.width / (seen.width * unit);
    pen.setTransform(1, 0, 0, 1, 0, 0);
    pen.clearRect(0, 0, canvas.width, canvas.height);
    pen.setTransform(unit * density, 0, 0, unit * density, -seen.left * unit * density, foot * density);
    const under = seen.pointer && touched(street, seen.pointer);
    canvas.style.cursor = under ? "pointer" : "default";
    drawStreet(pen, street, seen, under && "lot" in under ? under.lot : undefined);
  }

  function tick(time: number) {
    const seconds = Math.min((time - last) / 1000, LONGEST_STEP);
    last = time;
    step(street, seconds, view());
    paint();
    frame = requestAnimationFrame(tick);
  }

  function run() {
    cancelAnimationFrame(frame);
    if (!playing || !visible) return;
    last = performance.now();
    frame = requestAnimationFrame(tick);
  }

  const place = (event: PointerEvent): Spot => {
    const { left, top } = canvas.getBoundingClientRect();
    return { x: event.clientX - left, y: event.clientY - top };
  };
  const onMove = (event: PointerEvent) => {
    pointer = place(event);
  };
  const onLeave = () => {
    pointer = undefined;
  };
  const onDown = (event: PointerEvent) => {
    if (!playing) return;
    pointer = place(event);
    const seen = view();
    const under = seen.pointer && touched(street, seen.pointer);
    if (!under) return;
    if ("walter" in under) greet(street);
    else ring(street, under.lot, seen);
  };

  area.addEventListener("pointermove", onMove);
  area.addEventListener("pointerleave", onLeave);
  canvas.addEventListener("click", onDown as EventListener);
  const sizes = new ResizeObserver(measure);
  sizes.observe(room);
  sizes.observe(canvas);
  const sight = new IntersectionObserver(([entry]) => {
    visible = entry?.isIntersecting ?? true;
    run();
  });
  sight.observe(canvas);

  // The first picture needs a street, even if nothing ever moves.
  measure();
  step(street, 0, view());
  paint();
  void document.fonts.ready.then(paint);
  run();

  return {
    setPlaying(next) {
      playing = next;
      run();
    },
    ring: () => ringNearby(street, view()),
    destroy() {
      cancelAnimationFrame(frame);
      sizes.disconnect();
      sight.disconnect();
      area.removeEventListener("pointermove", onMove);
      area.removeEventListener("pointerleave", onLeave);
      canvas.removeEventListener("click", onDown as EventListener);
    },
  };
}
