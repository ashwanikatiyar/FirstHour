import type { Metadata } from "next";
import { FamilyPage } from "@/features/family/FamilyPage";

export const metadata: Metadata = { title: "Start a search" };

export default function Page() {
  return <FamilyPage />;
}
