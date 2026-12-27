import { describe, expect, it } from "vitest";
import { STREET_TIMES } from "@/constants/street";
import { greet, ring, step, touched } from "./step";
import type { Spot, Street } from "./types";
import { hasPhone, newStreet } from "./world";

const WIDTH = 9;
const viewOf = (street: Street, pointer?: Spot) => ({ left: street.walter.x - WIDTH * 0.6, width: WIDTH, pointer });

function live(street: Street, seconds: number, watch?: () => void) {
  for (let passed = 0; passed < seconds; passed += 1 / 30) {
    step(street, 1 / 30, viewOf(street));
    watch?.();
  }
}

function started(seed = 7): Street {
  const street = newStreet(seed);
  street.rangAt = 1e9; // nothing rings by itself
  live(street, 1);
  return street;
}

describe("the street", () => {
  it("goes on for an hour without gaps and without growing", () => {
    const street = newStreet(3);
    const done = new Set<string>();
    live(street, 3600, () => {
      done.add(street.walter.does);
      const { left, width } = viewOf(street);
      expect(street.lots[0]!.x).toBeLessThan(left);
      const last = street.lots.at(-1)!;
      expect(last.x + last.width).toBeGreaterThan(left + width);
    });
    expect([...done].sort()).toEqual(["look", "mail", "meet", "sit", "walk"]);
    expect(street.lots.length).toBeLessThan(18);
    expect(street.pigeons.length).toBeLessThan(30);
    expect(street.passers.length).toBeLessThan(8);
    expect(street.bubbles.length + street.wires.length + street.calls.length).toBeLessThan(12);
  });

  it("passes news from house to house until a neighbor joins Walter", () => {
    const street = started();
    const first = street.lots.find((lot) => hasPhone(lot) && lot.x > viewOf(street).left)!;
    ring(street, first.id, viewOf(street));
    street.rangAt = 1e9;
    expect(first.ringingUntil).toBeGreaterThan(street.now);

    const answered = new Set<number>();
    live(street, 20, () => street.lots.forEach((lot) => lot.litUntil > street.now && answered.add(lot.id)));
    expect(answered.size).toBeGreaterThan(1);
    expect(street.companion?.does).toBe("walk");
    expect(Math.abs(street.companion!.x - street.walter.x)).toBeLessThan(0.6);

    live(street, STREET_TIMES.company + 25);
    expect(street.companion).toBeUndefined();
  });

  it("rings by itself if nobody touches it", () => {
    const street = newStreet(11);
    live(street, STREET_TIMES.lonely + 5);
    expect(street.lots.some((lot) => lot.litSince > 0)).toBe(true);
  });

  it("lets Walter answer whoever touches him", () => {
    const street = started();
    const on = touched(street, { x: street.walter.x, y: -0.4 });
    expect(on).toEqual({ walter: true });
    greet(street);
    expect(street.walter.does).toBe("wave");
    live(street, 0.5);
    expect(street.bubbles).toMatchObject([{ who: "walter" }]);
    live(street, 5);
    expect(street.walter.does).not.toBe("wave");
  });

  it("scares the pigeons, but not for long", () => {
    const street = started();
    street.pigeons = [{ x: street.walter.x + 2, y: 0.2, home: street.walter.x + 2, seed: 1, flewAt: 0 }];
    const [pigeon] = street.pigeons;
    step(street, 1 / 30, viewOf(street, { x: pigeon!.x, y: 0.1 }));
    expect(pigeon!.flewAt).toBeGreaterThan(0);
    street.walter.does = "sit";
    street.walter.until = 1e9;
    live(street, 8);
    expect(pigeon!.flewAt).toBe(0);
  });
});
