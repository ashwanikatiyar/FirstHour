import type { Metadata } from "next";
import { SearchPage } from "@/features/search/SearchPage";

export const metadata: Metadata = { title: "Live search", robots: { index: false } };

export default function Page() {
  return <SearchPage />;
}
