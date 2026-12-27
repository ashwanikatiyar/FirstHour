import type { Metadata } from "next";
import { JoinPage } from "@/features/neighbors/JoinPage";

export const metadata: Metadata = { title: "Become a neighbor" };

export default function Page() {
  return <JoinPage />;
}
