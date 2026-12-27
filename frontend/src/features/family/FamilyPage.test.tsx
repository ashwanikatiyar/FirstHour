import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { ReadableError } from "@/lib/errors";
import * as service from "@/services/community";
import { FamilyPage } from "./FamilyPage";

const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ useRouter: () => ({ push }) }));

afterEach(() => {
  cleanup();
  push.mockReset();
});

async function fillIn() {
  vi.spyOn(service, "getCommunity").mockResolvedValue({
    name: "Maple Hollow",
    places: [{ id: "park_gate", name: "the park gate" }],
    languages: ["en"],
    consent: { version: "1", text: "" },
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <FamilyPage />
    </QueryClientProvider>,
  );
  await userEvent.type(await screen.findByLabelText("Name you registered them with"), "walter-h ");
  await userEvent.type(screen.getByLabelText("Your family’s passphrase"), "yellow bicycle summer");
  await userEvent.selectOptions(screen.getByLabelText("Where were they last seen?"), "the park gate");
  await userEvent.type(screen.getByLabelText("How many minutes ago?"), "20");
  await userEvent.type(screen.getByLabelText("What are they wearing today?"), "a blue cardigan");
  await userEvent.click(screen.getByRole("button", { name: "Call the neighbors" }));
}

it("starts a search and opens its live page, which has no code to share", async () => {
  const start = vi.spyOn(service, "startSearch").mockResolvedValue({ searchId: "srch_1", viewToken: "t" });
  await fillIn();
  expect(start.mock.calls[0]?.[0]).toEqual({
    person: "walter-h",
    passphrase: "yellow bicycle summer",
    lastSeen: "park_gate",
    minutesAgo: 20,
    wearing: "a blue cardigan",
  });
  expect(push).toHaveBeenCalledWith("/search/?id=srch_1#token=t");
});

it("says so if the passphrase is wrong", async () => {
  vi.spyOn(service, "startSearch").mockRejectedValue(new ReadableError("This name and passphrase do not belong together."));
  await fillIn();
  expect((await screen.findByRole("alert")).textContent).toContain("do not belong together");
  expect(push).not.toHaveBeenCalled();
});
