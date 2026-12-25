import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { ReadableError } from "@/lib/errors";
import * as drills from "@/services/drills";
import { StartPage } from "./StartPage";

const push = vi.hoisted(() => vi.fn());
vi.mock("next/navigation", () => ({ useRouter: () => ({ push }) }));

function open(phoneOpen: boolean) {
  vi.spyOn(drills, "getPhone").mockResolvedValue({ label: "(816) 555-0100", link: "tel:+18165550100", open: phoneOpen });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <StartPage />
    </QueryClientProvider>,
  );
}

afterEach(() => {
  cleanup();
  push.mockReset();
});

it("starts a drill and opens its live page", async () => {
  const start = vi.spyOn(drills, "startDrill").mockResolvedValue({ searchId: "srch_1", code: "0482", cast: "helpers", viewToken: "t" });
  open(true);
  await userEvent.click(screen.getByRole("button", { name: "Call in as a witness" }));
  expect(start.mock.calls[0]?.[0]).toBe("helpers");
  expect(push).toHaveBeenCalledWith("/search/?id=srch_1#token=t&code=0482&cast=helpers");
});

it("offers only watching while the phone line is closed", async () => {
  open(false);
  await screen.findByText(/phone line is closed/);
  expect(screen.getByRole<HTMLButtonElement>("button", { name: "Use two phones" }).disabled).toBe(true);
  expect(screen.getByRole<HTMLButtonElement>("button", { name: "Watch a search" }).disabled).toBe(false);
});

it("says what went wrong and lets the visitor try again", async () => {
  vi.spyOn(drills, "startDrill").mockRejectedValue(new ReadableError("Too many drills are running."));
  open(true);
  await userEvent.click(screen.getByRole("button", { name: "Watch a search" }));
  expect((await screen.findByRole("alert")).textContent).toBe("Too many drills are running.");
  expect(screen.getByRole<HTMLButtonElement>("button", { name: "Watch a search" }).disabled).toBe(false);
});
