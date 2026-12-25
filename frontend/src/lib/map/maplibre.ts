import {
  type GeoJSONSource,
  type LayerSpecification,
  LngLatBounds,
  Map as MapLibre,
  Marker,
  NavigationControl,
  type StyleSpecification,
  setWorkerUrl,
} from "maplibre-gl";
import "maplibre-gl/dist/maplibre-gl.css";
import "./markers.css";
import { MAP_COLORS, MAP_STYLE_TIMEOUT_MS, MAP_STYLE_URL, MAP_VIEW, MAP_WORKER_URL } from "@/constants/map";
import type { Point } from "@/lib/point";
import type { MapOptions, MapRoute, MapScene, MapView } from "./view";

const ROUTES = "routes";
const BUILDINGS = "buildings-3d";

/** Opens a 3D street map. It throws if the browser cannot draw one. */
export async function openMap({ container, onStreetsMissing }: MapOptions): Promise<MapView> {
  setWorkerUrl(MAP_WORKER_URL);
  const style = await loadStyle();
  if (!style) onStreetsMissing();

  const map = new MapLibre({
    container,
    style: style ?? plainStyle,
    pitch: MAP_VIEW.pitch,
    bearing: MAP_VIEW.bearing,
    maxZoom: MAP_VIEW.maxZoom,
    attributionControl: { compact: true },
  });
  map.addControl(new NavigationControl({ visualizePitch: true }), "top-right");

  const markers = new Map<string, { marker: Marker; element: HTMLElement }>();
  let latest: MapScene | undefined;
  let framed = false;
  let ready = false;
  map.on("load", () => {
    raiseBuildings(map);
    addRoutes(map);
    ready = true;
    if (latest) drawRoutes(map, latest.routes);
  });

  return {
    draw(scene) {
      latest = scene;
      if (!framed && scene.landmarks.length > 0) {
        framed = true;
        map.fitBounds(boundsOf(scene.landmarks.map(({ point }) => point)), {
          padding: MAP_VIEW.padding,
          pitch: MAP_VIEW.pitch,
          bearing: MAP_VIEW.bearing,
          animate: false,
        });
      }
      drawMarkers(map, markers, scene);
      if (ready) drawRoutes(map, scene.routes);
    },
    destroy() {
      map.remove();
    },
  };
}

const plainStyle: StyleSpecification = {
  version: 8,
  sources: {},
  layers: [{ id: "ground", type: "background", paint: { "background-color": MAP_COLORS.ground } }],
};

async function loadStyle(): Promise<StyleSpecification | undefined> {
  try {
    const response = await fetch(MAP_STYLE_URL, { signal: AbortSignal.timeout(MAP_STYLE_TIMEOUT_MS) });
    return response.ok ? ((await response.json()) as StyleSpecification) : undefined;
  } catch {
    return undefined;
  }
}

/** Gives buildings their height, which the flat style leaves out. */
function raiseBuildings(map: MapLibre) {
  const source = Object.entries(map.getStyle().sources).find(([, { type }]) => type === "vector")?.[0];
  if (!source) return;
  const firstLabel = map.getStyle().layers.find(({ type }) => type === "symbol")?.id;
  const buildings: LayerSpecification = {
    id: BUILDINGS,
    source,
    "source-layer": "building",
    type: "fill-extrusion",
    minzoom: 13,
    paint: {
      "fill-extrusion-color": MAP_COLORS.building,
      "fill-extrusion-height": ["coalesce", ["get", "render_height"], 6],
      "fill-extrusion-base": ["coalesce", ["get", "render_min_height"], 0],
      "fill-extrusion-opacity": 0.85,
    },
  };
  map.addLayer(buildings, firstLabel); // below the street names
}

function addRoutes(map: MapLibre) {
  map.addSource(ROUTES, { type: "geojson", data: { type: "FeatureCollection", features: [] } });
  const line = { "line-color": MAP_COLORS.news, "line-width": 5 } as const;
  map.addLayer({ id: "routes-known", type: "line", source: ROUTES, filter: ["get", "known"], layout: { "line-cap": "round" }, paint: line });
  map.addLayer({
    id: "routes-waiting",
    type: "line",
    source: ROUTES,
    filter: ["!", ["get", "known"]],
    paint: { ...line, "line-width": 3, "line-dasharray": [1.5, 1.5] },
  });
}

function drawRoutes(map: MapLibre, routes: MapRoute[]) {
  map.getSource<GeoJSONSource>(ROUTES)?.setData({
    type: "FeatureCollection",
    features: routes.map(({ from, to, known }) => ({
      type: "Feature",
      properties: { known },
      geometry: { type: "LineString", coordinates: [lngLat(from), lngLat(to)] },
    })),
  });
}

interface Pin {
  key: string;
  kind: string;
  label: string;
  point: Point;
}

/** Markers are ordinary elements, so they stay sharp and readable. */
function drawMarkers(map: MapLibre, markers: Map<string, { marker: Marker; element: HTMLElement }>, scene: MapScene) {
  const pins: Pin[] = [
    ...scene.landmarks.map(({ name, point }) => ({ key: `place:${name}`, kind: "place", label: name, point })),
    ...scene.reports.map(({ id, label, point, trusted }) => ({ key: `report:${id}`, kind: trusted ? "report" : "doubt", label, point })),
    ...scene.people.map(({ id, name, point, searching }) => ({ key: `person:${id}`, kind: searching ? "searcher" : "person", label: name, point })),
  ];
  if (scene.lastKnown) {
    const { label, point, found } = scene.lastKnown;
    pins.push({ key: "missing", kind: found ? "found" : "missing", label, point });
  }

  const wanted = new Set(pins.map(({ key }) => key));
  for (const [key, { marker }] of markers) {
    if (!wanted.has(key)) {
      marker.remove();
      markers.delete(key);
    }
  }
  for (const { key, kind, label, point } of pins) {
    let entry = markers.get(key);
    if (!entry) {
      const element = document.createElement("div");
      element.append(document.createElement("span"));
      entry = { element, marker: new Marker({ element, anchor: kind === "place" ? "top" : "bottom" }) };
      entry.marker.setLngLat(lngLat(point)).addTo(map);
      markers.set(key, entry);
    }
    entry.marker.setLngLat(lngLat(point));
    entry.element.dataset.kind = kind;
    entry.element.classList.add("map-pin");
    entry.element.firstElementChild!.textContent = label;
  }
}

function boundsOf(points: Point[]) {
  return points.reduce((bounds, point) => bounds.extend(lngLat(point)), new LngLatBounds());
}

const lngLat = ({ lng, lat }: Point): [number, number] => [lng, lat];
