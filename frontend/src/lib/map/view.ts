import type { Place, Point } from "@/lib/point";

/** What the map shows. It knows nothing about calls or events. */
export interface MapScene {
  landmarks: Place[];
  people: MapPerson[];
  /** Where the missing person was last known to be. */
  lastKnown?: { label: string; point: Point; found: boolean };
  reports: MapReport[];
  routes: MapRoute[];
}

export interface MapPerson {
  id: string;
  name: string;
  point: Point;
  searching: boolean;
}

export interface MapReport {
  id: string;
  label: string;
  point: Point;
  trusted: boolean;
}

export interface MapRoute {
  id: string;
  from: Point;
  to: Point;
  /** False while the person has not heard the news yet. */
  known: boolean;
}

/** A map on the page. Another map library only needs to provide this. */
export interface MapView {
  draw(scene: MapScene): void;
  destroy(): void;
}

export interface MapOptions {
  container: HTMLElement;
  /** Runs if streets cannot be loaded. Positions are still shown. */
  onStreetsMissing(): void;
}
