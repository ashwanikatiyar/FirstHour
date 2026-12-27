// Records a watched drill from a running server into public/example/drill.json, which visitors can
// replay without a server and which the tests use. Run it
// after changing what the server sends: node scripts/record-drill.mjs
import { writeFile } from "node:fs/promises";

const api = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
const people = 4;

const response = await fetch(`${api}/api/v1/drills`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ cast: "everyone" }),
});
const drill = await response.json();
const socket = new WebSocket(`${api.replace(/^http/, "ws")}/ws/v1/searches/${drill.search_id}`);
const events = [];

socket.onopen = () => socket.send(JSON.stringify({ token: drill.view_token, after: 0 }));
socket.onmessage = async ({ data }) => {
  events.push(JSON.parse(data));
  if (events.filter(({ type }) => type === "call.ended").length < people) return;
  socket.close();
  const lines = events.map((event) => `  ${JSON.stringify(event)}`).join(",\n");
  await writeFile(new URL("../public/example/drill.json", import.meta.url), `[\n${lines}\n]\n`);
};
