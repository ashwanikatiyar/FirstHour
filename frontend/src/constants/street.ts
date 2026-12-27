/**
 * The street behind the start page. Lengths are in "Walters": one unit is a
 * little more than his height. Times are in seconds.
 */

/** Drawn on a canvas, which cannot read CSS variables. */
export const STREET_COLORS = {
  ink: "#18262b",
  paper: "#fafbfb",
  /** Only for Walter and news of him, as everywhere on this site. */
  cardigan: "#1f4fc4",
  cardiganShade: "#193f9e",
  news: "#1f4fc4",
  /** Only for neighbors who help, like the vest of a searcher. */
  vest: "#f0c22e",
  lit: "#f8dd86",
  glass: "#c3cfd2",
  far: "#edf1f1",
  near: "#e1e8e7",
  pavement: "#dce2e2",
  curb: "#c6cfcf",
  road: "#b4bfc1",
  leaf: "#aebfb1",
  leafDark: "#98ad9e",
  trunk: "#8d857d",
  wood: "#b3a596",
  metal: "#7c8a8e",
  white: "#ffffff",
  slate: "#55656a",
  bag: "#a08e7a",
} as const;

export const HOUSE_WALLS = ["#d8d2c8", "#c9d5cf", "#d3d5dc", "#dccfcb", "#cfd6da"] as const;
export const HOUSE_ROOFS = ["#7f8d91", "#8d8784", "#74868a", "#928a7f"] as const;
export const DOOR_COLORS = ["#66777b", "#7b6f69", "#6d7f74", "#857a88"] as const;
export const CLOTHES = ["#93a49b", "#a99b90", "#8f9aa8", "#ab9ba3", "#87969a"] as const;
export const SKINS = ["#f3cfae", "#d9a273", "#a86f47", "#7a4a2f", "#eabb93"] as const;
export const HAIRS = ["#2d2623", "#6b4a35", "#a9a5a0", "#4a4442", "#8b6c4d"] as const;

/** How fast things move, in units each second. */
export const PACE = { walter: 0.26, companion: 0.62, cat: 0.85, jogger: 0.75, dog: 0.4, bicycle: 1.15, van: 1.9, bus: 1.5, bird: 0.5 } as const;

export const STREET_TIMES = {
  ringing: 1.5,
  /** How long news needs to reach the next house. */
  wire: 0.8,
  wireStays: 5,
  windowStaysLit: 16,
  talking: 3.4,
  /** How long a neighbor walks with him. */
  company: 24,
  /** A house rings by itself if nobody has touched the street for this long. */
  lonely: 26,
} as const;

/** How many houses one call travels through at most. */
export const RING_LONGEST = 4;

export const WALTER_SAYS = {
  greeting: ["Good morning!", "Any letters today?", "Lovely day for a walk.", "I know this street.", "Forty years I did this route."],
  mail: ["Number twelve…", "Nothing for you today.", "One for the baker."],
  bench: ["Just a minute.", "My feet know the way."],
} as const;

export const NEIGHBORS_SAY = {
  phone: ["Walter? He just went by!", "Blue cardigan? Yes, I see him!", "He’s right outside.", "Let me look out of the window."],
  company: ["Walter! May I walk with you?", "There you are, Walter.", "Mind if I join you, Walter?"],
  goodbye: ["See you, Walter!", "Take care, Walter."],
} as const;

/** Where Walter stays on the page while the street moves, as a share of its width. */
export const WALTER_STANDS_AT = 0.6;
