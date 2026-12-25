export interface Point {
  lat: number;
  lng: number;
}

export interface Place {
  name: string;
  point: Point;
}
