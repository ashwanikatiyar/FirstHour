import { STREET_COLORS } from "@/constants/street";

export type Pen = CanvasRenderingContext2D;

const { ink } = STREET_COLORS;
/** Every shape has the same friendly outline. */
export const LINE = 0.018;

export function shape(pen: Pen, fill: string, trace: (pen: Pen) => void, line = LINE): void {
  pen.beginPath();
  trace(pen);
  pen.fillStyle = fill;
  pen.fill();
  if (line > 0) {
    pen.strokeStyle = ink;
    pen.lineWidth = line;
    pen.stroke();
  }
}

export function box(pen: Pen, fill: string, x: number, y: number, width: number, height: number, round = 0, line = LINE): void {
  shape(pen, fill, () => pen.roundRect(x, y, width, height, round), line);
}

export function oval(pen: Pen, fill: string, x: number, y: number, rx: number, ry = rx, line = LINE, turn = 0): void {
  shape(pen, fill, () => pen.ellipse(x, y, rx, ry, turn, 0, Math.PI * 2), line);
}

/** An arm or a leg: a thick bent line with an outline. */
export function limb(pen: Pen, fill: string, width: number, ...points: [number, number][]): void {
  const trace = () => {
    pen.beginPath();
    points.forEach(([x, y], index) => (index === 0 ? pen.moveTo(x, y) : pen.lineTo(x, y)));
    pen.stroke();
  };
  pen.lineCap = pen.lineJoin = "round";
  pen.strokeStyle = ink;
  pen.lineWidth = width + LINE * 2;
  trace();
  pen.strokeStyle = fill;
  pen.lineWidth = width;
  trace();
}

export function stroke(pen: Pen, color: string, width: number, trace: () => void): void {
  pen.beginPath();
  trace();
  pen.lineCap = pen.lineJoin = "round";
  pen.strokeStyle = color;
  pen.lineWidth = width;
  pen.stroke();
}

/** Runs with its own origin, and mirrored if something faces left. */
export function at(pen: Pen, x: number, y: number, draw: () => void, facing: 1 | -1 = 1, scale = 1): void {
  pen.save();
  pen.translate(x, y);
  pen.scale(facing * scale, scale);
  draw();
  pen.restore();
}

export function lettering(pen: Pen, text: string, x: number, y: number, size: number, color: string, font = '"Archivo Variable", sans-serif'): void {
  // Very small font sizes are rounded by some browsers, so text is drawn large and scaled.
  pen.save();
  pen.translate(x, y);
  pen.scale(size / 100, size / 100);
  pen.font = `700 100px ${font}`;
  pen.textAlign = "center";
  pen.textBaseline = "middle";
  pen.fillStyle = color;
  pen.fillText(text, 0, 0);
  pen.restore();
}

export const wave = (time: number, speed: number, size: number) => Math.sin(time * speed) * size;
