import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import type { Community } from "@/mappers/community";
import * as service from "@/services/community";
import { JoinPage } from "./JoinPage";

const hollow: Community = {
  name: "Maple Hollow",
  places: [{ id: "library", name: "the library" }],
  languages: ["en", "es"],
  consent: { version: "2027-01", text: "I agree that FirstHour may call me." },
};

function open(community: Community | null) {
  vi.spyOn(service, "getCommunity").mockResolvedValue(community);
  render(
    <QueryClientProvider client={new QueryClient()}>
      <JoinPage />
    </QueryClientProvider>,
  );
}

afterEach(cleanup);

it("asks for consent and then for a call from the neighbor's own phone", async () => {
  const signUp = vi.spyOn(service, "signUp").mockResolvedValue({
    code: "9042",
    phone: { label: "(816) 555-0100", link: "tel:+18165550100", open: true },
    openUntil: new Date(),
  });
  open(hollow);
  await userEvent.selectOptions(await screen.findByLabelText(/closest to your home/), "The library");
  await userEvent.selectOptions(screen.getByLabelText(/Which language/), "Spanish");
  expect(screen.getByRole<HTMLInputElement>("checkbox").required).toBe(true);
  await userEvent.click(screen.getByRole("checkbox", { name: hollow.consent.text }));
  await userEvent.click(screen.getByRole("button", { name: "Get my code" }));

  expect(signUp.mock.calls[0]?.[0]).toEqual({ near: "library", language: "es", agreedTo: "2027-01" });
  expect(await screen.findByText("9042")).toBeDefined();
  expect(screen.getByRole("link", { name: "(816) 555-0100" }).getAttribute("href")).toBe("tel:+18165550100");
});

it("collects nothing on a demo without a community", async () => {
  open(null);
  expect(await screen.findByText(/no phone numbers are collected/)).toBeDefined();
  expect(screen.queryByRole("button")).toBeNull();
});
